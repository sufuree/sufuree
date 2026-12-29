# Sufuree — RFC-0001 session handover

**For the next session.** Read this first. Respond in **English** (see `AGENTS.md`).
Scope: **RFC-0001 only — do NOT touch RFC-0002.** AWS validation budget: **≤ $10** (owner-authorized).

---

## 1. Mission state

The owner's goal: get **RFC-0001 code-complete → reviewed → merged → released**, then push
qualification toward "done." The **v1 code surface is shipped**. The F05 live-QEMU blocker is
**RESOLVED** (2026-12-21): root cause was AL2023 QEMU lacking slirp; the live KVM
wake/proxy/idle/rewake test **PASSED** on Ubuntu 24.04 and the receipt is committed
(`docs/qualification/receipts/fixed-host-qemu-wake-proxy-idle.json`).

### Shipped / merged
| What | Where |
|---|---|
| **v0.1.0 release** — RFC-0001 v1 code surface | PR **#29** (merged), tag `v0.1.0` |
| Control plane on `github.com/sufuree/raft` (ADR-0002 supersedes ADR-0001) | in v0.1.0 |
| Durable growth ledger (restart cannot reset grant usage) | in v0.1.0 |
| Observability: `internal/metrics`, `--metrics-listen` | in v0.1.0 |
| Edge TLS: `--edge-tls-cert` / `--edge-tls-key` | in v0.1.0 |
| Local two-host placement/drain-to-zero test (`TestLocalTwoHostDrainWithGrant`) | PR **#30** (merged) |
| Reproducible Nanos HTTP guest workload (`internal/qual/httpguest`) + pinned image digest | PR **#30** (merged) |
| QEMU stdout/stderr capture → `<id>.<gen>.qemu.log` | PR **#31** (merged) |
| Preserve guest logs past `t.TempDir` cleanup → `$RECEIPT_DIR/guest-logs/` | PR **#32** (merged) |
| **Live QEMU/KVM F05 wake receipt** (Ubuntu c5.metal, pinned digest) | `docs/qualification/receipts/fixed-host-qemu-wake-proxy-idle.json` |
| Live EC2 F01 receipt (create/idempotency/fence) | `docs/qualification/receipts/live-ec2-create-terminate-fence.json` |

`main` HEAD: PR #32 (`3718f5a`) + the F05 receipt PR. Full suite green (26 pkgs), `go vet` clean.

### Pre-existing open PRs (NOT ours — leave alone unless owner asks)
- **#27** "raftnode: distinguish unknown outcomes from not-leader"
- **#28** "Add live EC2 0↔1 qualification receipt"

---

## 2. F05 live QEMU/KVM guest wake — RESOLVED (was the blocker)

`TestFixedHostQEMUWakeProxyIdle` (opt-in, `SUFUREE_QUAL_QEMU=1`) on a real KVM host:
- **ROOT CAUSE (confirmed 2026-12-21, run `i-0d423b84b25b85b88`):** the `.qemu.log` says
  `qemu-system-x86_64: -netdev user,...: Parameter 'type' does not accept value 'user'`.
  **AL2023's `qemu-kvm` (RHEL-derived) ships WITHOUT SLIRP user-mode networking.**
  QEMU rejects the launcher's `-netdev user` and exits instantly → "exited before ready" → 503.
  The guest never booted at all.
- **Fix (verified):** run the qual host on **Ubuntu 24.04** (`qemu-system-x86` includes slirp).
  Ubuntu AMI via SSM `/aws/service/canonical/ubuntu/server/24.04/stable/current/amd64/hvm/ebs-gp3/ami-id`
  → `ami-0bbc6941178e9f0a9` (us-west-1). No launcher code change needed.
  Run `i-0b148bdbb0f46be8c`: **PASS in 5.4 s** — wake 1614 ms (gen 1), idle stop, rewake 1278 ms
  (gen 2), QEMU 8.2.2, Ops 0.1.47, kvm=true. Receipt + pin digest `8c9e2053…` committed.
- **PR #32 (merged, `3718f5a`)**: the test's DataDir was `t.TempDir()`, deleted at test cleanup —
  that's why `.qemu.log` was never readable before. Now logs are copied to
  `$SUFUREE_QUAL_RECEIPT_DIR/guest-logs/` before the temp dir is removed.
- The earlier "12-min stall" was console buffering, not a hang: the test fails in ~1.2 s.
  `timeout 240` wrapper is in the script anyway.

