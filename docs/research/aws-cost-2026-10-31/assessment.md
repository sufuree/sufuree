# Current AWS spending and Sufuree economics

Read-only assessment, October 31, 2026 Pacific / November 1 UTC. No infrastructure changes. Figures are USD before credits unless explicitly stated.

Follow-up: [all-backend consolidation and reconciled public IPv4 costs](all-backends-and-public-ip.md) replaces the earlier assumed IP subset with live address counts and models a broader scope. Its savings are alternative scenarios, not additive to this document.

## What AWS reports now

October 1–31 currently totals **$813.51 gross**, with credits offsetting the reported amount to approximately **$0 net**. October 31 has only $14.67 recorded and is still catching up. This is an estimated month, not a finalized invoice; remaining promotional credit balance/expiry was not established.

The seven completed days October 24–30 total **$175.29**, averaging **$25.04/day**. Normalized to 30 days, the operating-cost baseline is **$751.23**. This is a useful recent comparison, not a provider forecast or exact instantaneous run rate. New instances and replacements observed October 29–30 may not be fully reflected yet.

| Category | Recent 30-day equivalent |
|---|---:|
| EC2 compute category, including some data transfer | $228.38 |
| VPC, almost entirely public IPv4 | $100.90 |
| Load balancing | $87.75 |
| EC2 Other: disks, NAT and related charges | $84.64 |
| ECS/Fargate | $73.87 |
| EKS control plane | $72.00 |
| RDS | $64.42 |
| Secrets Manager | $23.85 |
| Other services | $15.41 |
| **Total** | **$751.23** |

Notable usage lines: public IPv4 approximately $100.89; fixed load-balancer hours $84.89; NAT hours $34.56; RDS instance compute $53.28. Do not add these to the category table: they are components of it. EC2 compute includes approximately $12.14 of west-region outbound transfer, which does not disappear when replacing instances.

## Current resources and migration fit

Live reads covered the seven account/region combinations containing the major billed resources, with payer-wide billing covering all linked accounts. This was a targeted refresh, not the earlier exhaustive regional inventory.

| Workload/group | Live observation | Sufuree disposition |
|---|---|---|
| Ajent production | Two running ARM `t4g.small` hosts; PostgreSQL RDS | Candidate for a qualified Linux guest. Preserve jobs, sessions and database access. Go language alone does not establish unikernel compatibility. |
| Serenity hosted | Running ARM `t4g.small`, separate durable disk | Later candidate: SQLite, credentials and single-writer recovery must survive. Keep authority Lambda/DynamoDB separate. |
| Zati sites / qualification / AMOS pilot | Three running ARM `t4g.small` hosts in us-east-1 | Select actual retained work; static sites may need no VM. Zati's prior Nanos rejection still requires resolution. Qualification machines need explicit expiry rather than automatic permanent migration. |
| IncorporateNigeria staging | Running `t3.small` | Conditional preview candidate under client scope and existing Terraform custody. |
| Blink | Fargate server 2/2 and worker 1/1 | Can investigate consolidation, but streams and background work may require continuous execution. Keep managed PostgreSQL initially. |
| Gist registry | ECS service 1/1, ALB and PostgreSQL RDS | Candidate after auth, blob/DB consistency and consumer verification. Cross-account ingress requires explicit design. |
| Ndungu chat | ECS service 1/1 | Deployment details and business/state dependencies remain unresolved; not counted as a proven port. |
| Ferro | ECS service intentionally 0/0 | Already asleep. Sufuree cannot claim savings from compute that is already absent. |
| Ajent CI | Running `t4g.large` ARM and `t3.large` x64 | About **$108.29/month compute** at observed usage. First assess bounded runners and idle shutdown. Preserve architecture and isolation from production. Not a Go-unikernel service candidate. |
| Bora observability | Running `t4g.large` plus EKS, 230 GiB of attached volumes | **$72/month EKS fee**, approximately **$48.39 compute**, plus storage/network. Keep independent evidence and recovery outside the application's shared failure domain. |
| Retired Sire production | Desk/API tasks still 1/1 each, ALB, NAT and PostgreSQL RDS | **$120.95/month across the account**. Determine remaining consumers and recovery obligations; retirement is a separate savings decision, not a Sufuree migration. |

