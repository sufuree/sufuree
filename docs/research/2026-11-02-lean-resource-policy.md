# Lean CPU and memory policy for Sufuree

Date: November 2, 2026. Status: researched recommendation for owner decision, not an accepted RFC amendment or implemented behavior. Scope: resource declarations, placement and Linux/QEMU/KVM enforcement. No provider or runtime tests were run. The warm-buffer amendment was reviewed and merged separately in [PR #3](https://github.com/sufuree/sufuree/pull/3); this note changes none of its behavior.

## Recommendation

Borrow Kubernetes' separation between admission and enforcement, and its accounting for runtime overhead. Keep one placement owner and one executor per host. Do not import its object hierarchy or implement an extensible scheduler framework.

Use one required guest-memory value, one required fractional CPU request, and an optional CPU-time ceiling. The workload contract selects a runtime profile that defines guest vCPU count, defaulting to a one-vCPU profile; multicore, including database, profiles must be explicitly qualified. That avoids making every application understand virtual hardware topology.

Illustrative workload input, not a shipped schema:

```yaml
resources:
  memory: 512MiB
  cpu:
    request: 250m
    # limit: 1000m  # optional ceiling; see pool policy below
```

Here `memory` is configured guest RAM (application-usable memory is smaller after guest kernel/firmware overhead). CPU request and limit describe the **whole VM execution envelope**, including its emulator and workload-owned I/O/helper execution; they do not promise that all of that time reaches application code. Do not add a second CPU overhead charge to that same request. Host-wide agent, kernel and shared-service reserves are additional and deducted from host allocatable capacity. Memory overhead is additional because guest RAM excludes it.

I recommend an omitted CPU ceiling mean no per-VM bandwidth quota, with weighted contention sharing and a finite qualified vCPU count. Pool policy can require a finite ceiling and set its maximum; do not add trusted/untrusted product tiers. Omission or a ceiling resolves to an explicit versioned admitted policy. This allows otherwise idle CPU to be borrowed, but does not promise the same burst performance after the host fills. Size CPU requests from contended tests, not just quiet-host averages.

This is a recommendation about scheduling fairness and containment, not a guaranteed physical core, throughput or latency. A CPU request is not CPU pinning, and cloud vCPU supply, burst credits, steal time, shared host work and noisy-neighbor effects require host-profile qualification.

## What Kubernetes gets right, and the tradeoffs to retain consciously

| Mechanism | Evidence and implication for Sufuree |
| --- | --- |
| Requests versus limits | Kubernetes places using declared requests and applies enforcement through the runtime. Preserve that distinction; sampled usage is not another admission ledger. [Resource management](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/). |
| CPU limits | Limits throttle execution. A low ceiling can delay useful bursts even when the application wants to finish quickly; that latency consequence is an inference from quota behavior, not a claim of a current Kubernetes bug. Do not make request equal limit by default. [Resource management](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/). |
| Memory request below limit | Scheduling on a smaller request can leave aggregate possible consumption above capacity. Kubernetes documents node OOM risks. For the initial VM path, reserve the whole configured guest RAM instead. [Resource management](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/). |
| Runtime overhead | Kubernetes' Pod Overhead includes runtime overhead in scheduling, quota and cgroup sizing, including a VM-runtime example. Borrow the accounting idea without adding RuntimeClass or Pod objects. [Pod Overhead](https://kubernetes.io/docs/concepts/scheduling-eviction/pod-overhead/). |
| Guest RAM versus host memory | QEMU distinguishes startup RAM and hotplug capacity; without configured hotplug slots/maxmem the guest startup RAM does not increase. This is separate from all host memory attributable to the VM. [QEMU invocation](https://www.qemu.org/docs/master/system/invocation.html). |
| VMM overhead mistakes | Libvirt explicitly warns that a QEMU/KVM hard-memory limit can kill the domain if its overhead estimate is too small. It also distinguishes whole-domain CPU quotas from vCPU-only and emulator quotas. This is evidence for careful scope and qualification, not a recommendation to add libvirt as a dependency. [Domain CPU and memory tuning](https://libvirt.org/formatdomain.html). |

There is credible evidence on both sides of CPU ceilings. A 2025 SoCC vision paper reports empirical latency problems from indiscriminate CPU limits and also identifies cases where limits help; its container results do not qualify Sufuree's VM path. [Shetty et al.](https://arxiv.org/abs/2510.10747). A Kubernetes-hosted 2023 engineering opinion argues that borrowing improves efficiency but makes performance depend on co-location, and explains why limits can improve predictability. It is an engineering argument, not a universal Kubernetes requirement. [Predictability versus efficiency](https://kubernetes.io/blog/2023/11/16/the-case-for-kubernetes-resource-limits/). My recommendation is therefore optional ceilings with contended qualification and explicit pool policy, not a blanket claim that limits are bad.

The issues above are tradeoffs and failure modes of resource policy, not evidence that Kubernetes is broken. Exact versions of the backend kernel, QEMU, guest and provider profile still need pinning.

## Minimal execution contract

### Memory

Let `M` be guest RAM, `O` the runtime profile's host-memory overhead budget, and `A_mem` host allocatable memory after system reserves. Admission requires `sum(M + O) <= A_mem`, including starting, stopping and uncertain placements. `O` is versioned by the actual QEMU/device/backend configuration and qualified under boot, I/O and failure stress; never copy an example constant from another runtime. Pin disk cache modes and include charged cache/kernel memory in the profile budget; the database cache mode does not automatically cover every other disk. One guest can consume its entire declared RAM.

The proposed backend provides fixed guest RAM with no ballooning, hotplug, transparent memory overcommit or guest-memory reuse based on low RSS. Account for the complete per-VM host allocation with a containment budget of `M + O`; reserve that amount before launch. Disable swap for the VM execution group in the initial qualified profile and do not introduce hugepages or shared-memory deduplication as hidden dependencies. An overhead containment failure is a VM failure, not evidence that the application exceeded its guest-memory declaration. Measure and report those failures separately. A qualified budget reduces risk; it is not a proof that arbitrary workloads cannot hit the containment cap.

Host reserves must be enforced and must account for workload count: model a base reserve plus `maxGuests × perGuest` supervisory/network cost, qualified under declared disk and network-rate caps. Admission enforces `maxGuests`. Put guest execution groups under a separate `guests` parent, with host management/supervisors in a sibling; restarting the agent's service must not kill the VM subtree or its supervisors. The backend profile sets aggregate guest CPU allowance and parent/sibling weights consistently with the declared host reserve, and bounds/protects host-management memory. A ledger subtraction alone is not host protection. Shared kernel/softirq work outside VM groups must fit the tested reserve and traffic envelope; outside that envelope, report pressure and invalidate the claimed capacity rather than silently advertising isolation.

### CPU

Let `R` be the whole-VM CPU request, `L` an optional ceiling, and `A_cpu` qualified host allocatable CPU. A profile defines vCPU count `V`, helper CPU allowance `H`, a qualified minimum `R_min`, memory overhead `O` and quota period. These are backend-profile data, not extra workload knobs.

```text
Admission includes starting, stopping and uncertain placements:
  sum(M + O) <= A_mem; sum(R) <= A_cpu; guest_count <= maxGuests
  V <= host_online_CPUs; R_min <= R <= min(V + H, A_cpu)
  if L is set: R <= L <= min(V + H, pool_ceiling_max)
```

Reject non-finite/negative quantities, unsupported profiles and ceilings outside those bounds. If pool policy requires a ceiling, reject a workload that omits it rather than silently inventing one. Qualify `R_min` under the tightest allowed quota (`L = R`), including multicore lock-holder delays, readiness/liveness probes and database drain deadlines. CPU request is an admission quantity and fairness input; it is not a dedicated core or latency guarantee. Guest vCPU count controls parallelism, and helper allowance explains why a whole-VM ceiling may exceed `V`.

Use a stable, qualified request-proportional cgroup weight mapping across sibling VM groups, rejecting unrepresentable ratios rather than silently changing the contract and, when a ceiling exists, one aggregate bandwidth limit for the VM execution group. Linux exposes weights, quota/period controls, pressure and accounting; these are mechanisms, not guaranteed service rates. Contended shares depend on the CPU the guests parent actually receives and its effective ancestor limits. Keep a single qualified quota period at the backend-profile level rather than exposing a period knob on every application. [cgroup v2](https://www.kernel.org/doc/html/latest/admin-guide/cgroup-v2.html).

The agent places the VMM and workload-owned helpers under the execution boundary before they can run uncontained. Qualification must establish which vCPU, emulator, I/O and backend threads are charged there. Shared kernel/network work outside it needs an explicit bounded host reserve; unsupported helper escape paths cannot silently claim whole-VM containment. Use normal fair-class scheduling for this profile. The guest receives no host permissions to change cgroups or elevate host scheduling classes.

The scheduler and warm-buffer planner use these same resolved admission quantities and existing reservations. CPU telemetry helps tune declarations and replica concurrency; it does not let an independent agent move work or rewrite reservations.

### Limit and failure behavior

CPU ceiling exhaustion delays execution; throttling alone is not proof of guest failure or a reason to kill/restart it. Validate readiness/liveness and drain deadlines at the qualified minimum quota so throttling is not mistaken for a dead guest. Report throttling alongside queue delay, CPU pressure and request latency before recommending an increase. Guest allocation failure, per-VM containment OOM and global host OOM are three different events. The VMM and its workload helpers share a leaf execution group with group OOM killing enabled (`memory.oom.group=1`), with no protected child exceptions. Its existing per-guest device-lock supervisor lives outside that memory cap, is charged to the host reserve and protected from OOM selection; this does not claim immunity to host failure. Unexpected death of a required execution member is a VM failure. Withdraw readiness and retain placement/storage uncertainty. Release the lock and reservations only after the supervisor verifies the exact VMM identity has exited and the execution subtree has no live processes (`cgroup.events: populated=0`), plus the existing storage checks. Loss of the supervisor or uncertain exit keeps ownership blocked and invokes the existing recovery/fencing protocol; an available lock is not by itself proof the writer died. Never replay a possibly committed database write. Use bounded restart/backoff and preserve crash evidence rather than “repairing” the event by silently granting more resources.

Changes to resource declarations apply on a controlled guest restart in version one. For an in-place single-slot replacement, reserve the per-resource maximum of old and new resolved quantities first, retain the old writer until verified exit, then commit the replacement quantities before start; the two executions cannot overlap. If that reservation cannot fit, wait or use the existing relocation protocol. Actual simultaneous placements require both reservations, not a shared slot. A database follows its existing safe drain/recovery protocol; no live RAM resize, generic live migration or independent vertical autoscaler is needed.

## Keep the implementation small

Required pieces are a resource validator, a resolved runtime-profile record, the existing deterministic placement checker, a host cgroup/VMM adapter, and telemetry from those components. The CPU/memory policy adds no always-on service, scheduler plugin API, operator framework, CRD system, service mesh, QoS-class hierarchy or second metrics-control loop. App and DB guests reuse the same execution envelope; database-specific durability remains in its engine/storage contract.

Buffer policy remains as accepted in RFC-0001: start in observe mode with minimum sizing. This note adds no buffer behavior and no forecasting service or separate optimization engine.

## Qualification before enabling this policy

1. Two guests contend for CPU: compare weighted sharing, finite quota and uncapped borrowing; measure latency and throttled time. Repeat with one idle neighbor and with host management work active.
2. Fill a host to its admitted CPU, RAM and guest-count bounds, including concurrent cold starts, management work and maximum declared I/O. Measure each saturating guest's CPU share against its request; verify all three memory-failure classes, overhead/ancestor controls, no swap and control responsiveness; one isolated full-RAM guest is insufficient.
3. Attempt helper/process escape and unsupported scheduling classes; reject profiles that cannot maintain their claimed boundary.
4. Restart the host agent with guests running: recover cgroup/VM identities and the existing controller reservations without duplicate guests or released capacity.
5. Exercise actual containment OOM, helper death, supervisor loss and abrupt VMM exit during database writes. Confirm lock lifetime, subtree emptiness, single-writer recovery and no replay on uncertain outcomes; a SIGKILL alone does not test OOM behavior.
6. Verify scale-to-zero with CPU/memory telemetry scraping: observation must not keep guests awake or create a new idle compute floor.

## Decisions recommended for approval

Adopt fixed fully reserved guest RAM, fractional whole-VM CPU requests, optional CPU ceilings with bounded pool policy that can require them, qualified runtime overhead, and restart-based resource changes. Keep CPU pinning, memory overcommit/ballooning and live resizing out of version one. No implementation or deployment is authorized by this recommendation.
