# NEXOPS | Product vision, backend architecture and delivery roadmap

**Status** — Engineering proposal for the existing NEXOPS repository. Only the current-state section describes implemented functionality. Milestones, technology choices and examples elsewhere are proposals.

**Product goal** — Help a small operations team answer three questions from one place. Which workloads are unhealthy? What changed before the failure? What evidence supports the next action?

**First release** — A self-hosted team can enroll a Linux Docker host, inspect its resource history, search container logs and receive a useful alert. A subsequent eBPF preview adds network relationships on supported hosts. Basic monitoring must remain usable without eBPF.

See [Technology decisions](TECH_STACK.md#open-source-alternatives-and-licensing) for the preferred self-hosted components and adoption criteria.

## Contents

1. [Users and outcomes](#users-and-outcomes)
2. [Current backend](#current-backend)
3. [Investigation workflows](#investigation-workflows)
4. [Target architecture](#target-architecture)
5. [Migration plan](#migration-plan)
6. [Agent and eBPF design](#agent-and-ebpf-design)
7. [Telemetry and storage](#telemetry-and-storage)
8. [Feature roadmap](#feature-roadmap)
9. [Access and operations](#access-and-operations)
10. [Delivery milestones](#delivery-milestones)
11. [Product references](#product-references)

## Users and outcomes

| User | Question | Useful output |
|---|---|---|
| Backend developer | Why did the checkout endpoint slow down? | A trace with dependency timing and deployment context |
| On-call engineer | Which failures belong to the same incident? | A grouped alert, impact window and timeline |
| Platform engineer | Which workloads depend on this database? | A time-filtered dependency graph with evidence for each edge |
| Startup operator | Can I monitor a few Docker hosts without a dedicated observability team? | One enrollment workflow and useful default dashboards |
| Infrastructure owner | Can we reduce unused capacity safely? | Utilization history, peak demand and a reversible sizing proposal |
| Organization administrator | Who can view production logs or make changes? | Explicit permissions and an audit history |

The initial audience is teams running Docker on Linux. Kubernetes, multi-cloud discovery and enterprise identity become useful once a team can diagnose a single-host failure reliably.

## Current backend

The repository contains **four Go modules**. The following inventory is based on source inspection. Integration with live Docker, Kafka, PostgreSQL and email infrastructure still needs end-to-end verification.

| Module | Implemented behavior | Main gap |
|---|---|---|
| [Identity and organization](../backend/services/identity-organization-service/) | Registration, bcrypt, email verification, JWT login, refresh rotation, logout, default organization and membership lookup | Incomplete organization management and permission enforcement |
| [Email](../backend/services/email-service/) | Kafka verification and welcome consumers, HTML templates, console and Resend providers | Permanent failures can stall delivery. No automated tests were found |
| [Infrastructure agent](../backend/services/infrastructure-agent/) | Central manager for enrollment, heartbeat, revocation, PostgreSQL inventory and server-sent events (SSE) | Subscriber state is local to one process |
| [Docker agent](../backend/services/docker-agent/) | Local Docker discovery, events, periodic inventory, persisted credentials, health checks and OTLP metrics export | Broader host monitoring, historical analysis and eBPF remain future work |

### Existing request paths

- **Signup** — Identity creates a user and verification token, then publishes a Kafka event. Email renders and sends the link. Login requires a verified account.
- **Enrollment** — The manager resolves the user's organizations through identity. An authorized member requests an enrollment token. The agent redeems it for a credential and persists that credential locally.
- **Monitoring** — The agent reports runtime health and inventory. The manager updates the latest snapshot and signals subscribed dashboards. The agent can separately export metrics over OTLP, the OpenTelemetry Protocol.
- **Revocation** — The manager scopes revocation to an organization. Subsequent heartbeat updates require a credential belonging to an active agent.

### Fix before expanding scope

| Priority | Evidence | Failure mode | Required behavior |
|---|---|---|---|
| P0 | [Registration](../backend/services/identity-organization-service/internal/application/identity/auth.go) | A publish failure is logged after the user is created. The user can be left without a verification email | Persist the user, verification record and delivery request atomically. Support safe resend |
| P0 | [Consumer](../backend/services/email-service/internal/transport/messaging/kafka/consumer.go) and [expiry validation](../backend/services/email-service/internal/application/email_identity.go) | An expired message can be retried forever, delaying later deliveries | Classify permanent errors, bound transient retries and quarantine failed messages |
| P1 | [Manager handlers](../backend/services/infrastructure-agent/internal/transport/http/manager.go) | Organization membership alone cannot distinguish a viewer from an administrator | Check action-specific permissions as well as organization membership |
| P1 | [Agent service](../backend/services/infrastructure-agent/internal/application/agent_service.go) | Every successful heartbeat signals inventory subscribers, including unchanged heartbeats | Emit separate state-change events and suppress redundant inventory refreshes |
| P1 | [SSE handler](../backend/services/infrastructure-agent/internal/transport/http/manager.go) | Subscribers on another replica can miss changes | Provide snapshot recovery and shared fan-out before using multiple replicas |

## Investigation workflows

The following examples describe desired behavior. Numbers and findings are illustrative.

### 1. Slow checkout API

**Trigger** — Checkout p95 latency rises from 100 ms to 5 seconds. The 95th percentile is the duration at or below which 95% of requests completed.

1. Compare request volume, errors and latency against a comparable healthy window.
2. Open slow traces and determine whether time is spent in application code, a database call or another service.
3. Align the slow spans with CPU saturation, connection pool waits, TCP retransmissions and recent releases.
4. Show the strongest explanation, contradictory evidence and a verification step.

**Decision** — If database spans dominate, inspect query plans and pool usage. Network latency alone cannot identify a specific SQL statement. Confirm recovery using the same endpoint, traffic range and percentile.

### 2. Repeated container restarts

**Trigger** — The payment container restarts repeatedly while other services on the host remain healthy.

Capture the previous container identity, restart count, exit reason, memory limit, peak usage, runtime events and final log lines. Preserve the timeline when a replacement container gets a new ID. Check for an explicit out-of-memory event before attributing the crash to memory exhaustion.

**Decision** — Show whether the evidence supports a memory limit, application exception or configuration change. Verify the fix by observing the workload through a comparable traffic peak.

### 3. Automatic service discovery

**Trigger** — An engineer wants to know which services could be affected by a database restart.

Group observed connections by workload and destination. Resolve addresses using container metadata at observation time. Store first seen, last seen, volume and evidence source. Mark unresolved destinations explicitly.

```mermaid
flowchart TD
    G[API gateway] --> O[Orders]
    G --> U[Users]
    O --> P[Payments]
    O --> I[Inventory]
    P --> D[(PostgreSQL)]
    I --> R[(Valkey)]
    O --> K[Kafka]
    K --> N[Notifications]
```

**Decision** — Highlight observed clients of the affected dependency. Distinguish direct network connections from logical producer-consumer relationships, which need broker or application evidence. A quiet monitoring window can omit legitimate dependencies.

### 4. Trip assignment delayed by Kafka backlog

**Trigger** — Trips wait longer for a driver while the consumer group falls behind.

Compare per-partition lag, incoming rate, processing rate, rebalances, downstream call durations, database waits and deployment markers. Check whether every partition is slow or only one partition is overloaded.

**Decision** — If database waits rose before processing slowed, investigate the database before increasing consumer concurrency. If one partition dominates, inspect key distribution. Close the incident only after lag declines and trip assignment latency recovers.

### 5. Infrastructure cost review

**Trigger** — A team wants to reduce monthly hosting costs.

Compare multiple weeks of CPU, memory, disk and network demand against allocated capacity. Account for peaks, failover headroom, scheduled jobs and growth. Combine usage with actual provider prices or a user-supplied rate card.

**Decision** — Rank candidates by estimated savings and operational risk. Show the pricing assumptions, propose a small reversible change and compare cost and latency afterward. Without price data, report idle capacity only.

## Target architecture

Start with **two deployable NEXOPS applications**. PostgreSQL and any telemetry stores are additional runtime dependencies. Keep the control plane responsible for configuration and access. Keep telemetry collection, buffering and export separate from user-facing requests.

```mermaid
flowchart TD
    UI[Dashboard] -->|HTTPS and SSE| Core
    subgraph Central deployment
        Core[NEXOPS Core] --> DB[(PostgreSQL)]
        Core --> Worker[In-process delivery worker]
        Worker --> Mail[Email provider]
        Core -->|Scoped queries| Store[(Telemetry storage)]
        Ingest[OTLP receiver] --> Store
    end
    subgraph Customer Linux host
        Docker[Docker collector] --> Agent[NEXOPS Agent]
        Host[Host collector] --> Agent
        Kernel[Optional eBPF collector] --> Agent
        Logs[Optional log collector] --> Agent
    end
    Agent -->|Enrollment and heartbeat| Core
    Agent -->|Batched telemetry| Ingest
```

The receiver can initially be an existing OpenTelemetry Collector or a bounded ingestion module in Core. The diagram shows logical responsibilities. An external collector adds a separate infrastructure process.

### Application boundaries

| Proposed location | Responsibilities |
|---|---|
| `backend/core/cmd/server` | Startup, configuration validation and graceful shutdown |
| `backend/core/internal/modules/auth`, `user`, `organization`, `membership` | Credentials, sessions, invitations, roles and permission checks |
| `backend/core/internal/modules/agent`, `inventory` | Enrollment, credential lifecycle, health state and latest snapshots |
| `backend/core/internal/modules/ingestion`, `metrics`, `topology` | Authenticated batches, scoped queries and dependency evidence |
| `backend/core/internal/modules/alerting`, `incident`, `notification`, `audit` | Rules, incident lifecycle, delivery and action history |
| `backend/core/internal/platform` | Database pools, logging, middleware, telemetry and event infrastructure |
| `backend/core/internal/workers` | Outbox delivery, retention and scheduled evaluations |
| `backend/nexops-agent/internal/collectors` | Docker, host, process, network, logs and optional eBPF sources |
| `backend/nexops-agent/internal/pipeline`, `buffer`, `exporters` | Normalization, filtering, batching, backpressure and delivery |
| `backend/nexops-agent/internal/registration`, `config`, `health` | Enrollment, capability reporting and local health |
| `backend/nexops-agent/bpf` | Kernel programs, generated bindings and compatibility tests |
| `backend/deployments`, `backend/go.work` | Deployment examples and multi-module development |

Each module owns its writes and exposes small Go interfaces. Keep handlers responsible for transport, application services responsible for decisions and repositories responsible for persistence. Introduce new modules when their first workflow is implemented.

### When to extract another service

| Candidate | Signal that warrants independent deployment |
|---|---|
| Telemetry ingestion | Sustained batches or queue pressure degrade login and dashboard latency despite resource limits |
| Email delivery | Provider throttling, delivery backlog or an independent release schedule requires isolated workers |
| Alert evaluation | Evaluations miss their scheduled interval under peak load |
| Logs | Storage throughput or retention needs differ materially from metrics |
| AI investigation | Model inference requires separate compute, data controls or scaling |
| Identity | Multiple products need a shared identity provider |

Keep Kafka during migration. Remove it only after confirming that all producers and consumers have moved and outstanding events have drained. Reconsider streaming infrastructure if multiple consumers need durable replay. Add Valkey or another shared channel only when cross-instance coordination is required.

## Migration plan

Preserve existing agent credentials, organization IDs, frontend routes and email links throughout migration. Treat the directory names above as destinations.

1. **Record contracts.** Capture representative requests and responses for registration, verification, refresh, organization lookup, enrollment, heartbeat, listing, SSE and revocation. Include invalid credentials, expired tokens and cross-organization denials.
2. **Stabilize delivery.** Fix poison messages in the existing consumer first. Add a durable verification delivery request in the same transaction as account creation. Use stable event IDs so replay is safe.
3. **Introduce Core.** Move identity and organization functions behind Go interfaces. Preserve signing configuration and token validation semantics. Compare old and new authorization decisions using fixtures.
4. **Move the manager.** Replace its HTTP membership lookup with an in-process interface. Keep existing agent routes and enrollment semantics. Rehearse database migration on a disposable copy and verify record counts and ownership.
5. **Move email delivery.** Run an in-process worker that claims pending rows with leases, retries transient failures and records delivery status. Switch one delivery path at a time. Drain Kafka before retiring its consumer. Keep provider idempotency keys where supported.
6. **Generalize Docker Agent.** Wrap existing discovery, status and telemetry implementations behind the collector interface. Preserve the state file and configuration aliases so upgrades do not force reenrollment.
7. **Roll out gradually.** Upgrade a test host, then a small group. Compare enrollment failures, email backlog, inventory freshness, duplicate notifications and agent resource usage. Retain the previous binaries and compatible schema until the rollback window closes.

**Rollback rule** — Pause rollout on tenant isolation failures, missing credentials, lost deliveries or unexplained data discrepancies. Stop the new writer before restoring the old one. Reconcile outstanding events by ID. Avoid destructive schema changes until both versions have passed verification.

## Agent and eBPF design

### Collector lifecycle

Each collector declares a name, capabilities and requirements. The supervisor checks support, starts enabled collectors, records health and stops them with a deadline. A failed optional collector should expose a reason and leave other sources active.

Illustrative Go interface for a long-running collector:

```go
type Collector interface {
    Name() string
    Check(ctx context.Context) error
    Run(ctx context.Context, sink Sink) error
    Health() Health
}
```

Here, Sink represents a bounded telemetry destination and Health carries status, last success, last error and dropped observations. Run owns cleanup when its context is cancelled. Keep startup checks separate from collection so the agent can explain why a capability is unavailable.

Proposed configuration, **not accepted by the current binaries**:

```yaml
collectors:
  docker:
    enabled: true
  host:
    enabled: true
    interval: 15s
  logs:
    enabled: false
  ebpf:
    enabled: false
    features:
      tcp: true
      dns: false
      profiling: false
pipeline:
  batch_interval: 5s
  max_buffer_bytes: 16777216
```

These values are initial test settings. Measure CPU, memory, network volume and data loss under representative workloads before selecting defaults.

### eBPF rollout

Use Go for the userspace collector. Evaluate C kernel programs with cilium/ebpf bindings and CO-RE portability where kernel BTF information is available. Validate each capability on the Linux distributions and kernel configurations the team intends to support.

| Capability | Output | How to verify |
|---|---|---|
| TCP connection tracking | Connection counts, durations and observed peers | Compare with known client and server traffic in a controlled test |
| TCP performance | Round-trip estimates and retransmission counts | Compare healthy traffic with a controlled degraded network |
| Container attribution | Workload identity derived from cgroups and runtime metadata | Restart containers and confirm old events retain their original owner |
| DNS monitoring | Resolution latency and errors where observable | Exercise successful and failed lookups and verify privacy controls |
| Process lifecycle | Start and exit counts grouped by workload | Run short-lived jobs and compare totals with runtime events |
| Disk and filesystem activity | I/O duration distributions and activity summaries | Compare against a controlled storage workload |
| Continuous profiling | Sampled CPU stack summaries | Check symbols, sampling overhead and unsupported runtimes |

**Compatibility and safety**

- Detect feature availability at runtime. Report unsupported kernels, missing permissions and unavailable metadata separately from healthy zero activity.
- Enable each feature explicitly. Keep collection metadata-only by default, exclude packet contents and avoid collecting command-line arguments or environment variables.
- Restrict privileged collection to the smallest component practical. Evaluate a separate local helper if the main agent would otherwise need broad privileges.
- Bound kernel maps, event buffers and export queues. Publish lost-event counters. Clean up resources during upgrades and shutdown.
- Validate attribution across reused IPs, host networking, NAT, proxies and short-lived containers. Mark ambiguous relationships as unknown.
- Encrypted traffic can obscure application details. Combine network observations with OpenTelemetry spans, database metrics and broker instrumentation before drawing application-level conclusions.

## Telemetry and storage

### Data flow

1. Collect observations at the host and label them with stable agent and workload identities.
2. Normalize timestamps, units and names. Remove sensitive values before buffering or export.
3. Batch and compress records. Apply bounded retries with jitter during temporary outages.
4. Authenticate the agent at ingestion. Derive the organization from its credential and reject mismatched resource claims.
5. Store snapshots separately from historical signals. Validate organization scope again when reading, aggregating or exporting.
6. Notify dashboards about meaningful changes. Reconnect using a fresh snapshot or replay cursor after a missed event.

### Proposed storage choices

| Data | Starting point | Retention and cost considerations |
|---|---|---|
| Users, roles, agent registry, alerts and audit records | PostgreSQL | Back up relational state and regularly test restoration |
| Current inventory | PostgreSQL JSONB snapshot with observation time | Avoid writing identical large snapshots on every heartbeat |
| Historical metrics | Evaluate VictoriaMetrics or an existing Prometheus-compatible backend | Define raw and downsampled windows based on query needs |
| Container logs | Evaluate ClickHouse when volume justifies a dedicated store | Apply redaction, per-tenant quotas and deletion policies |
| Distributed traces | OpenTelemetry with Jaeger and compatible storage | Sample routine requests and retain representative errors and slow traces |
| Topology | Aggregated time-windowed edges in PostgreSQL initially | Expire stale edges and retain evidence timestamps |

Choose one metrics backend first. Introduce logs and traces independently as the relevant workflows mature. Keep request IDs, raw URLs, email addresses and other unbounded values out of metric labels.

### Reliability contracts

- **Heartbeat** — Track last contact separately from last successful inventory capture. A reachable agent can report an unavailable Docker daemon.
- **Inventory** — An omitted list means no inventory update. An explicitly empty list means a successful scan found no containers. Reject stale snapshots using a per-agent sequence or equivalent ordering mechanism.
- **Telemetry** — Expose queue depth, dropped records, export failures and last successful export. Prefer an explicit data gap over unbounded host memory use.
- **Email** — Record pending, claimed, delivered, retryable and terminal states. Expire old verification requests. A worker crash after provider acceptance can cause replay, so deduplicate where possible.
- **Live updates** — Coalesce duplicate events. Use SSE to signal change and fetch authorized state from the API. Revalidate long-lived sessions when permissions change.

## Feature roadmap

### Infrastructure and application performance

| Area | First useful capability | Later expansion |
|---|---|---|
| Host health | CPU, memory, disk capacity, disk I/O and bandwidth per interface | Process attribution, GPU utilization and capacity forecasts |
| Containers | State, restarts, limits and resource history | Fleet comparisons, image changes and upgrade status |
| Application performance monitoring (APM) | Request rate, error rate and p50/p95/p99 by normalized route | Trace waterfalls, service comparisons and release regressions |
| Dependencies | Database duration, pool waits and outbound API latency | Valkey or Redis hit rates, Kafka partition lag and broker health |
| Availability | Scheduled endpoint checks and failure history | Regional probes and service-level objectives |
| Kubernetes | Cluster, namespace, node, pod and workload identity | Scheduling failures, rollout health and autoscaling context |
| Multi-cloud | Read-only resource inventory with account and region filters | Pricing imports, cross-account usage and savings reports |

### Centralized logging

Start with opt-in container stdout and stderr. Preserve timestamps, stream, host, workload and source position. Support live tail, time-range search, full-text filtering and structured fields. Add duplicate grouping, error signatures and links to traces where correlation IDs exist. Handle rotation and restarts without silently skipping data. Give each organization a retention policy, volume budget and a way to delete sensitive records.

### Alerting and incident response

A rule specifies a signal, scope, threshold, evaluation window, minimum duration, severity, owner and recovery condition. Model missing data separately from normal values.

**Example** — A proposed rule opens a warning after three restarts of the same workload in ten minutes. Group repeated notifications by organization, workload and rule. Include recent deployment and runtime events. Resolve only after a configured healthy period with fresh telemetry.

Add maintenance windows, silences, email, Slack and webhook routing, escalation policies and on-call schedules. Preserve acknowledgement, ownership, mitigation and resolution timestamps. Define service-level indicators (SLIs), objectives (SLOs) and error budgets before promising contractual service levels (SLAs).

### AI-assisted investigation

Begin with read-only investigation over tenant-scoped evidence. Build the incident timeline deterministically before asking a model to summarize it.

| Capability | Required evidence or constraint |
|---|---|
| Natural-language questions | Allowlisted, time-bounded queries with enforced organization scope |
| Root cause hypotheses | Linked observations, supporting and conflicting signals, uncertainty and next checks |
| Anomaly detection | A comparable historical baseline and evaluation against known incidents |
| Predictive monitoring | Trend window, expected exhaustion range and confidence limits |
| Deployment correlation | Release timestamps, versions, affected workloads and before/after measurements |
| Historical incident search | Access-controlled retrieval of prior incidents and verified resolutions |
| Incident summaries and postmortems | Confirmed timeline, impact, mitigation, open questions and assigned actions |
| Remediation suggestions | Approved runbooks, prerequisites, expected outcome and rollback procedure |

Treat logs as untrusted data. Keep model suggestions separate from execution. If data is missing, report the gap. Evaluate the feature with replayed incidents, checking evidence accuracy, unsupported claims and time to a useful next step.

### Runtime security and automation

Add optional alerts for unexpected processes, unusual outbound destinations, sensitive file changes, configuration drift and runtime policy violations. Link images to vulnerability scan reports with scan timestamps. Keep security findings distinguishable from availability alerts.

For remediation, begin with a proposed action and a dry run. Require a scoped permission, an explicit target, an approval record, a timeout and a rollback plan. Limit the first release to predefined actions. Later candidates include restarting an unhealthy workload, reverting a deployment, scaling replicas, triggering CI/CD and reviewing unused resources for cleanup. Verify service health afterward and preserve an audit record.

### Enterprise and self-hosted operation

Provide documented installation, version compatibility, backups, restore drills, retention controls and upgrade paths. Later add single sign-on, organization provisioning, fine-grained permissions, audit exports and deployment-specific compliance reporting. Make external telemetry and AI providers optional so customers can keep data within their environment.

## Access and operations

Proposed minimum role matrix. Current agent administration uses organization membership and does not yet implement these distinctions.

| Action | Owner | Admin | Viewer |
|---|---|---|---|
| View inventory and aggregate metrics | Yes | Yes | Yes |
| Read sensitive logs and traces | Explicit grant | Explicit grant | Explicit grant |
| Enroll or revoke agents | Yes | Yes | No |
| Configure alerts and integrations | Yes | Yes | No |
| Manage ordinary members | Yes | Yes | No |
| Transfer ownership or delete organization | Yes | No | No |
| Approve production remediation | Separate permission | Separate permission | No |

Enforce permissions on every API, stream, export and background operation. Bind agent credentials to one organization and an allowed set of write operations. Protect transport with TLS, redact tokens in diagnostics, and test revocation and credential rotation. A read-only Docker socket mount still grants meaningful access to the daemon. Review the actual operations required by each collector.

### Operational dashboard for NEXOPS itself

Track API latency and error rate, database pool pressure, heartbeat age, latest inventory age, active SSE connections, agent CPU and memory, dropped telemetry, ingestion delay, worker backlog, oldest pending email and terminal delivery failures. Separate a monitored workload outage from a monitoring system outage.

## Delivery milestones

The order below prioritizes a usable diagnostic workflow. Milestones represent acceptance criteria, not release dates.

| Phase | Deliverable | Exit check |
|---|---|---|
| 1 | Stabilize and consolidate the backend | Existing client contracts pass. A transient delivery outage cannot strand a new signup. A viewer cannot revoke an agent |
| 2 | Unified agent and host monitoring | Upgrade an enrolled host without losing credentials. Disable eBPF and confirm Docker and host data continue |
| 3 | Historical metrics | Inspect a known CPU spike after a restart. Offline intervals appear as missing data |
| 4 | Centralized container logs | Find a prior crash across container replacement. Verify redaction and organization isolation |
| 5 | Alerting and notifications | One simulated outage creates one grouped alert and one recovery notification |
| 6 | eBPF network preview | Compare observed connections with known traffic. Unsupported hosts retain basic monitoring |
| 7 | Dependency topology | Known peers appear in the selected window. Ambiguous destinations remain unresolved |
| 8 | APM and tracing | Follow a slow request across two instrumented services and a database span |
| 9 | Incident management | Reconstruct detection, acknowledgement, mitigation and resolution from the timeline |
| 10 | AI investigation | Replay a known incident and verify each cited observation. Require uncertainty when key data is missing |
| 11 | Kubernetes and multi-cloud | Track workload identity through a rollout and isolate accounts and namespaces |
| 12 | Controlled remediation | Demonstrate approval, dry run, execution, recovery verification and rollback in staging |
| 13 | Cost optimization | Reconcile a sample estimate against billing inputs and display assumptions |
| 14 | Enterprise operations | Verify SSO, access revocation, audit export and a backup restore drill |

**Release boundaries** — Phases 1–5 deliver the first operational MVP. Phases 6–7 deliver the network observability preview. Broader APM, AI and automation depend on trustworthy historical data.

### First engineering backlog

- [ ] Add a regression test where an expired verification event precedes a valid message.
- [ ] Simulate broker failure during registration and verify eventual delivery or safe resend.
- [ ] Test owner, admin, viewer and unrelated-organization requests against enrollment, revocation and SSE.
- [ ] Verify single-use enrollment under concurrent redemption and refresh-token replay rejection.
- [ ] Test omitted, empty, unchanged and stale inventories. Count resulting SSE notifications.
- [ ] Capture existing API contracts before moving packages or deleting dependencies.
- [ ] Run an upgrade rehearsal with a persisted Docker agent credential and a rollback.
- [ ] Measure baseline host overhead before adding eBPF or log collection.

### Local verification

From the repository root, run the following with the Go toolchain required by each module, access to dependencies and permission to open local test listeners.

```bash
set -e
for module in backend/services/*; do
  [ -f "$module/go.mod" ] || continue
  (cd "$module" && go test ./... && go vet ./...)
done
```

These checks cover existing packages only. A passing module with no test files provides compilation evidence only. Add disposable PostgreSQL, Kafka, email-provider and Docker fixtures for integration tests. Run eBPF compatibility tests separately on supported Linux hosts.

## Product references

Use these as comparison targets for design reviews. Evaluate them against the same incident scenario, installation effort, data ownership, host overhead and time to diagnosis.

| Area to study | Products |
|---|---|
| Infrastructure dashboards and application monitoring | [Datadog](https://www.datadoghq.com/), [New Relic](https://newrelic.com/), [Netdata](https://www.netdata.cloud/) |
| Telemetry exploration and open observability workflows | [Grafana](https://grafana.com/), [SigNoz](https://signoz.io/) |
| Kernel-level visibility and service discovery | [Coroot](https://coroot.com/), [Groundcover](https://www.groundcover.com/), [Pixie](https://px.dev/) |
| Incident investigation and response | [Resolve AI](https://resolve.ai/), [PagerDuty](https://www.pagerduty.com/) |

The proposed differentiator is a single host installation that connects Docker state, host metrics, logs and optional kernel evidence to an understandable incident timeline. Judge progress by whether an operator can explain a failure, verify the evidence and choose a safe next step.