Most existing application machines are ARM; the proposed C8i/M8i hosts are x86. Builds, native dependencies and snapshots need architecture qualification. Current source and metadata do not establish that any production workload is ready for Sufuree today.

## How much can Sufuree address?

The recent billed application/preview VM shapes account for roughly **$59/month**, excluding the identified CI and Bora instances and outbound transfer. Retained ECS after excluding Sire production contributes about **$43/month**. Together these form an approximate **$102/month application-compute pool** to investigate. This is aggregate shape/service attribution, not a resource-level cost allocation or measured CPU demand.

The larger opportunity is shared infrastructure: approximately **$67/month of load-balancing charges remain outside Sire production**, and an assumed **$40–$60/month of application public-IP costs** might be replaced by shared ingress. The IP amount is a modeling assumption inside the measured $100.90 total, not a verified removable allocation. Do not count CI, Bora or Sire addresses twice. Nor can all load balancers be retired until their protocol, exposure and availability requirements are met.

This gives a **conditional $209–$229/month replacement envelope** for retained applications and their ingress. It is not the savings: Sufuree needs its own hosts and supporting services. Existing application data/storage, transfers, identity, secrets and databases remain in the baseline unless separately retired.

AWS Price List API quotes retrieved for us-west-2, Linux, shared tenancy, On-Demand:

| Host | Capacity | Hourly | 720-hour / 30-day compute |
|---|---|---:|---:|
| `c8i.large` | 2 vCPU / 4 GiB | $0.09371 | $67.47 |
| `c8i.xlarge` | 4 vCPU / 8 GiB | $0.18742 | $134.94 |
| `m8i.xlarge` | 4 vCPU / 16 GiB | $0.21168 | $152.41 |

Four GiB has not been shown sufficient for this application set. Do not use the cheapest row to promise whole-estate savings. Even the larger hosts are candidate sizes: neither measured peak memory nor concurrent guest capacity has been qualified.

### Illustrative single-host case

Assume one warm host, ingress/coordinator on that host, no separate ALB or NAT gateway, and $20–$40/month of incremental root storage, public addressing, backup and telemetry. That allowance is a planning input, not a fully priced infrastructure bill. Existing application volumes and backups are retained separately in the baseline, avoiding a fictitious storage saving. Cross-region database traffic can increase costs and latency; those costs must fit the allowance or be added explicitly.

| Configuration | Replacement cost | Net cut against $209–$229 envelope |
|---|---:|---:|
| One `c8i.xlarge` + allowance | $155–$175 | **$35–$75/month** |
| One `m8i.xlarge` + allowance | $172–$192 | **$17–$57/month** |
| Two `c8i.xlarge` hosts, before any extras | $270+ | **Costs at least $40–$60 more** |

Therefore a useful early planning range is **about $20–$75/month saved, or 3–10% of the current gross baseline**, conditional on fitting the applications and actually retiring their old ingress and compute. Without those conditions, savings may be zero or negative. This configuration also introduces a shared host failure domain; it does not preserve the same availability as all separate existing deployments. A single-host comparison is not an HA quote.

The draft's multi-router, consensus, multicloud platform is unlikely to be the cheapest first deployment at this scale. Fast guest sleep on a warm host does not reduce the host's bill. Stopping the host can reduce that cost only if aggregate demand allows it and slower cold starts are acceptable. No workload duty-cycle or latency evidence currently justifies assigning further savings.

## Larger savings that do not require Sufuree

These are conditional scenarios, not authorized shutdowns:

