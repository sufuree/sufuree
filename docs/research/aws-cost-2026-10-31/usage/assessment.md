# Observed backend usage and migration candidates

Captured November 1 UTC / October 31 Pacific. Read-only CloudWatch queries, live ECS task-definition allocation metadata and selected local source inspection. No load tests, guest tests, host sessions, agent installations or infrastructure changes.

Window: 2026-10-25T02:41:00+00:00 to 2026-11-01T02:41:00+00:00. Metrics use 300-second periods. CPU values are percentages of the relevant EC2 instance or ECS reservation; these denominators differ.

## EC2 host CPU

| Host | Mean CPU | Highest reported CPU | Samples | Memory |
|---|---:|---:|---:|---|
| bora-obs | 12.83% | 23.53% | 2016 | Not collected |
| zati-cloud-qualification | 1.60% | 20.18% | 2016 | Not collected |
| i-0f6175ead62e99690 | 0.12% | 9.99% | 2016 | Not collected |
| zati-sites | 0.46% | 8.10% | 2016 | Not collected |
| incorporatenigeria-staging | 0.57% | 1.88% | 2016 | Not collected |
| ajent-social-ci-arm64-1 | 4.05% | 93.73% | 2016 | Not collected |
| ajent-social-ci-x64-1 | 1.41% | 98.34% | 2016 | Not collected |
| serenity-hosted | 0.36% | 12.42% | 2016 | Not collected |
| ajent 82b1e | 0.88% | 52.56% | 505 | Not collected |
| ajent 9c486 | 0.94% | 47.92% | 506 | Not collected |

No CWAgent metrics were listed in the seven inspected account/region combinations. Standard EC2 CPU/network data does not supply host memory. This does not rule out memory telemetry under another custom namespace or external monitoring system. Zero memory must never be inferred from missing data.

The two current Ajent instance IDs have only about 42 hours of samples; most other series cover seven days. EC2 host CPU includes OS and all co-resident work, not solely the Go process. The CI machines are included for context and remain separate from application placement. Peaks show build activity despite low averages.

## ECS service usage

| Service | Mean CPU | Highest reported CPU | Mean memory | Highest reported memory | Current allocation per task |
|---|---:|---:|---:|---:|---|
| blink-worker | 0.57% | 3.01% | 1.50% (~7.7 MiB) | 1.76% (~9.0 MiB) | 0.25 vCPU / 512 MiB |
| blink-server | 0.58% | 2.61% | 1.21% (~6.2 MiB) | 1.95% (~10.0 MiB) | 0.25 vCPU / 512 MiB |
| ferro-hosted | No data | No data | No data | No data | 0.5 vCPU / 1024 MiB |
| ndungu-chat | 0.04% | 0.90% | 1.17% | 1.17% | Unresolved |
| gist-registry | 0.02% | 87.99% | 4.72% (~193.3 MiB) | 9.67% (~396.0 MiB) | 1 vCPU / 4096 MiB |
| sire-production-desk | 0.61% | 37.37% | 11.35% (~116.2 MiB) | 17.87% (~183.0 MiB) | 0.5 vCPU / 1024 MiB |
| sire-production-api | 0.09% | 23.96% | 1.37% (~7.0 MiB) | 1.56% (~8.0 MiB) | 0.25 vCPU / 512 MiB |

MiB conversions use the current task memory allocation and assume that allocation applied to the observed metrics. Historical task-definition changes were not exhaustively reconstructed. ECS service Average summarizes task usage; Maximum represents the highest reported task use. Do not multiply a two-replica average by one task and present it as total service memory. Short spikes may disappear in AWS aggregation, so observed maxima are not memory limits. See [AWS metric semantics](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/service_utilization.html).

Ferro has zero desired/running tasks; absent utilization is expected for its sleeping service, not a failed or free-memory measurement. Ndungu chat has metrics but its task allocation was not present in the initial service response, so no MiB figure is inferred. Sire metrics remain historical/current residual evidence, not a decision to migrate the retired product.

Gist is especially instructive: a low 0.02% mean CPU coexists with a reported maximum near 88% of its reservation. Design for wake/startup and concurrent bursts, not just averages.

## Language and compatibility evidence

- Ajent: local Dockerfile builds `cmd/ajentd` as a static Go binary; its package.json is a local preview/dev dependency, not proof that production needs a Node server. Deployed image-to-source equivalence was not independently verified.
- Serenity: local Go module, including SQLite and filesystem/keyring dependencies. Low host CPU does not qualify its locking, credentials or durable-state behavior on Nanos.
- Gist hosted: local Go module with PostgreSQL and S3 dependencies. Candidate for qualification; no guest execution established.
- Zati hosted/controller: existing Go-based deployment and prior documented Nanos rejection. Required subprocess and lock/custody semantics still need qualification; being Go is not sufficient.
- Blink, Ndungu chat, client preview and site hosts: utilization collected where exposed, but deployed-language/source mapping is incomplete in this bounded read. They are not silently classified as compatible Go applications.

Nanos/OPS documents Node packages as well as Go support: [OPS introduction](https://docs.ops.city/ops). That supports a Node runtime experiment, not blanket Next.js compatibility. Build assets outside the guest, then qualify the exact runtime, native modules, subprocess/worker behavior, writable caches, TLS and shutdown. Static-export-compatible Next.js sites can become static assets and avoid a Node server entirely: [Next.js static exports](https://nextjs.org/docs/app/guides/static-exports). Dynamic server features require a supported runtime.

## Conclusion and missing measurement

Observed CPU is low enough to justify investigating a much smaller shared backend host. ECS memory is also modest for the inspected services. The main sizing gap is actual EC2 application/host memory and transient peaks. These receipts support an experiment, not a claim that all workloads fit a particular guest allocation or that every Go/Node application runs unmodified on a unikernel.

Before setting migration capacity: collect bounded per-service RSS/working-set and peak memory for EC2 workloads using an existing qualified monitoring path, or an explicitly implemented observability change. Include busy jobs, startup, TLS and concurrent requests. Keep per-app image/source identity and timestamp coverage with the measurements. Do not install an agent or invoke a remote command merely to fill this gap during a read-only billing assessment.

Raw metric responses, query definitions, source labels and sanitized task allocations are in this directory. No database contents, credential values, task environment variables or request payloads were saved.
