# NEXOPS technology and database decisions

**Scope** — A self-hosted observability platform for Linux and Docker, with a future eBPF collector. This guide selects tools for the [backend architecture](BACKEND_ARCHITECTURE.md) and [product roadmap](NEXOPS.md). It distinguishes dependencies already in the repository from proposed additions. It is a planning document, not an installation manifest.

## Contents

1. [What to run](#what-to-run)
2. [Current technology inventory](#current-technology-inventory)
3. [Application and API choices](#application-and-api-choices)
4. [Database selection](#database-selection)
5. [Data placement and retention](#data-placement-and-retention)
6. [Messaging and background work](#messaging-and-background-work)
7. [Observability pipeline](#observability-pipeline)
8. [Host agent and eBPF](#host-agent-and-ebpf)
9. [Dashboard and integrations](#dashboard-and-integrations)
10. [Deployment and operations](#deployment-and-operations)
11. [Cost and capacity](#cost-and-capacity)
12. [Adoption checklist](#adoption-checklist)

## What to run

**Start with PostgreSQL as the single operational database.** Keep the current Kafka path working until email delivery has migrated. Add one metrics store when the dashboard needs historical charts. Add a log store when centralized search ships. These decisions concern different product stages.

| Stage | What must run | What users can do | What can wait |
|---|---|---|---|
| Existing full workflow | Four Go services, PostgreSQL, Kafka, Docker host, configured email provider and dashboard | Register, verify an account, enroll a Docker host and inspect its latest inventory | An OTLP receiver is optional for inventory and necessary to receive exported metrics |
| Consolidated fleet baseline | Core, Agent on each host, PostgreSQL, dashboard assets and an email provider | Same fleet workflows with durable delivery jobs and local authorization checks | Valkey, Kubernetes, a separate event broker after verified cutover |
| Operational MVP | Baseline plus authenticated telemetry intake, one metrics store, one searchable log store and rule evaluation | Review resource history, investigate crashes and receive alerts | Distributed traces, profiling, AI, multi-region deployment |
| Network preview | MVP plus compatible Linux hosts and opt-in eBPF collection | Inspect observed connections, retransmissions and workload relationships | A graph database or separate network service |
| Advanced APM | Instrumented applications, trace ingestion and a trace backend | Follow slow requests through supported services | Dedicated AI infrastructure until investigation quality is measurable |

A deployment may reuse a customer's existing telemetry infrastructure. Count the receiver, databases and email provider in the operating budget even when the team maintains only two Go applications.

### Open-source alternatives and licensing

Prefer self-hostable components with permissive licenses where they meet the workload. The links below identify the upstream projects or editions. These are proposed choices. The current service manifests and configuration still describe the running integrations.

| Alternative considered | Preferred choice | Upstream license | Why and when |
|---|---|---|---|
| Redis | [Valkey](https://github.com/valkey-io/valkey) | BSD-3-Clause | Add for measured cache pressure or cross-replica notification demand |
| MongoDB | [PostgreSQL](https://www.postgresql.org/about/licence/) JSONB | PostgreSQL License | Store current inventory alongside ownership and liveness |
| Neo4j | PostgreSQL edge tables and recursive CTEs | PostgreSQL License | Explore dependency paths with bounded depth and cycle detection |
| TimescaleDB | [VictoriaMetrics Community](https://github.com/VictoriaMetrics/VictoriaMetrics) | Apache-2.0 | Pilot historical metrics without coupling telemetry writes to account transactions |
| Grafana Loki | [ClickHouse](https://github.com/ClickHouse/ClickHouse) | Apache-2.0 | Search structured logs and aggregate network observations |
| Grafana Tempo | [Jaeger](https://github.com/jaegertracing/jaeger) | Apache-2.0 | Inspect instrumented requests. Budget separately for compatible persistent trace storage |
| Grafana dashboards | [React](https://github.com/facebook/react) and [Apache ECharts](https://github.com/apache/echarts) | MIT and Apache-2.0 | Build customer dashboards inside the existing application. Core supplies queries and permissions |
| Resend hosted delivery | [Postal](https://github.com/postalserver/postal) | MIT | Add a self-hosted sender adapter for verification and welcome mail |
| Docker Desktop | [Docker Engine on Linux](https://docs.docker.com/engine/) | Apache-2.0 for the Moby engine | Run the daemon and Compose without a desktop application |
| GitHub-hosted CI | [Woodpecker CI](https://github.com/woodpecker-ci/woodpecker) | Apache-2.0 | Run builds and tests on team-operated runners |

Grafana OSS, Loki and Tempo are open source under [AGPLv3](https://grafana.com/licensing/). The choices above favor permissive licenses and fit the proposed workflows. Redis and TimescaleDB licensing varies by version or edition. Check the exact releases, images, bundled dependencies and notices before distribution. This table covers selected projects only. Self-hosting still requires compute, storage, maintenance and backups.

### How many databases to operate

1. **Fleet management** needs PostgreSQL. Use JSONB for snapshots and ordinary tables for relationships. The existing Kafka integration stays until delivery cutover.
2. **Historical monitoring** adds VictoriaMetrics Community. Begin the monitoring pilot with these two data stores.
3. **Centralized logs** add ClickHouse when searchable history ships. That makes three primary data stores for the proposed operational MVP.
4. **Optional capabilities** add Valkey only after measuring a need. pgvector extends PostgreSQL for future semantic search. Choose a supported persistent trace backend when adopting Jaeger.

These counts cover NEXOPS application data. Include the databases, queues and storage needed by self-hosted mail, CI and tracing in the infrastructure budget.

### Practical default for a new deployment after consolidation

| Responsibility | First choice | Decision status |
|---|---|---|
| Core and Agent | Go, Gin for HTTP, standard library for lifecycle and concurrency | Keep |
| Operational state | PostgreSQL with pgx and SQL migrations managed by Goose | Standardize during migration |
| Background work | Transactional PostgreSQL outbox and bounded Go workers | Build before removing Kafka |
| Container discovery | Moby client against Docker Engine | Keep |
| Metrics | OpenTelemetry Go SDK, OTLP/HTTP, authenticated intake and VictoriaMetrics | Keep SDK, evaluate proposed backend |
| Logs | Structured JSON, optional collection and ClickHouse | Pilot at the log-search milestone |
| Traces | OpenTelemetry instrumentation and Jaeger | Defer to APM |
| Web application | React, TypeScript, Vite, Tailwind CSS and React Router | Keep |
| Email | Postal for self-hosted delivery, console for isolated development | Implement and test a sender before retiring Resend |
| Charts | Apache ECharts | Start with metrics history |
| CI | Woodpecker CI | Adopt when runner maintenance has an owner |
| HTTPS ingress | Existing reverse proxy or Caddy | Configure for deployment and live streams |
| Local deployment | Docker Compose and persistent volumes | Extend existing per-service examples |
| Future kernel telemetry | Go userspace, cilium/ebpf, C programs and a separate build toolchain | Prototype on supported hosts |

## Current technology inventory

The repository manifests are the source for these versions. They describe declared dependencies, not a guarantee that every package is used in the active startup path. Frontend ranges are not exact installed versions.

| Source | Evidence | Decision consequence |
|---|---|---|
| [Identity go.mod](../backend/services/identity-organization-service/go.mod) | Go 1.26.3, Gin 1.12.0, validator v10, golang-jwt v5, x/crypto, pgx v5, sqlx, Goose and kafka-go | Retain identity behavior and test middleware before aligning Gin versions |
| [Email go.mod](../backend/services/email-service/go.mod) | Gin 1.13.0, Resend v2, kafka-go, pgx, sqlx and Goose | Share provider adapters with the future worker. Verify actual persistence before removing startup dependencies |
| [Manager go.mod](../backend/services/infrastructure-agent/go.mod) | Gin 1.13.0, pgx, Moby, Cobra and YAML | Trace CLI and Docker imports before trimming packages. The running manager and local collector have different responsibilities |
| [Docker agent go.mod](../backend/services/docker-agent/go.mod) | Moby client v0.6.4, OpenTelemetry v1.35.0 and OTLP metrics HTTP exporter | Preserve agent state, CPU metric names and export behavior during the rename |
| [Frontend manifest](../frontend/package.json) and [lockfile](../frontend/package-lock.json) | React 19, React Router 7, Tailwind 4, TypeScript 7, Vite 8 and Oxlint | Use the lockfile for reproducible builds. Keep API changes compatible with current clients |

Use the Go version declared by each module and a tested common version for CI. Resolve conflicting library versions in a separate change from moving business logic. Run the affected contract suites before adopting a common Gin version.

## Application and API choices

| Choice | NEXOPS use case and rationale | Advantages | Costs and limits |
|---|---|---|---|
| Go | Reuse the current codebase for the API, workers and host agent | One language across processes, lightweight concurrency and simple deployment artifacts | Goroutines and channels still need bounds, shutdown and race tests |
| Gin | Existing identity and agent HTTP routes | Reuses routing, request binding and middleware | Framework types can couple business code to HTTP. Convert inputs to application types in handlers |
| Standard library context, HTTP and slog | Timeouts, cancellation, structured diagnostics and provider clients | Fewer dependencies and common conventions | The team must consistently propagate deadlines and redact fields |
| REST and JSON | User actions, agent enrollment, heartbeat and inventory | Easy to inspect and preserve during rolling upgrades | Large snapshots are expensive. Bound bodies, paginate lists and suppress duplicate reports |
| SSE | Notify the dashboard that a fleet revision changed | Simple server-to-browser updates with ordinary HTTP | Persistent connections and missed updates require reconnect and snapshot recovery |
| OTLP over HTTP | Batch CPU observations from the existing exporter | Reuses the current SDK and keeps telemetry distinct from the management API | Requires compatible intake, authentication, tenant attribution and storage |
| OpenAPI, proposed | Document payloads and test old clients against Core | Makes breaking wire changes visible | Specifications drift unless CI compares schemas and fixtures |

Keep direct Go interfaces between Core modules. Evaluate gRPC for a future independently deployed ingestion service if profiling demonstrates a transport bottleneck or existing consumers require it. WebSockets become useful for genuinely bidirectional sessions. Neither is a prerequisite for refreshing inventory.

### Identity and authorization

| Component | Why use it | Tradeoff and required behavior |
|---|---|---|
| Existing bcrypt password hashes | Preserve current accounts during consolidation | Verification consumes CPU. Limit concurrent attempts and benchmark the cost on deployment hardware |
| Existing JWT access tokens | Maintain browser and API compatibility | Claims can outlive membership changes. Validate issuer, expiry and token purpose, then check current grants for sensitive actions |
| PostgreSQL refresh sessions | Persist rotation and revocation decisions across restarts | Requires a database transaction. Test simultaneous refresh and replay |
| Organization roles and permissions | Separate fleet viewing, enrollment, revocation and sensitive log access | Additional checks and administration. Test every endpoint and stream with foreign-organization fixtures |
| Distinct agent credentials | Authenticate host writes independently of user sessions | Lost local state needs a controlled reenrollment flow. Reject writes after revocation |

The manager currently resolves organization membership. Action-specific RBAC is a planned addition. Keep the authorization decision in the application layer so a future CLI and the web handlers enforce the same policy.

## Database selection

### PostgreSQL as the system of record

Choose PostgreSQL for users, memberships, permissions, agent credentials, latest inventory, delivery jobs, alert definitions and audit records. These workflows need uniqueness, relationships and atomic updates. The repository already contains SQL migrations and transaction-aware repositories.

**Example — two installers redeem the same token.** A conditional update consumes an unexpired, unused token and returns the organization. The same transaction inserts the agent. Only one request should commit. See the current [enrollment repository](../backend/services/infrastructure-agent/internal/infrastructure/postgres/agent_repository.go).

**Example — account creation while email is down.** Write the account, verification record and protected delivery job together. The user can retry verification even if the provider is unavailable. Sending happens after commit.

**Main downside.** High-frequency raw metrics and logs compete with transactional queries for disk, memory and connections. Keep the latest operational state here. Route historical signals to storage designed for their query and retention patterns.

### Go database access

| Technology | Decision | Benefits | Costs |
|---|---|---|---|
| pgx v5 | Standardize on this PostgreSQL driver | Already used in the repository. Supports explicit PostgreSQL operations | PostgreSQL-specific behavior limits portability |
| database/sql with pgx stdlib | Default for shared Core connection pools during migration | Fits the current manager and existing SQL-oriented repositories | Some native driver features require extra plumbing |
| sqlx | Preserve existing mapped queries where useful | Reduces repetitive row scanning | Mixing access styles adds friction. Avoid creating a second pool for the same workload |
| Goose | Converge on ordered SQL migrations | Reviewable schema changes and a clear deployment history | Existing services have different migration histories. Reconcile applied versions before combining |
| sqlc | Optional for a stable, query-heavy module | Generated types can catch mismatched query results earlier | Additional generation step and more generated code. Pilot before broad adoption |
| General-purpose ORM | Defer | Can speed up repetitive CRUD | Adds another data access model alongside explicit locking, conditional updates and JSONB queries |

Use one connection pool per workload that actually needs isolation. Set a database-wide connection budget across replicas, workers and migrations. Keep provider calls outside transactions. Size pools against measured query time and database capacity.

### Which database fits which signal?

| Candidate | Best fit in NEXOPS | Advantages | Disadvantages and decision |
|---|---|---|---|
| PostgreSQL | Accounts, grants, inventory, jobs and incidents | Transactions, relational constraints, JSONB and existing code | Large mutable snapshots amplify writes. Keep as the required operational database |
| VictoriaMetrics | Host and container history queried by time and labels | Dedicated metrics workload and a straightforward single-node pilot | Separate service, query compatibility and backup work. Preferred first metrics pilot |
| Existing Prometheus deployment | Customers already operating a compatible metrics stack | Reuse dashboards, queries and operational experience | Confirm ingestion mode, retention and tenant controls. Reuse instead of installing a duplicate store |
| TimescaleDB | Small deployments prioritizing SQL analytics with time buckets | Familiar SQL and relational joins | Extension lifecycle and potential contention with operational data. Evaluate as an alternative metrics backend |
| ClickHouse | Structured container logs, high-volume filters and aggregations | Column-oriented analytics over selected fields and time windows | Requires ingestion batching, partition design and disk management. Pilot when centralized logs ship |
| Loki | Teams mostly filtering logs by workload labels and time | Suits an existing Grafana-based workflow | Broad text searches and label choices need realistic benchmarks. Alternative to ClickHouse |
| Jaeger | Distributed request traces and trace-ID lookup | Trace collection and exploration with a compatible storage backend | Requires application instrumentation, sampling and storage planning. Defer to APM |
| Valkey | Shared short-lived cache or cross-replica notifications | Fast coordination for ephemeral data | Invalidation, memory costs and another recovery path. Add only for a measured use case |
| MongoDB | Flexible standalone document collections | Convenient whole-document reads | Current snapshots already fit JSONB. A second document store would add synchronization work |
| Neo4j | Frequent, deep graph traversals across large dependency maps | Explicit graph relationships and traversal queries | Keep time-windowed edges in SQL until graph queries become a demonstrated bottleneck |
| pgvector | Semantic retrieval of approved incident summaries | Reuse PostgreSQL and tenant filters | Requires embedding evaluation, reindexing and careful access controls. Defer until ordinary search proves insufficient |

These are alternatives and phase-specific choices. Avoid deploying multiple metrics engines or multiple log engines for the same workload. Use representative ingestion and query tests before committing to a backend.

## Data placement and retention

| Record | Primary store | Main access path | Lifecycle |
|---|---|---|---|
| Users and sessions | PostgreSQL | Normalized login identifier, token digest | Revoke sessions and remove expired tokens under policy |
| Organization grants | PostgreSQL | Organization ID, user ID and action | Preserve changes in a protected audit trail |
| Enrollment and credentials | PostgreSQL | Digest lookup and expiry | Consume enrollment once. Keep revocation history |
| Latest inventory | PostgreSQL JSONB | Organization, agent and revision | Replace on a newer complete scan. Preserve the previous snapshot on a failed scan |
| Email jobs | PostgreSQL | Eligible status, next attempt and job ID | Expire sensitive payloads. Retain only required delivery metadata |
| Metrics | Selected time-series backend | Tenant, workload, metric and time window | Retain recent raw samples and longer aggregates if justified |
| Logs | Selected log backend | Tenant, workload, timestamp and structured fields | Redact before export. Enforce byte budgets and deletion policies |
| Traces | Trace backend | Tenant, trace ID, service and time window | Budget sampling and prioritize useful failure examples |
| Network dependencies | PostgreSQL aggregated edges initially | Tenant, source, destination, window and evidence type | Expire old edges and display last observation |
| Incidents and audit records | PostgreSQL | Tenant, actor, affected resource and event time | Keep verified findings separate from raw telemetry retention |

### Proposed pilot retention

Start a disposable benchmark with **14 days of raw metrics, 7 days of logs and 3 days of sampled traces**. These are sizing inputs, not production commitments. A team investigating monthly regressions may need longer aggregates. A customer handling sensitive logs may require much shorter windows. Set audit, backup and deletion requirements independently before production.

**Snapshot rule.** An omitted inventory means there was no scan. An empty list means a successful scan found zero containers. Never discard the last valid state when Docker is temporarily unreachable. Keep liveness and snapshot timestamps separate.

**Index rule.** Reuse the existing organization and creation-time index where appropriate. Add a stable ID tie-breaker for cursor pagination when needed. Use real query plans before adding JSONB indexes. Normalize per-container rows when fleet-wide searches become the dominant access pattern.

## Messaging and background work

The current identity service publishes email events through Kafka. The [registration code](../backend/services/identity-organization-service/internal/application/identity/auth.go) can return success after a failed publish. The [consumer](../backend/services/email-service/internal/transport/messaging/kafka/consumer.go) can retry an expired message indefinitely. Fix these behaviors even if the deployment keeps Kafka.

| Mechanism | Appropriate use | Advantages | Failure mode or cost |
|---|---|---|---|
| Direct Go call | Check membership before revocation | Simple error propagation | Caller waits for completion. Keep network I/O out of critical transactions |
| Go channel | Coalesce local dashboard updates or batch in-process observations | Cheap and easy to cancel | Lost on restart and local to one process. Bound capacity |
| PostgreSQL outbox | Verification, welcome email and incident notifications | Commits intent with business state | Requires leases, retry policy, cleanup and idempotency |
| PostgreSQL LISTEN/NOTIFY | Cross-instance inventory invalidation at modest volume | Reuses PostgreSQL | Disconnected listeners miss events. Always reload the current snapshot |
| Valkey Pub/Sub | High fan-out live notifications where Valkey is already operated | Decouples subscribers from API instances | No durable replay for disconnected subscribers. Keep a resync path |
| Kafka with kafka-go | Several consumers independently replaying an event history | Independent consumer progress and partitioned processing | Broker operation, lag monitoring, schema evolution and duplicate handling |

### Delivery workflow after consolidation

1. In a single transaction, save the account, token digest and an expiring job. Protect the material needed to build the verification URL. The digest alone cannot reconstruct it.
2. Claim a bounded batch of due jobs under short database leases. Commit the claim before calling the provider.
3. Submit with a stable delivery ID. Use provider deduplication when available. Mark provider acceptance separately from delivery to the inbox.
4. Retry timeouts and transient failures with bounded backoff and jitter. Quarantine malformed jobs and terminate expired verifications.
5. Reclaim abandoned leases. Test the case where the provider accepted the message but the worker crashed before recording success.

**Kafka removal gate.** Inventory all topics and consumers, migrate new writes, drain old events and reconcile by delivery ID. Verify repeat signup, resend and provider outage recovery. Stop the old writer before activating an alternative writer for the same job. Keep a rollback window before removing brokers or code.

## Observability pipeline

```mermaid
flowchart TD
    A[Docker and host collectors] --> B[Agent normalization and bounded queues]
    E[Optional eBPF observations] --> B
    B -->|HTTPS heartbeat and inventory| C[Core]
    C --> P[(PostgreSQL)]
    B -->|Authenticated OTLP batches| G[Telemetry intake]
    I[Instrumented applications] --> G
    G --> M[(Metrics backend)]
    G --> L[(Log backend)]
    G --> T[(Trace backend)]
    UI[React dashboard] --> Q[Core query and permission checks]
    Q --> P
    Q --> M
    Q --> L
    Q --> T
```

This is the eventual signal flow. The [current exporter](../backend/services/docker-agent/internal/telemetry/container_metrics.go) covers container CPU metrics over OTLP/HTTP. The diagram includes future sources and destinations. Each store needs a compatible receiver or exporter and a tested tenant mapping.

| Tool or component | Responsibility | Why use it | Cost and acceptance check |
|---|---|---|---|
| OpenTelemetry Go SDK | Create measurements and export batches | Preserves current metrics work and allows backend changes | Instrument units, labels and resource identity consistently. Check one known CPU workload end to end |
| OpenTelemetry Collector, optional | Receive, filter, batch and route signals | Centralizes exporter configuration and lets teams reuse existing tools | Extra process, memory and queue tuning. Test saturation, dropped data and restart recovery |
| Authenticated intake | Bind every upload to a registered agent or workload | Protects tenant boundaries at the first shared component | Must validate credentials, strip conflicting tenant fields and enforce quotas |
| Core query adapters | Translate dashboard queries into storage-specific requests | Central permission decisions and bounded queries | Backend-specific semantics remain. Test empty data, partial failure and timeout separately |
| Grafana, optional | Internal engineering dashboards and storage troubleshooting | Useful for comparing raw data with NEXOPS charts | Another UI and access model. Customer-facing dashboards remain in NEXOPS |
| Core rule evaluator | Evaluate windows and deduplicate alerts | Keeps organization policy, alert state and notification routing together | Must handle missing data, restarts and duplicate evaluations. Reuse existing alert infrastructure when available |

### What to collect first

- **Host health** — CPU utilization, memory pressure, filesystem capacity, disk I/O and network bytes.
- **Containers** — State, restart count, CPU usage, throttling, memory use and limits. Keep the runtime ID separate from the logical workload name.
- **NEXOPS health** — Heartbeat age, inventory age, accepted and dropped batches, oldest pending email, active SSE sessions, query duration and worker failures.
- **Application performance later** — Request volume, error ratio, normalized route latency histograms and dependency spans. Compute percentiles from compatible distributions. Averaging host p95 values does not give a fleet p95.

Avoid raw URLs, email addresses, request IDs and arbitrary container labels as metric dimensions. Keep high-cardinality identifiers in bounded logs or trace fields where needed. Apply redaction before writing local buffers.

### Example investigation

An operator sees a checkout latency alert. PostgreSQL identifies the affected organization and deployed workload. The metrics store confirms the time window and CPU pressure. Logs show repeated connection timeouts. A sampled trace, if available, locates the slow dependency. Kernel observations can support a network hypothesis. Show the evidence and its timestamp for each source. A missing trace should appear as missing evidence.

## Host agent and eBPF

| Technology | Where needed | Purpose and advantage | Cost or limitation |
|---|---|---|---|
| Linux host and Docker Engine | Current Docker monitoring | Runtime inventory, lifecycle events and resource observations | Requires host integration and reliable handling of daemon restarts |
| Moby Go client | Existing Agent runtime | Typed Docker API operations and reuse of current discovery code | Test against supported daemon versions. Review socket access separately from container filesystem permissions |
| Linux procfs, sysfs and cgroups | Proposed host collector | Obtain host and workload counters with a small runtime footprint | Container namespaces can expose the wrong view. Compare against known host measurements |
| Go supervisor and bounded queues | Agent runtime | Isolate collector failures and keep heartbeats moving during export outages | Define per-source backpressure and report discarded samples |
| cilium/ebpf | Proposed Go userspace component | Load and manage kernel programs and maps from the current Go agent | Kernel permissions and feature availability differ across hosts |
| C, Clang/LLVM and bpf2go | Proposed build environment | Compile kernel programs and generate Go bindings during CI | Adds a separate build path and architecture-specific artifact testing |
| BTF and CO-RE | Proposed portability strategy | Use target kernel type metadata to reduce dependence on per-host builds | Kernel metadata and features vary. Detect support per collector |
| Restricted local helper, optional | Deployments requiring privilege separation | Isolate kernel collection from the exporter and API client | Additional lifecycle, packaging and local communication boundary |

**Build versus runtime.** For a precompiled distribution, keep compilers and binding generation in CI. Customer hosts need a compatible artifact, the runtime permissions for selected features and any required kernel metadata. A customer using only Docker inventory should not need an eBPF toolchain.

### Rollout order

1. Establish host CPU, memory and bandwidth overhead with Docker collection alone.
2. Enable opt-in TCP connection counts on controlled Linux hosts. Confirm attribution across container replacement.
3. Compare latency and retransmission estimates against a known workload. Display observation gaps and sampling losses.
4. Add DNS, process lifecycle, disk latency or profiling only when a specific investigation benefits.
5. Validate unsupported hosts, cancellation, upgrade rollback and resource cleanup. Keep basic heartbeats and inventory available.

Do not assume encrypted traffic reveals application payloads. Use application instrumentation for request context. Keep the initial network collector metadata-only and limit collection to approved workloads.

## Dashboard and integrations

| Technology | Why keep or add it | Advantages | Cost or trigger |
|---|---|---|---|
| React and TypeScript | Existing fleet views and typed API models | Reuses UI code and helps evolve contracts | Static types do not validate runtime responses. Test missing and legacy fields |
| Vite and npm | Existing development and production builds | Fast local workflow and lockfile-based installation | Node and npm are build dependencies. Serve built assets statically where practical |
| Tailwind CSS and React Router | Styling and organization-scoped navigation | Existing patterns and shareable views | UI route visibility cannot replace server authorization |
| Native fetch and streaming SSE | Initial list and live invalidation | Preserves bearer-header requests and requires little client infrastructure | Handle reconnect, expired sessions, cancellation and coalescing |
| Apache ECharts, preferred | Time-series charts and linked zoom across signals | Supports a richer chart pilot without a separate dashboard product | Benchmark bundle size, accessibility and rendering on long ranges before adoption |
| Postal adapter, proposed | Verification and welcome emails | Self-hosted delivery through the existing sender interface | Operate mail infrastructure, handle bounces and monitor deliverability. Keep console output restricted to isolated test data |
| Webhooks and Slack, later | Route incidents to team workflows | Operators receive actionable links in existing tools | Requires retry limits, delivery history, secret management and deduplication |

**Postal cutover.** Keep the existing Resend configuration until the new adapter passes staging tests. Verify domain authentication, outbound connectivity, bounce processing, delivery retries and verification-link expiry with a test inbox. Route each job to one sender and reconcile pending jobs before switching back. Postal is a separate mail system with its own dependencies. Changing EMAIL_PROVIDER alone cannot enable it today.

**AI features can wait.** First provide a reliable incident timeline and scoped evidence queries. Then evaluate one model behind a provider interface on replayed incidents. Compare evidence accuracy, latency, cost and data exposure. Add embeddings only if keyword and structured queries miss relevant prior incidents. Keep execution permissions separate from suggestions.

## Deployment and operations

### Required infrastructure by location

| Location | Required components | Optional additions |
|---|---|---|
| Developer workstation | Go matching the modules, Git, Docker and Compose for dependencies, Node and npm for frontend development | Local telemetry receiver and synthetic workloads |
| Current end-to-end development | PostgreSQL, Kafka, identity, email, manager, an enrolled Docker agent and a test inbox or console provider | OTLP endpoint for CPU metric verification |
| Proposed central server | Core binary or image, persistent PostgreSQL, dashboard assets, HTTPS termination, outbound email access, backups and monitoring | Existing reverse proxy, managed database or dedicated telemetry collector |
| Monitored host | Agent binary or image, persistent credential state, approved Docker access and outbound connectivity | Host mounts for selected counters, eBPF capability support and local buffering |
| CI runner | Go toolchain, npm lockfile install, tests and image build tooling | Disposable integration dependencies and isolated Linux hosts for eBPF tests |

### Deployment technology tradeoffs

| Choice | Recommended use | Advantage | Cost |
|---|---|---|---|
| Docker Compose | Development and initial single-server deployment | Explicit dependencies and reproducible local topology | Single-host failure domain. Backups and recovery remain operator responsibilities |
| Existing ingress or Caddy | Route dashboard, API and streams over HTTPS | Central TLS configuration and one public entry point | Verify SSE buffering, idle timeouts, upload size and forwarding rules |
| Managed PostgreSQL | Teams preferring outsourced maintenance | Reduces day-to-day database administration | Ongoing cost, provider constraints and private-network setup |
| Self-hosted PostgreSQL | Private installations with an operations owner | Data location and configuration control | Team owns patching, backups, restore testing and failover |
| Kubernetes and Helm | Later, for teams already running clusters or requiring fleet rollout control | Scheduling, rollout management and workload identity integration | Cluster operations and privileges add complexity. No requirement for the first Docker release |
| Self-hosted Woodpecker CI | Validate pull requests and publish versioned artifacts | Repeatable tests and upgrade checks | Runner permissions, dependency caches and protected release credentials need maintenance |

### Configuration map

The current services use different configuration conventions. Keep compatibility aliases through the consolidation window. These names are examples from the repository and are not a complete environment file.

| Concern | Current inputs or source | Operational rule |
|---|---|---|
| Identity PostgreSQL | [Identity example](../backend/services/identity-organization-service/.env.example) with DB_HOST, DB_PORT, DB_NAME and related values | Validate settings at startup. Keep real credentials outside version control |
| Manager PostgreSQL | DATABASE_URL in [manager config](../backend/services/infrastructure-agent/internal/config/manager.go) | Reconcile database ownership and migration history before sharing a pool |
| Email | [Email example](../backend/services/email-service/.env.example) with EMAIL_PROVIDER, RESEND_API_KEY and EMAIL_VERIFICATION_URL | Verify the public verification link points to the intended deployment |
| Kafka | KAFKA_BROKERS and KAFKA_CONSUMER_GROUP | Keep stable consumer identity during migration and monitor lag |
| Agent enrollment | AGENT_MANAGER_URL, AGENT_ENROLLMENT_TOKEN_FILE and AGENT_HEARTBEAT_INTERVAL in [agent config](../backend/services/docker-agent/internal/config/config.go) | Persist enrolled state separately from the temporary token |
| OTLP export | OTEL_EXPORTER_OTLP_ENDPOINT or OTEL_EXPORTER_OTLP_METRICS_ENDPOINT in [Compose](../backend/services/docker-agent/compose.yaml) | Test endpoint compatibility and attribution before enabling fleet-wide export |

### Verification and recovery

- Run Go tests and vet separately in each module. Add race checks to collector and stream tests. Use a disposable database for transaction and migration tests.
- Run npm ci, npm run lint and npm run build from the frontend directory. Exercise expired sessions and SSE reconnect with the built application.
- Restore PostgreSQL into a disposable environment and verify organization ownership, enrollment, token rotation and audit continuity. Test recovery of each telemetry store separately.
- Pause the exporter and email provider during a load test. Verify bounded agent memory, ongoing heartbeats, visible backlog and eventual recovery.
- Keep logs free of credentials, verification links and unredacted sensitive content. Protect backups and verify tenant separation across search, exports and dashboards.

## Cost and capacity

**Illustrative pilot** — 100 hosts, 200 active time series per host, one sample every 15 seconds and 2 KiB of log input per host per second. These are assumptions for planning, not measured NEXOPS performance.

| Quantity | Calculation | Result |
|---|---|---|
| Active metric series | 100 × 200 | 20,000 |
| Metric samples per second | 20,000 ÷ 15 | About 1,333 |
| Metric samples per day | 20,000 × 5,760 | 115.2 million |
| Fourteen days of metrics | 115.2 million × 14 | 1.6128 billion samples |
| Raw daily logs | 100 × 2 KiB × 86,400 | About 16.48 GiB |
| Seven days of raw logs | Daily raw volume × 7 | About 115.36 GiB |
| Heartbeats at 15-second intervals | 100 ÷ 15 | About 6.7 requests/s before inventory and retries |

Estimate metrics disk use from measured bytes per sample, then include index, compaction, replication and backup overhead. For logs, measure the compressed size and index overhead using representative records. The raw volume above is not a disk reservation. Test burst traffic and host restarts in addition to steady state.

**Benchmark before buying infrastructure.** Measure ingestion delay, query p95, dashboard refresh time, CPU and RAM per host, time to drain a backlog, storage growth and recovery time. Compare alternatives on the same dataset, query mix and retention window. Record the smallest configuration that meets agreed targets and leaves recovery headroom.

## Adoption checklist

### Keep and stabilize now

- [ ] Preserve Go, Gin, PostgreSQL, Docker discovery, JWT sessions, the React dashboard and existing agent credentials.
- [ ] Fix permanently failing email messages and add delivery regression tests.
- [ ] Capture current API contracts and database migration histories.
- [ ] Establish action-specific permissions and test organization isolation.

### Add for the operational MVP

- [ ] Introduce a transactional outbox and verify delivery recovery before Kafka retirement.
- [ ] Test Postal with a controlled domain and verify provider failover without duplicate emails.
- [ ] Pilot one authenticated OTLP path and one metrics backend. Confirm historical charts after a host restart.
- [ ] Pilot one log backend against realistic data. Verify search, redaction, retention and deletion.
- [ ] Add alert rules, recovery notifications, backups and restore drills.

### Add only when justified

- [ ] Introduce shared fan-out when multiple Core instances need live updates.
- [ ] Enable eBPF when compatibility, privacy and resource budgets pass the host test matrix.
- [ ] Add traces when application teams can provide request context and validate cross-service timing.
- [ ] Extract ingestion or delivery when resource isolation inside Core no longer meets measured targets.
- [ ] Reintroduce or retain Kafka where independent replay is required. Evaluate Valkey, graph storage or vector retrieval against concrete bottlenecks.

For each new dependency, record the use case, responsible operator, failure behavior, data retention, measured benefit and rollback procedure. If the team cannot name a workflow that improves, defer the dependency.