1. **Retire unused Sire production runtime:** its ECS, ALB, NAT hours and IPv4 total roughly **$97/month**. Keep data/recovery separately. If its database also becomes archive-only, the gross upper bound approaches $115 before retention replacement costs; the full $121 account total is not all removable.
2. **Bound CI runtime:** at an illustrative 20% duty cycle, $108.29 of compute becomes approximately $21.66, saving **$86.63/month**. Twenty percent is an assumption, not measured job demand. Storage, addresses and replacement execution remain separate.
3. **Replace Bora's EKS orchestration while preserving its host/data and independence:** potential **$72/month control-plane saving** before incremental replacement-management costs. This needs its own qualified operating model and recovery test; do not move it onto the Sufuree host merely to obtain a lower quote.

Combined with the single-host Sufuree scenario, these non-overlapping modeled cuts total approximately **$275–$330/month**, leaving roughly **$420–$475/month gross** before database changes. This is a conditional planning target, not an immediate guaranteed bill. It excludes labor, migration overlap, extra availability requirements and any previously unpriced growth. Sire database savings are deliberately excluded here to avoid counting them again below.

## Databases as the next step

Four live databases are small, single-AZ PostgreSQL `db.t4g.micro` instances: Blink, Ajent, Gist and Sire production. Each has 20 GiB allocated and seven-day backup retention. Allocated size is not actual data size or measured workload. No database content or secrets were accessed and no restore was performed.

All RDS costs total **$64.42/month**: approximately **$53.28 instance compute** and **$11.14 storage**. If Sire production's database is retired separately, the remaining three cost approximately **$46.53/month**, including about **$38.16 compute**. These are the ceilings for the next optimization, not savings guarantees.

If retained databases can share already-paid qualified capacity, an illustrative **$15–$30/month incremental net saving** may be worth investigating after storage, WAL retention, backups and restore operation. This range is an assumption, not a quote. If a separate reliable database host is required, it can consume the entire saving. Any additional Sufuree memory/host needed for databases must be charged to this phase, not treated as free.

Do not implement database scale-to-zero as just a VM snapshot. Define durable WAL/checkpoint ordering, acknowledged-write survival, single-writer fencing, reconnect/pooling behavior, scheduled maintenance and recovery objectives. An external durable copy needs a clear commit policy; copying data only at idle shutdown can lose acknowledged transactions on host failure. Active connections and background work can prevent sleep.

Aurora Serverless v2 is one managed comparison: supported versions can auto-pause with minimum capacity zero, but feature/connection restrictions, resume latency and storage charges remain. See [AWS auto-pause documentation](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html). There is no evidence yet that moving these already-small RDS instances to Aurora would reduce the bill.

Prioritize the larger compute, ingress, CI and EKS opportunities first. Database optimization is valid, but its present retained-cost ceiling is much smaller.

## Evidence and verification

- [Machine-readable summary](summary.json), reconciled between independent account/service and service/usage billing groupings to less than one cent.
- [October daily charges and credits](daily-service-record-type.json); [recent account/service](recent-account-service.json); [recent service/usage](recent-service-usage.json); [recent account/region](recent-account-region.json).
- `live-*.json`: sanitized EC2, volume, ECS, RDS, ELB and NAT metadata; no application records, environment secrets, database passwords or session credentials saved.
- `price-*.json`: live AWS Price List API products; hourly rates normalized consistently to 720 hours, not mixed with a 730-hour month.
- [Capture scope](capture.json). Billing was read through the management-account profile; member metadata used existing organization access roles for reads only. All seven recent days were marked Estimated by AWS. No forecast API, account-wide cleanup, host login, workload test or infrastructure mutation was performed.

AWS charges for actual running instance seconds subject to minimums; see [EC2 On-Demand billing](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-on-demand-instances.html). Host billing, tenant allocation and customer charges are different measurements. Private inventory identifiers in the receipts should remain local.
