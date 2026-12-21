package qual_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sufuree/sufuree/internal/activator"
	"github.com/sufuree/sufuree/internal/edge"
	"github.com/sufuree/sufuree/internal/guest"
	"github.com/sufuree/sufuree/internal/journal"
	"github.com/sufuree/sufuree/internal/qual/qemupin"
	"github.com/sufuree/sufuree/internal/workload"
)

// TestFixedHostQEMUWakeProxyIdle is the live QEMU/KVM twin of
// TestFixedHostGuestWakeProxyIdle. It is skipped unless SUFUREE_QUAL_QEMU=1
// and a digest-checkable guest image is provided (see
// docs/qualification/rfc-0001-qemu-pin.md). No AWS spend.
func TestFixedHostQEMUWakeProxyIdle(t *testing.T) {
	if !qemupin.Enabled() {
		t.Skip("set SUFUREE_QUAL_QEMU=1 with SUFUREE_QUAL_GUEST_IMAGE to run live QEMU qual")
	}
	resv, err := qemupin.Resolve()
	if err != nil {
		t.Fatal(err)
	}

	dataDir := t.TempDir()
	// t.TempDir is removed at test cleanup, which would destroy the guest
	// serial and QEMU stderr logs before a failed live run can be read.
	// Copy them into the receipt dir first (cleanups run LIFO: the
	// activator stop below runs before this copy, so logs are complete).
	if dir := os.Getenv("SUFUREE_QUAL_RECEIPT_DIR"); dir != "" {
		t.Cleanup(func() {
			entries, err := os.ReadDir(filepath.Join(dataDir, "logs"))
			if err != nil {
				return
			}
			dst := filepath.Join(dir, "guest-logs")
			if os.MkdirAll(dst, 0o755) != nil {
				return
			}
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				b, err := os.ReadFile(filepath.Join(dataDir, "logs", e.Name()))
				if err == nil {
					_ = os.WriteFile(filepath.Join(dst, e.Name()), b, 0o644)
				}
			}
		})
	}
	// Isolate Ops volume names from the operator's default $HOME/.ops store.
	t.Setenv("HOME", dataDir)
	j, err := journal.Open(filepath.Join(dataDir, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	spec := workload.Spec{
		ID: "web", Image: resv.ImagePath, MemoryMiB: 256, GuestPort: resv.Pin.Image.GuestPort,
		StateMiB: 64, BootEnvFile: "env", GenerationEnvKey: "GEN",
		IdleTimeout:    workload.Duration{Duration: 2 * time.Second},
		StartupTimeout: workload.Duration{Duration: 60 * time.Second},
	}
	launcher := &guest.QEMU{
		DataDir: dataDir,
		OpsHome: filepath.Join(dataDir, ".ops"),
		QEMUBin: resv.Pin.VMM.Bin,
		OpsBin:  resv.Pin.Ops.Bin,
	}
	act := activator.New(spec, j, launcher, nil, activator.Options{
		Tick: 200 * time.Millisecond, StopGrace: 5 * time.Second,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go act.Run(ctx)
	t.Cleanup(func() { cancel(); <-act.Done() })

	httpBudget := activator.WakeBudget(spec, 0) + 30*time.Second
	edgeSrv := httptest.NewServer(&edge.Server{
		Activator: &edge.HostWake{Service: "web", Act: act, Timeout: httpBudget},
	})
	t.Cleanup(edgeSrv.Close)
	client := &http.Client{Timeout: httpBudget}

	t0 := time.Now()
	res, err := client.Get(edgeSrv.URL + "/svc/web/")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		t.Fatalf("wake1 body: %v", err)
	}
	wakeMS := time.Since(t0).Milliseconds()
	if res.StatusCode != 200 {
		t.Fatalf("wake1 status=%d body=%q", res.StatusCode, body)
	}
	_, wakeGen, _, wakeStats := act.Snapshot()
	if wakeGen < 1 {
		t.Fatalf("wake generation = %d", wakeGen)
	}
	if wakeStats.UnexpectedExits > 0 {
		t.Fatalf("unexpected exits during wake: %+v", wakeStats)
	}

	deadline := time.Now().Add(30 * time.Second)
	for {
		st, _, _, stats := act.Snapshot()
		if stats.UnexpectedExits > 0 {
			t.Fatalf("unexpected guest exit before idle stop: %+v", stats)
		}
		if st == activator.Asleep && stats.IdleStops >= 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("idle stop: state=%s stats=%+v", st, stats)
		}
		time.Sleep(50 * time.Millisecond)
	}

	hz, err := client.Get(edgeSrv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	hz.Body.Close()
	if hz.StatusCode != 200 {
		t.Fatalf("healthz = %d", hz.StatusCode)
	}
	if st, _, _, stats := act.Snapshot(); st != activator.Asleep || stats.UnexpectedExits > 0 {
		t.Fatalf("healthz disturbed guest: state=%s stats=%+v", st, stats)
	}

	t1 := time.Now()
	res, err = client.Get(edgeSrv.URL + "/svc/web/")
	if err != nil {
		t.Fatal(err)
	}
	rewakeBody, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		t.Fatalf("rewake body: %v", err)
	}
	rewakeMS := time.Since(t1).Milliseconds()
	if res.StatusCode != 200 {
		t.Fatalf("rewake status=%d body=%q", res.StatusCode, rewakeBody)
	}
	rec, err := j.Get("web")
	if err != nil || rec.Generation <= wakeGen {
		t.Fatalf("journal generation = %+v wake_gen=%d err=%v", rec, wakeGen, err)
	}

	pinned := resv.Pin.Image.SHA256 != ""
	scenario := "fixed-host-qemu-wake-proxy-idle-unpinned"
	receiptName := "fixed-host-qemu-wake-proxy-idle-unpinned.json"
	if pinned {
		scenario = "fixed-host-qemu-wake-proxy-idle"
		receiptName = "fixed-host-qemu-wake-proxy-idle.json"
	}
	receipt := map[string]any{
		"scenario":       scenario,
		"aws_spend":      false,
		"launcher":       "guest.QEMU",
		"image_path":     resv.ImagePath,
		"image_sha256":   resv.ImageSHA256,
		"qemu_version":   resv.QEMUVersion,
		"ops_version":    resv.OpsVersion,
		"kvm":            resv.KVM,
		"arch":           resv.Pin.Arch,
		"runtime":        resv.Pin.Image.Runtime,
		"wake_ms":        wakeMS,
		"rewake_ms":      rewakeMS,
		"wake_gen":       wakeGen,
		"rewake_gen":     rec.Generation,
		"qualified_at":   time.Now().UTC().Format(time.RFC3339),
		"pin_sha256_set": pinned,
	}
	if dir := os.Getenv("SUFUREE_QUAL_RECEIPT_DIR"); dir != "" {
		writeQEMUReceipt(t, dir, receiptName, receipt)
	}
}

func writeQEMUReceipt(t *testing.T, dir, name string, receipt map[string]any) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	buf, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(buf, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