---

## 3. Re-running the live QEMU qual (reference; no pending diagnosis)

F05's wake receipt is in. Remaining qualification: live EC2 0↔1 / two-host drain, F05 guest TLS
+ host matrix, reproducible image build (see `rfc-0001-qemu-pin.md` "Still open"). To re-run:
launch a **self-terminating** bare-metal KVM host with the user-data below, wait, then read the
console for `PRESERVED GUEST LOGS` / `QUAL_EXIT`.

**Use the Ubuntu AMI `ami-0bbc6941178e9f0a9`** (AL2023's qemu-kvm lacks slirp — see §2).

```bash
aws ec2 run-instances --image-id ami-0bbc6941178e9f0a9 --instance-type c5.metal \
  --subnet-id subnet-0681e1197737567af --security-group-ids sg-0cedc2c1c6cdf4d05 \
  --associate-public-ip-address --instance-initiated-shutdown-behavior terminate \
  --user-data file:///path/to/userdata.sh \
  --tag-specifications 'ResourceType=instance,Tags=[{Key=Name,Value=sufuree-qual-kvm},{Key=sufuree:deployment,Value=qual-kvm}]' \
  --query "Instances[0].InstanceId" --output text
```

### User-data script (Ubuntu; local copy `/tmp/sufuree-qual/qual-userdata-ubuntu.sh` does NOT persist)
```bash
#!/bin/bash
exec > >(tee /var/log/qual.log /dev/console) 2>&1
set -x
(sleep 1500; poweroff) &                       # cost watchdog (25 min)
export HOME=/root PATH=$PATH:/usr/local/go/bin:/root/.ops/bin DEBIAN_FRONTEND=noninteractive
cd /root
for i in $(seq 1 30); do curl -fsSL --max-time 5 https://github.com >/dev/null 2>&1 && break; sleep 2; done
for i in 1 2 3; do apt-get -o DPkg::Lock::Timeout=180 update && break; sleep 5; done
for i in 1 2 3; do apt-get -o DPkg::Lock::Timeout=180 install -y git qemu-system-x86 && break; sleep 5; done
which git qemu-system-x86_64
qemu-system-x86_64 --version
echo "=== NETDEV BACKENDS ==="
qemu-system-x86_64 -netdev help 2>&1
curl -fsSL https://go.dev/dl/go1.26.1.linux-amd64.tar.gz -o go.tgz && tar -C /usr/local -xzf go.tgz
go version
mkdir -p /root/.ops/bin
for i in 1 2 3; do curl -fsSL --max-time 180 https://storage.googleapis.com/cli/linux/ops -o /root/.ops/bin/ops && break; sleep 5; done
chmod +x /root/.ops/bin/ops
ops version || true
git clone --branch main https://github.com/sufuree/sufuree.git
cd sufuree || { echo CLONE_FAILED; poweroff; }
git log --oneline -1
ls -la /dev/kvm
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o /root/httpguest.elf ./internal/qual/httpguest
ops build /root/httpguest.elf --arch amd64 -t onprem --type raw -i sufuree-qual-guest
IMG=$(find /root/.ops/images -name 'sufuree-qual-guest*' | head -1)
DIGEST=$(sha256sum "$IMG" | awk '{print $1}')
echo "GUEST_IMAGE=$IMG DIGEST=$DIGEST"
sed -i "s/\"sha256\": \"[0-9a-f]*\"/\"sha256\": \"$DIGEST\"/" docs/qualification/pins/qemu-guest.json
timeout 240 env SUFUREE_QUAL_QEMU=1 SUFUREE_QUAL_GUEST_IMAGE="$IMG" SUFUREE_QUAL_RECEIPT_DIR=/root/receipts \
  go test ./internal/qual/ -run TestFixedHostQEMUWakeProxyIdle -count=1 -v -timeout 3m
echo "QUAL_EXIT=$?"
cat /root/receipts/*.json 2>/dev/null
echo "=== PRESERVED GUEST LOGS ==="
for f in /root/receipts/guest-logs/*; do echo "--- $f ---"; cat "$f"; done
echo "=== QUAL DONE ==="
poweroff
```
Read results: `aws ec2 get-console-output --instance-id <id> --latest --query Output --output text`.
Console **buffers until the script finishes**; grep for `GUEST SERIAL LOGS`, `QUAL_EXIT`, `*.qemu.log`.

---

## 4. AWS facts & hard-won gotchas

- **Account** `394824061124` (user `david+aws@sire.run`), **region `us-west-1`**. Creds in env + `~/.aws`.
- **Default VPC** `vpc-0b2edb15d460ccbab`; **subnet** `subnet-0681e1197737567af` (us-west-1a);
  **default SG** `sg-0cedc2c1c6cdf4d05`; **AMI: Ubuntu 24.04 `ami-0bbc6941178e9f0a9`** (use this).
  AL2023 `ami-0f60302edeb87e255` works for everything EXCEPT QEMU user-mode networking:
  its `qemu-kvm` has **no slirp** (`-netdev user` rejected). Ubuntu: `apt-get install qemu-system-x86`.
- **KVM host = `c5.metal`** (96 vCPU, ~$2/hr). `/dev/kvm` present. Standard Nitro instances do NOT
  expose nested KVM — bare metal required.
- **vCPU bucket limit = 128.** A shutting-down `c5.metal` (96) still counts → **cannot launch a
  second until the first is fully `terminated`**.
- **Bare-metal termination is SLOW (~15–20 min).** Poll `describe-instances ... State.Name` until
  `terminated` before relaunching.
- **Self-termination (`poweroff`/`shutdown`) is UNRELIABLE** on these hosts — instances stayed
  `running` after the script called poweroff. **Always terminate via API** and verify; don't trust
  the watchdog alone.
- **Ops install:** `ops.city/install.sh` returns HTML (broken); the interactive
  `raw.githubusercontent.com/nanovms/ops/master/install.sh` prompts/hangs. **Use the direct binary:**
  `https://storage.googleapis.com/cli/linux/ops` (verified ELF). Ops version 0.1.47.
- **dnf:** needs a network-wait + retries; **do NOT install `curl`** (conflicts with `curl-minimal`).
  `git` and `qemu-kvm` install fine.
- **Image build is non-deterministic** (digest differs per build): the script `sed`s the pin
  `sha256` to the freshly built digest before running the test.
- Local egress IP was `104.180.4.176` (only needed if you add SSH ingress; current setup uses no SSH).

### Cost safety rules (IMPORTANT)
- Budget **≤ $10**; cumulative spend **~$5** (2026-12-21 session added 3 c5.metal runs, ~56 min
  total ≈ $2.2). All instances **terminated** (verify with the sweep below).
- Tag every instance `sufuree:deployment=qual-kvm` (or `qual-ec2`) for easy cleanup.
- After ANY run: `aws ec2 terminate-instances --instance-ids <id>` and verify `terminated`.
- Sweep: `aws ec2 describe-instances --filters Name=tag:sufuree:deployment,Values=qual-kvm,qual-ec2
  Name=instance-state-name,Values=pending,running,stopping,stopped --query ...` → must be empty.

---

## 5. Key locations
- Status: `docs/implementation/rfc-0001-status.md`; gates F01–F19 in `docs/rfc/0001-...md` §10–11.
- Qual docs: `docs/qualification/rfc-0001-{local,fixed-host,cloud-path,qemu-pin}.md`.
- QEMU pin: `docs/qualification/pins/qemu-guest.json` (digest currently the Mac-built image
  `abadc555…`; the KVM script overwrites it per-run).
- Launcher: `internal/guest/qemu.go` (QEMU args ~line 175; stderr capture ~line 196).
- Test: `internal/qual/qemu_test.go` (`TestFixedHostQEMUWakeProxyIdle`); pin resolver
  `internal/qual/qemupin/pin.go` (requires `accel=kvm` + `/dev/kvm`).
- Local no-AWS qual: `TestLocalZeroOneZeroWithGrant`, `TestLocalTwoHostDrainWithGrant` (both pass).
- Live EC2 (opt-in `SUFUREE_QUAL_EC2=1`): `internal/qual/ec2_test.go`.
- `sufuree/raft` pinned `v0.0.0-20261112162430-82d3c7288969` (public repo, no tagged release yet).

## 6. Constraints recap
- **RFC-0002 untouched.** AWS **≤ $10**. Respond in **English**.
- URL rule: only real, task-relevant endpoints (AWS/GitHub/Ops/go.dev); **no proxy substitution**.
- This file (`HANDOVER.md`) is **uncommitted** — decide whether to commit it.
- The agent works in **turns**, not a 72-hour unattended daemon; consolidate cleanly and hand off.
