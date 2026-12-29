# All-backend consolidation and public IPv4 reconciliation

Follow-up to the [initial assessment](assessment.md), captured November 1 UTC / October 31 Pacific. Read-only AWS metadata and pricing queries; no infrastructure changes.

## The $101 IPv4 charge is explained

AWS bills public IPv4 at **$0.005 per address-hour**, or **$3.60 per address per 30 days**. This applies to in-use addresses, including AWS-service public addresses, as well as idle addresses. See [AWS VPC pricing](https://aws.amazon.com/vpc/pricing/).

Live network-interface associations contain **28 unique public IPv4 addresses**:

| Association | Addresses | 720-hour equivalent |
|---|---:|---:|
| Load balancers | 12 | $43.20 |
| EC2 instances | 10 | $36.00 |
| ECS task interfaces | 5 | $18.00 |
| NAT gateway | 1 | $3.60 |
| **Total** | **28** | **$100.80** |

The October 24–30 billing query records **4,708.684728 address-hours costing $23.543424**, or **$100.900387 normalized to 30 days**. Slightly more than 28 continuous addresses is consistent with address turnover during task/instance replacement. Only **$0.001857** of the seven-day charge is idle-address usage. This is not a large pile of forgotten unassociated Elastic IPs.

Regional counts reconcile too: 18 in us-west-2, 7 in us-west-1 and 3 in us-east-1. Elastic IP reads were cross-checked against interface associations with no additional unmatched addresses in the inspected regions. This explains the measured billing quantity; it does not establish that every address is operationally necessary.

The five load balancers account for:

| Load balancer | Current public addresses |
|---|---:|
| `ecs-express-gateway-alb-f7ffdd24` | 4 |
| `blink-production-ac89a83` | 2 |
| `public-edge-e8e180d` | 2 |
| `gist-registry` | 2 |
| `sire-production` | 2 |

These counts are observed interface associations, not an assumption of one address per load balancer. The separate **$87.75/month load-balancing service charge** is additional to their $43.20 public-IP component; both appear in the existing $751.23 total, in different billing categories.

EC2 addresses belong to two CI machines, Bora, three east-region Zati/AMOS/site machines, IncorporateNigeria staging, Serenity and two Ajent production hosts. ECS associations account for four management-account tasks and one Gist task; exact task-to-service mapping was not separately fetched. RDS visibility metadata was read, but no additional public address charge was assigned to databases without an observed association.

## How Sufuree could remove most of these addresses

Use one or two public ingress addresses, then private guest networking and host/path routing for the applications. Individual guest microVMs do not inherently need public IPv4 addresses. Host-level outbound translation could serve private guests without a separately billed AWS NAT gateway, provided capacity, policy, failure and abuse controls are qualified. Keep management interfaces private and restrict public ingress to intended application protocols.

Two existing CI addresses remain outside this model. Replacing the other 26 addresses with one or two public addresses gives **3–4 total addresses**, costing **$10.80–$14.40/month**. That is roughly **$86–$90/month in net IPv4 savings**, conditional on retiring all old interfaces/services. No assumption of CI address removal is needed.

Additional independent monitoring or management infrastructure can add addresses/cost. If a managed ALB/NLB or AWS NAT gateway remains necessary, its charges must stay in the model. Changing tasks to private addresses behind a new NAT gateway is not automatically cheaper.

This opportunity comes from shared ingress and networking. Sufuree could provide it, but unikernel packaging is not required to realize it.

## What “all backends” means in this model

Include application EC2 instances, ECS services and the Bora runtime; leave CI runners and managed databases outside. Preserve storage, backups, secrets, transfer and small managed services unless a separate replacement is established. Suitable existing Lambda/DynamoDB paths cost very little and need not be rewritten for uniformity.

Sire is retired: its costs are in the current baseline, but its runtime should be retired if no consumers remain, rather than treated as a new migration target. The broad model assumes its old runtime/networking disappears either through that authorized retirement or qualified replacement. Its database is retained in this phase. Savings cannot be added again to the earlier Sire-retirement scenario.

All-backend support would require qualified Linux guests as well as any supported unikernel guests, plus workloads that stay running. Streams, schedulers, credential custody, PostgreSQL clients and Bora's operational services cannot all be presumed to sleep on HTTP idleness. Existing ARM deployments require x86 build/runtime qualification for the quoted host family.

## Broader cost model

The approximate current replacement pool is:

| Existing cost removed or replaced | Monthly equivalent |
|---|---:|
| Backend EC2 compute excluding CI and identified outbound transfer | ~$108 |
| ECS/Fargate services | ~$74 |
| EKS control plane | $72 |
| Load balancers | ~$88 |
| NAT gateway hours | ~$35 |
| Public IPv4 excluding the two CI addresses | ~$94 |
| **Total pool** | **~$471** |

That leaves roughly **$280/month** of the $751 baseline: CI, databases, storage/recovery, transfer, secrets and other services. Those costs remain even if every backend process moves. This is a rounded scenario, not an exact resource-level allocation; billing lag and newly changed machines remain limitations.

Live us-west-2 On-Demand prices: `m8i.xlarge` (4 vCPU/16 GiB) is $0.21168/hour or **$152.41/720 hours**; `m8i.2xlarge` (8 vCPU/32 GiB) is $0.42336/hour or **$304.82/720 hours**. Receipts are stored alongside this document.

| Destination scenario | New platform cost | Estimated total AWS cost | Estimated reduction |
|---|---:|---:|---:|
| One 16 GiB host, aggressive capacity assumption | $172–$192 | **$452–$472/month** | **$279–$299/month** |
| One 32 GiB host, more capacity | $325–$345 | **$605–$625/month** | **$126–$146/month** |
| Two 16 GiB hosts | $345–$365 | **$625–$645/month** | **$106–$126/month** |

One-host scenarios include $20–$40 of incremental root storage, public addressing, backup/telemetry and small external monitoring allowance; two-host scenarios include $40–$60. These are planning allowances, not a full quoted bill of materials. Existing application data volumes/backups are retained in the $280 remainder, not counted as eliminated. Any extra transfer, platform services or independent monitoring cost beyond the allowance reduces savings dollar for dollar. No labor or migration overlap is included.

**Do not treat the 16 GiB scenario as validated.** Current backend EC2 allocations alone total 22 GiB before the ECS tasks: seven small 2-GiB machines and Bora's 8-GiB machine. Allocations are not measured working sets, but this makes fitting all services into 16 GiB an aggressive assumption. Conversely, a 32-GiB host is only a candidate, not proof of sufficient CPU, memory or I/O. Peak usage and concurrent execution need measurement before selecting capacity.

Two hosts do not automatically establish high availability. Failover requires spare capacity, fencing, durable state recovery and routing that survives host loss. Moving Bora onto the same host as the applications also removes failure independence; either preserve its existing independent placement and recalculate, or provide an independently qualified external observer. These differences matter when comparing the scenarios to today's deployment.

The earlier $20–$75 saving addressed a smaller retained-application pool and used an assumed removable-IP subset. This broader calculation includes replacing EKS, all backend networking and the old Sire runtime, with the IPv4 count now reconciled. It is an alternative scenario, **not an additional saving to stack on top of the earlier model**.

## Decision implication

All-backend consolidation is economically plausible, especially for public addressing and ingress. The first useful engineering measurement is the retained backends' simultaneous peak memory, CPU and persistent I/O. If they require 32 GiB or multiple hosts, the realistic cloud-bill reduction is closer to **$100–$150/month** under this model. The **roughly $300/month** reduction requires a much leaner single-host fit and the corresponding availability tradeoff. Independent CI scheduling and later database changes can be considered separately, without double-counting savings.

Evidence: [IPv4 reconciliation](ipv4-summary.json), `ipv4-*-eni.json`, `ipv4-*-elastic.json`, [capture scope](ipv4-capture.json), [recent usage billing](recent-service-usage.json), and `price-m8i-*.json`. No deployment, shutdown, address release, networking edit, database change or workload benchmark was performed.

## Owner clarification and smaller initial host

The owner clarified after this assessment that there are no clients, and selected one public IP per Sufuree instance with private backend IPs. Size for personal use and actual concurrent demand. The earlier 32-GiB scenario is a capacity comparison, not the initial sizing recommendation. Investigate a single 4–8-GiB nested-KVM host first; measure peak working sets and resize only if necessary. No production migration or resource shutdown follows from this clarification.

Live AWS Linux On-Demand catalogs in Oregon and Northern Virginia both list `a1.metal` as the cheapest bare-metal option inspected: 16 ARM cores, 32 GiB, $0.408/hour = $293.76 per 720 hours, before IP/storage. The Oregon offering API lists it in two AZs; this is a listing, not a capacity reservation. The cheapest x86 bare-metal type verified there is `c5n.metal`, $3.888/hour = $2,799.36 per 720 hours. Current Oregon `a1.metal` Spot observations were also $0.408/hour; no Spot saving was observed in that query. This was not an all-region or commitment-discount search.

Smaller Oregon nested-virtualization candidates: `c7i-flex.large` (2 vCPU/4 GiB) $61.05/month compute; `m7i-flex.large` (2 vCPU/8 GiB) $68.95/month; `c8i.large` (2 vCPU/4 GiB) $67.47/month. Each uses one $3.60/month public IPv4 address. AWS lists C7i-flex/M7i-flex/C8i among supported nested-virtualization families. Qualify the selected host image, KVM, guest and resource limits before treating it as runnable. An 8-GiB host plus one IP and modest root storage suggests a $75–$85/month initial platform allowance, excluding existing application data, databases, backups, transfer and any separate CI/monitoring. This is not the entire replacement AWS bill.

Sources: local `bare-metal-prices-*.json`, `small-nested-host-prices.json`, `a1-metal-spot-us-west-2.json`; [AWS nested virtualization](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/amazon-ec2-nested-virtualization.html) and [A1 specifications](https://docs.aws.amazon.com/ec2/latest/instancetypes/pg.html).
