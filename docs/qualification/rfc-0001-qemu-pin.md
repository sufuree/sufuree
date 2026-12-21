# RFC-0001 live QEMU / guest image pin (F05 slice)

Pin one guest kernel/image builder/VMM/architecture before claiming a live
fixed-host QEMU receipt. The CI HTTP stand-in
(`TestFixedHostGuestWakeProxyIdle`) does **not** satisfy this gate.

## Pin file

Canonical pin: [`pins/qemu-guest.json`](pins/qemu-guest.json)
(`schema: sufuree.qemu-guest-pin/v1`).

| Field | Meaning |
| --- | --- |
| `arch` | Guest/host architecture (`x86_64`) |
| `vmm.bin` | QEMU binary (`qemu-system-x86_64`) |
| `ops.bin` | Ops CLI used for TFS volumes |
| `image.sha256` | Digest of the bootable `.raw` image (fill after first good run) |
| `image.guest_port` | Port the workload listens on inside the guest |
| `image.runtime` | Intended runtime (`nanos`) |
| `accel` | Must be `kvm` for `guest.QEMU` today |

Builds and image assembly happen **outside** the ingress (RFC §4). Nanos,
Unikraft, Firecracker and QEMU are not interchangeable formats.

## Build a qualification image (operator)

1. Install Ops and a KVM-capable `qemu-system-x86_64` on the qualification host.
2. Build a minimal stateless Go HTTP unikernel (Nanos via Ops) that listens on
   `guest_port` (default 8080) and answers any path with HTTP 200.
3. Copy the resulting `.raw` image to a stable path; compute SHA-256.
4. Set `image.sha256` in `pins/qemu-guest.json` (or a private pin copy) to that
   digest. Empty `sha256` accepts any image for first measurement only.

## Run the live harness

Opt-in only; skipped in ordinary `go test ./internal/qual`:

```bash
SUFUREE_QUAL_QEMU=1 \
SUFUREE_QUAL_GUEST_IMAGE=/path/to/guest.raw \
SUFUREE_QUAL_RECEIPT_DIR="$PWD/docs/qualification/receipts" \
  go test ./internal/qual/ -run TestFixedHostQEMUWakeProxyIdle -count=1 -timeout 5m
```

Optional: `SUFUREE_QUAL_QEMU_PIN=/path/to/pin.json` overrides the repo pin.

The harness resolves tools and `/dev/kvm`, verifies the image digest when set,
then runs edge → `guest.QEMU` wake → proxy → idle → rewake.

| Pin digest | Receipt file |
| --- | --- |
| `image.sha256` set and matched | `fixed-host-qemu-wake-proxy-idle.json` (qualification) |
| `image.sha256` empty | `fixed-host-qemu-wake-proxy-idle-unpinned.json` (measurement only) |

Both record `aws_spend: false`, `launcher: guest.QEMU`, versions + digest + wake_ms.

## First green receipt (2026-12-21)

[`receipts/fixed-host-qemu-wake-proxy-idle.json`](receipts/fixed-host-qemu-wake-proxy-idle.json):
`TestFixedHostQEMUWakeProxyIdle` PASS on a real KVM host — EC2 `c5.metal`,
**Ubuntu 24.04** (`ami-0bbc6941178e9f0a9`, us-west-1), QEMU 8.2.2
(Debian/Ubuntu build), Ops 0.1.47, `/dev/kvm` + `accel=kvm`. Wake 1614 ms
(gen 1), idle stop, rewake 1278 ms (gen 2); journal generation advanced.
Image built on the host from `internal/qual/httpguest` via
`ops build … -t onprem --type raw`; the repo pin records that run's digest.

### Host requirements learned the hard way

- **The distro QEMU must include SLIRP (`-netdev user`).** AL2023 / RHEL 9+
  `qemu-kvm` ships **without** user-mode networking: QEMU exits instantly
  with `Parameter 'type' does not accept value 'user'`, which the activator
  surfaces as "generation N exited before ready" → edge 503. Use Ubuntu
  `qemu-system-x86` (or any build with slirp). Check with
  `qemu-system-x86_64 -netdev help` before a run.
- Nested KVM is unavailable on standard Nitro instances; bare metal
  (`c5.metal`) is required for cloud KVM hosts.
- **Ops image builds are not byte-reproducible** (digest differs per
  build). The qualification script re-pins `image.sha256` to the freshly
  built digest before running; a reproducible image build is still open.
- Guest serial + QEMU stderr logs survive the test in
  `$SUFUREE_QUAL_RECEIPT_DIR/guest-logs/` (the test's DataDir is a
  `t.TempDir` and would otherwise be deleted at cleanup).

## Still open after a green receipt

- Reproducible image build so the repo pin verifies a fresh build unchanged
- F05 remainder: guest TLS and the host AMI / nested-virt matrix
- Wake/rewake budgets across hosts (first measurement: 1614 / 1278 ms)
