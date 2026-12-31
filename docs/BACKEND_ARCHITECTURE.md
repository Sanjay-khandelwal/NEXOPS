# NEXOPS backend architecture

**Decision proposal · Go backend · Linux and Docker first**

Build **one central Go application and one host agent**. Keep identity, organization policy, agent management and delivery workers in the central process. Run collection beside the workloads it observes. Give telemetry its own resource limits and storage path from the beginning.

This document explains how to implement that design incrementally. [NEXOPS.md](NEXOPS.md) covers product scope and the wider roadmap. The repository still contains four services. Proposed paths, contracts and diagrams below describe a migration target unless labeled current.

See [Technology decisions](TECH_STACK.md#open-source-alternatives-and-licensing) for the preferred self-hosted components and adoption criteria.

## Contents

1. [Decision and constraints](#decision-and-constraints)
2. [Current implementation](#current-implementation)
3. [Deployment and communication](#deployment-and-communication)
4. [Module ownership](#module-ownership)
5. [Folder structure](#folder-structure)
6. [Design patterns in Go](#design-patterns-in-go)
7. [Use cases and failure paths](#use-cases-and-failure-paths)
8. [API contracts](#api-contracts)
9. [Persistence and consistency](#persistence-and-consistency)
10. [Agent and eBPF architecture](#agent-and-ebpf-architecture)
11. [Capacity and scaling](#capacity-and-scaling)
12. [Operations and testing](#operations-and-testing)
13. [Migration and rollback](#migration-and-rollback)

## Decision and constraints

A user should be able to enroll a host, close the dashboard, return later and establish what happened during a failure. Three constraints shape the design.

- **Location matters.** Docker and kernel observations require local access. The central API should continue to work even if an individual host is offline.
- **Data has different lifetimes.** A revoked credential must take effect when its transaction commits. A chart can tolerate ingestion delay if the UI shows how fresh its data is.
- **Traffic has different failure modes.** A burst of telemetry should never consume every connection needed for login or revocation. Email provider outages should leave recoverable work.

### Alternatives

| Architecture | Best use case | Advantages | Costs and decision |
|---|---|---|---|
| One application installed on each host | A local-only Docker inspector | Minimal initial setup and direct runtime access | Central identity, historical dashboards and fleet ownership become difficult. Unsuitable for the shared dashboard |
| Current four Go services | Teams that deploy identity, delivery and management independently | Separate processes, dependency sets and release schedules | Network calls on authenticated requests, more configuration and a database-to-Kafka consistency gap. Keep working contracts while migrating |
| **Modular Core plus host Agent** | A small team operating a central dashboard and many customer hosts | Local policy checks, simpler transactions, one central release and independent agent upgrades | A Core crash affects multiple functions. Requires strict package ownership and worker resource limits. Recommended starting point |
| Independent ingestion, alerting, identity and delivery services | Large or independently operated workloads | Independent capacity, isolation and scaling | Additional network contracts, replay semantics, deployment coordination and observability. Extract selectively using measured constraints |

**What two applications means.** One Core binary can have several replicas. Each monitored host runs an Agent instance. PostgreSQL, a metrics backend, an email provider and an optional OpenTelemetry Collector are infrastructure dependencies. This design does not promise a two-container installation.

## Current implementation

| Existing code | Behavior worth preserving | Change to make |
|---|---|---|
| [Identity application](../backend/services/identity-organization-service/internal/application/identity/) | Registration, email verification, login, token rotation and organization lookup | Atomically record verification work and add explicit permissions |
| [Token repository](../backend/services/identity-organization-service/internal/infrastructure/postgres/refresh_token_repository.go) | Refresh rotation uses a transaction and row lock | Keep concurrent replay tests through migration |
| [Email consumer](../backend/services/email-service/internal/transport/messaging/kafka/consumer.go) | Fetch, process and commit after successful handling | The outer retry loop can repeat permanently. Quarantine expired or malformed events |
| [Manager API](../backend/services/infrastructure-agent/internal/transport/http/manager.go) | Membership checks, enrollment, heartbeat, listing, revocation and SSE | Separate viewing from administration and recheck stream authorization |
| [Agent repository](../backend/services/infrastructure-agent/internal/infrastructure/postgres/agent_repository.go) | Enrollment consumes a token and inserts the agent in one transaction | Retain single-use semantics and introduce ordered inventory updates |
| [Docker bootstrap](../backend/services/docker-agent/internal/bootstrap/bootstrap.go) | Local health, runtime checks, periodic discovery, Docker events and optional metrics export | Supervise collectors independently and isolate slow exports |

One small but important cleanup belongs in the first change. The [AgentRepository interface](../backend/services/infrastructure-agent/internal/application/agent_service.go) calls the scope argument of ListAgents and RevokeAgent `ownerUserID`. The PostgreSQL implementation uses `organizationID`. Go accepts both because the types are strings. Align the names and introduce distinct ID types so a future refactor cannot silently swap scopes.

## Deployment and communication

```mermaid
flowchart TD
    UI[Browser dashboard] -->|HTTPS and SSE| API
    subgraph Core[Central application]
        API[HTTP API] --> Policy[Identity and permissions]
        API --> Fleet[Agent registry and inventory]
        API --> Query[Telemetry queries]
        Worker[Delivery worker] --> Delivery[Email adapter]
        Policy --> DB[(PostgreSQL)]
        Fleet --> DB
        Worker --> DB
    end
    Delivery --> Provider[Email provider]
    Query --> Store[(Historical telemetry)]
    subgraph Host[Monitored Linux host]
        Runtime[Docker and host collectors] --> Queue[Bounded export queue]
        Kernel[Optional eBPF collector] --> Queue
        Control[Agent registration and heartbeat]
    end
    Control -->|Outbound HTTPS| API
    Queue -->|Authenticated OTLP| Receiver[Telemetry receiver]
    Receiver --> Store
```

The receiver can be a bounded Core adapter during the first release or a separately operated collector behind an authenticated gateway. Every telemetry write must be associated with the enrolled agent before reaching shared storage. The browser queries Core so it never needs credentials for the underlying stores.

| Boundary | Choice and use case | Benefit | Cost and mitigation |
|---|---|---|---|
| Browser to Core | REST/JSON for commands and queries | Straightforward inspection, versioning and pagination | Large responses are expensive. Limit ranges and page results |
| Core to browser | Server-sent events (SSE) for invalidation | Fits one-way inventory changes over HTTP | Connections consume resources and can miss events. Coalesce signals and refresh on reconnect |
| Agent to Core | Outbound HTTPS for enrollment, heartbeat and inventory | Works behind typical customer NAT without inbound control ports | Retries can replay writes. Define idempotency and ordering rules |
| Agent to receiver | OTLP over HTTP or gRPC for batches | Reuses telemetry tooling and supports batching | Receiver outages create backpressure. Bound queues and expose drops |
| Core modules | Direct Go interfaces for policy and commands | Low overhead and local error handling | Tight coupling if packages share internals. Keep explicit contracts |
| Core to provider | Durable PostgreSQL jobs and background delivery | Provider outages do not hold user requests open | Polling and retries add operational work. Track queue age and terminal failures |

**SSE client detail.** The current manager reads a bearer token from the Authorization header. Preserve a streaming fetch client that can send this header, or deliberately design cookie-based session handling. Do not put access tokens in the stream URL. Disconnect expired sessions and let the client refresh and reconnect.

## Module ownership

A module owns its writes, invariants and migrations. The owning module exposes commands and narrow reads. A shared database does not grant every module permission to update every table.

| Module | Owns | Example invariant | Collaborators |
|---|---|---|---|
| Identity | Accounts, password verification, verification tokens and sessions | A consumed refresh token cannot issue a second valid rotation | Organization provisioning, outbox |
| Organization | Memberships, roles, grants and invitations | A user can manage agents only in organizations granting that action | Identity supplies the authenticated user |
| Fleet | Enrollment tokens, credentials, agent liveness and current inventory | A revoked credential cannot update inventory | Organization policy, change notifier |
| Telemetry | Ingestion limits, signal normalization and scoped query interfaces | Tenant identity comes from verified credentials | Fleet lookup, signal storage adapters |
| Delivery | Email templates, job claims, provider outcomes and retries | A terminal error cannot hold up later jobs | Durable outbox, provider adapter |
| Audit | Actor, scope, action, target, outcome and request ID | Sensitive credentials never enter audit records | Transactional append interface |
| Alerting, later | Rules, evaluation windows, alert state and grouping | One active alert per rule, organization and affected resource | Telemetry queries, delivery |
| Investigation, later | Incident timeline, evidence pointers and findings | Every finding identifies its evidence and uncertainty | Read-only scoped queries |

Keep inventory in Fleet while a heartbeat and its snapshot share a single write. Split inventory when its history, lifecycle or query workload requires independent ownership. Avoid creating separate packages for each table.

## Folder structure

The following is a proposed repository layout. Each indented path belongs under its parent. Create packages only as their first workflow lands. Preserve existing service paths until compatibility tests pass.

```text
backend/
  go.work                         Local development across the two Go modules
  core/
    go.mod
    go.sum
    Dockerfile
    cmd/
      server/main.go              Parse settings, call bootstrap, return exit code
    internal/
      bootstrap/
        app.go                    Construct adapters, modules and workers
        routes.go                 Compose versioned routes and middleware
        shutdown.go               Stop new work, drain active work, close stores
      modules/
        identity/                 Accounts, sessions, verification
        organization/             Membership, roles and permission decisions
        fleet/
          domain/
            agent.go              Agent identity and lifecycle rules
            inventory.go          Snapshot validation and ordering
            errors.go             Stable domain errors
          application/
            enroll.go             Redeem an enrollment token
            heartbeat.go          Apply liveness and optional inventory
            revoke.go             Authorize, revoke and audit
            queries.go            List and inspect agents
            ports.go              Interfaces used by these operations
            revoke_test.go        Permission and error cases
          adapters/
            http/
              handlers.go         Bind input and map results to HTTP
              routes.go           Register fleet endpoints
              stream.go           SSE subscriptions and cleanup
            postgres/
              agents.go           Scoped queries and transactions
              agents_test.go      Real database integration cases
        delivery/
          worker.go               Claim jobs and apply retry policy
          provider.go             Email sender interface
          templates/              Verification and welcome templates
          adapters/               Postal, transitional Resend and local sender
        telemetry/
          ingest/                 Batch validation and tenant attribution
          query/                  Time ranges, limits and aggregation
          adapters/               OTLP receiver and metrics store
        audit/                    Append and read protected action history
      platform/
        config/                   Typed settings and validation
        database/                 Connection pools and transaction helpers
        outbox/                   Durable job envelope and lease primitives
        httpx/                    Shared request IDs, error mapping and limits
        observability/            Logging, metrics and tracing setup
    migrations/                   One ordered migration history after cutover
    tests/
      contracts/                  Existing frontend and agent compatibility
      integration/                PostgreSQL and provider failure cases
  nexops-agent/
    go.mod
    go.sum
    Dockerfile
    cmd/agent/main.go             Host process entry point
    internal/
      bootstrap/                  Configure local components and lifecycle
      registration/               Enrollment, credential storage and rotation
      supervisor/                 Start, stop and isolate collectors
      collectors/
        docker/                   Runtime events and reconciliation
        host/                     Host CPU, memory, disk and network
        logs/                     Optional redacted logs and cursor tracking
        ebpf/                     Capability checks, bindings and attribution
      pipeline/                   Normalize, filter and batch observations
      buffer/                     Bounded queues and overflow policy
      exporters/                  Control API and OTLP clients
      health/                     Local readiness and per-collector health
    bpf/                          Kernel programs and generation instructions
    tests/                        Host compatibility and upgrade fixtures
  contracts/
    openapi/                      Versioned REST descriptions
    fixtures/                     Shared protocol examples and edge cases
  deployments/
    compose.yaml                  Development dependencies and health checks
    examples/                     Redacted configuration and host install examples
```

### Dependency rules

1. Domain types use standard Go types and express business rules. Keep Gin, SQL drivers and provider SDKs outside this layer.
2. Application operations receive the interfaces they use. HTTP handlers depend on operations. PostgreSQL adapters implement their storage interfaces.
3. Bootstrap constructs concrete dependencies once. Avoid global mutable clients, hidden service locators and package initialization that opens network connections.
4. Modules import another module's published contracts only. Go's `internal` boundary prevents imports from outside Core, but sibling packages can still import one another. Enforce the module rules in CI with import checks.
5. Core and Agent communicate through versioned wire formats. Go's internal packages cannot serve as a shared protocol across these module boundaries. Use schema fixtures or generated clients.
6. Keep small modules flat. The expanded Fleet example is justified by its transaction, ordering and transport behavior. A simple email template renderer needs fewer layers.

## Design patterns in Go

| Pattern | NEXOPS use case | Advantage | Cost or limit |
|---|---|---|---|
| Modular monolith | Keep Core features independently owned in one deployment | Easy local calls and transactions | Shared process failures and release cycle |
| Ports and adapters | [ContainerDiscoverer](../backend/services/docker-agent/internal/application/container_service.go) hides Docker access behind a consumer-owned interface | Test discovery without a Docker socket | Interfaces that merely mirror a library add maintenance |
| Application service | Coordinate user authorization, revocation and audit | One policy for HTTP and future CLI callers | Split by use case if a service accumulates unrelated methods |
| Repository | Persist agent enrollment and rotation with operation-specific SQL | Keeps locking and SQL out of handlers | Generic CRUD obscures organization scope and atomic changes |
| Constructor injection | Bootstrap supplies stores, clocks, providers and loggers | Dependencies and test substitutions are visible | Long constructors can signal too many responsibilities |
| Strategy | Select console, Resend or a future Postal adapter, or one telemetry exporter | Provider changes stay isolated | Normalize errors without hiding provider-specific retry advice |
| Registry | Resolve an enabled collector or [email topic handler](../backend/services/email-service/internal/transport/messaging/kafka/consumer_registry.go) by name | Explicit extension point | Reject unknown or duplicate registrations at startup |
| Transactional outbox | Save an account and delivery intent together | Survives a process crash between commit and dispatch | Requires leasing, cleanup, deduplication and replay handling |
| Observer | Notify dashboard listeners when an inventory revision changes | Writers do not need to wait on browser connections | Local subscribers miss events on other replicas |
| State machine | Track pending, delivered, retryable and terminal jobs | Makes illegal transitions testable | Keep it as explicit Go states unless workflows need more |
| Bulkhead | Separate control requests, telemetry and worker concurrency budgets | An overloaded exporter need not starve revocation | Each pool needs capacity and monitoring |
| Read/write separation | Query a paginated fleet view separately from enrollment commands | Read models can evolve independently | Separate databases or event sourcing would introduce consistency work without a current requirement |

### Worked example — revoke an agent

The following proposed application code illustrates dependency direction. The HTTP adapter supplies an authenticated user and validated IDs. A policy adapter checks membership and permission. The storage adapter updates the scoped row and appends the audit entry in one transaction.

```go
type UserID string
type OrganizationID string
type AgentID string

type Authorizer interface {
    Require(context.Context, UserID, OrganizationID, string) error
}

type RevocationStore interface {
    RevokeAndAudit(context.Context, OrganizationID, AgentID, UserID) error
}

type RevokeAgent struct {
    Policy Authorizer
    Store  RevocationStore
}

func (op RevokeAgent) Execute(ctx context.Context, actor UserID,
    org OrganizationID, agent AgentID) error {
    if err := op.Policy.Require(ctx, actor, org, "agents.revoke"); err != nil {
        return err
    }
    return op.Store.RevokeAndAudit(ctx, org, agent, actor)
}
```

This excerpt omits package declarations and adapter implementations. A preliminary policy check can race with a membership change. Where immediate permission revocation is required, revalidate the grant inside the write transaction using a consistent locking policy. Test that a denied operation never reaches the store, a foreign agent cannot be updated and repeated requests produce only one successful state-change audit entry.

## Use cases and failure paths

### 1. A provider outage during signup

**Why this matters.** Login requires verification. A successful registration response must correspond to recoverable delivery work even if the mail provider is down.

```mermaid
sequenceDiagram
    participant U as User
    participant C as Core
    participant D as PostgreSQL
    participant W as Delivery worker
    participant P as Provider
    U->>C: Register
    C->>D: Save user, token record and job atomically
    D-->>C: Commit
    C-->>U: Verification pending
    W->>D: Claim due job with a lease
    W->>P: Send with stable delivery ID
    alt Accepted
        W->>D: Record provider acceptance
    else Temporary failure
        W->>D: Schedule bounded retry
    else Expired or permanently invalid
        W->>D: Record terminal outcome
    end
```

Store a verification token digest for validation. The worker also needs a way to construct the actual link. One option is an encrypted, expiring job payload whose decryption key is kept outside the database. Delete sensitive payloads when the job is terminal. A digest alone cannot reconstruct a link.

If the transaction fails, return an error without leaving a partial account. If the worker dies after provider acceptance, a replay is possible. Reuse a provider idempotency key where supported and record acceptance separately from inbox delivery. On resend, invalidate previous links and skip obsolete queued jobs. Rate-limit resend requests.

### 2. An administrator installs a host agent

1. Authenticate the administrator and check the organization-specific enrollment permission.
2. Return a short-lived enrollment token once. Persist its digest, intended organization, issuer, name and expiry.
3. The agent presents the token over the outbound enrollment connection. Core atomically consumes an unused, unexpired token and creates one credential record.
4. The agent persists its credential in a restricted local state file before sending heartbeats. Restarting uses the saved credential.
5. A second redemption must fail even under simultaneous requests. If the response is lost after commit, show the orphaned agent to the administrator, revoke it and issue a fresh enrollment token. Do not silently make the token reusable.

**Tradeoff.** One-time tokens reduce the lifetime of installation credentials. They require a documented recovery path for interrupted installs.

### 3. The host is online but Docker stops responding

```mermaid
flowchart TD
    A[Receive agent heartbeat] --> B{Credential active?}
    B -->|No| C[Reject update]
    B -->|Yes| D[Record server receipt time and runtime state]
    D --> E{Inventory included?}
    E -->|No| F[Keep previous snapshot and capture time]
    E -->|Yes| G{Revision newer?}
    G -->|No| F
    G -->|Yes| H[Replace snapshot and record revision]
    F --> I{Visible state changed?}
    H --> I
    I -->|Yes| J[Signal authorized subscribers after commit]
    I -->|No| K[Finish without broadcast]
```

Display three independent fields — host last contact, Docker reachability and inventory capture time. A host can be online while Docker is unavailable. Preserve old inventory with a stale indicator. A successful empty scan means zero containers and should replace the old list.

For the proposed protocol, persist a monotonic inventory revision across agent restarts. Bind it to the registered agent. If local state is replaced, require an explicit enrollment or generation reset. Use server receipt time for liveness so host clock drift cannot keep an agent online. Reevaluate offline transitions on a timer or at read time because a dead agent sends no final heartbeat.

### 4. A deployment causes higher API latency

A developer selects a service and a time window. Core checks query permission, bounds the range and loads request percentiles, error rates and deployment markers. A selected trace identifies the slow dependency. Kernel-derived observations can indicate retransmissions or latency to the same peer. Display capture times and missing sources. Without an application span or database evidence, the system cannot attribute a slow connection to a particular query.

**Tradeoff.** Querying historical stores independently preserves partial results during an outage. The dashboard must label partial results and distinguish an empty successful query from a timeout.

### 5. A viewer loses access during a live session

Validate organization scope when the stream opens. Close affected streams on membership change, enforce a maximum session lifetime and recheck permission on every snapshot read. A missed disconnection event must never authorize a subsequent API read. Send a resource revision in the event rather than a sensitive inventory payload. A newly authorized reconnect fetches current state.

## API contracts

The following paths are already registered in the [identity router](../backend/services/identity-organization-service/internal/transport/http/router.go), [identity routes](../backend/services/identity-organization-service/internal/transport/http/routes/identity_routes.go), [manager](../backend/services/infrastructure-agent/internal/transport/http/manager.go) and [local Docker router](../backend/services/docker-agent/internal/transport/http/router.go). The last column describes the target policy.

| Method | Path | Caller and target responsibility |
|---|---|---|
| POST | `/api/v1/identity/register` | Public signup with abuse limits and durable verification intent |
| POST | `/api/v1/identity/email/verify` | Holder of a valid, unused verification token |
| POST | `/api/v1/identity/login` | Active verified user with valid credentials |
| POST | `/api/v1/identity/refresh` | Rotate a valid refresh token exactly once |
| POST | `/api/v1/identity/logout` | Revoke the refresh session |
| GET | `/api/v1/identity/me/organizations` | Return the authenticated user's active memberships |
| POST | `/api/v1/agents/enrollment-tokens` | Administrator with enrollment permission |
| POST | `/api/v1/agents/enrollment-tokens/reset` | Authorized replacement of an unused token |
| POST | `/api/v1/agents/enroll` | Holder of a single-use enrollment token |
| POST | `/api/v1/agents/heartbeat` | Active agent reporting its own state |
| GET | `/api/v1/agents` | Organization-scoped viewer with bounded results |
| GET | `/api/v1/agents/events` | Authorized live subscriber with a reconnect path |
| DELETE | `/api/v1/agents/:id` | Administrator with revocation permission |
| GET | `/api/v1/containers` | Local Docker agent only. Keep isolated from public management traffic |

**Proposed extensions.** Add verification resend, scoped time-series queries and audit history incrementally. Keep v1 compatible while older agents are deployed. Treat absent optional fields as legacy behavior. Introduce a new version for incompatible response formats or mandatory ordering fields.

**Errors.** Preserve current response fixtures during migration. For new contracts, use a stable code, safe message and request ID. Distinguish malformed requests (400), invalid credentials (401), missing permission (403), inaccessible scoped resources (404), state conflicts (409), limits (429) and dependency unavailability (503). Never expose provider responses or database errors directly to users.

## Persistence and consistency

### Data ownership and indexes

| Data | Proposed access path | Consistency and lifecycle |
|---|---|---|
| Users and refresh sessions | Unique normalized login identifier, token digest lookup | Rotate under a transaction. Revoke expired or disabled sessions according to policy |
| Memberships and grants | Organization and user lookup, active memberships by user | Check active status on sensitive actions. Avoid stale long-lived role claims |
| Enrollment tokens | Digest lookup and expiry cleanup | One atomic consume-and-create operation |
| Managed agents | Organization, creation time and ID for stable cursor pagination | Keep revocation history and separate liveness from runtime health |
| Current container inventory | Agent identity, latest revision and JSONB snapshot | Fast whole-host reads. Large frequent replacements increase write amplification |
| Delivery jobs | Index due jobs by next attempt and ID, scoped to eligible states | Short lease, finite attempts, expiry and terminal retention |
| Audit entries | Organization, event time and event ID | Append in the action transaction. Restrict access and redact credentials |
| Historical signals | Tenant, service, workload and bounded time range | Separate retention for metrics, logs and traces. Monitor ingestion delay |

These are access requirements. Inspect existing indexes and representative query plans before creating new ones. The [current registry migration](../backend/services/infrastructure-agent/internal/infrastructure/postgres/migrations/001_agent_registry.sql) already indexes organization and creation time. Adding a tie-breaking ID supports deterministic pagination when timestamps match.

### Choosing storage

- **PostgreSQL for operational state.** Transactions fit single-use enrollment, membership changes and outbox creation. Avoid using the same busy tables for raw high-frequency telemetry.
- **JSONB for the latest inventory.** Replacing one snapshot simplifies reconciliation. Normalize current containers if the dominant query becomes searching by image across many hosts. Benchmark this before maintaining both representations.
- **Dedicated time-series storage for metrics.** Start with one compatible backend. Evaluate VictoriaMetrics or an existing Prometheus-compatible service against actual query ranges and retention requirements.
- **Logs and traces later.** Evaluate ClickHouse for high-volume log search and Jaeger with compatible persistent storage for trace retrieval when those workflows exist. Each store introduces backup, retention, access control and on-call costs.

### Transaction boundaries

| Operation | Commit together | Perform after commit |
|---|---|---|
| Register | Account, token digest, protected email job | Provider delivery |
| Verify | Consume valid token, mark verified, provision default membership and enqueue welcome job | Send welcome message |
| Enroll | Consume enrollment token and create agent | Return credential and update the dashboard |
| Revoke | Check scope, revoke credential and record audit action | Broadcast state change and invalidate cached decisions |
| Heartbeat | Validate active credential and update accepted state | Signal changed state only |

Keep provider calls outside database transactions. A delivery worker can claim a small batch using row locking with SKIP LOCKED, commit the lease, perform network I/O and update status only if it still owns the lease. Reclaim abandoned jobs after expiry. A lease limits concurrent work but cannot guarantee exactly-once external delivery.

## Agent and eBPF architecture

The Agent manages three independent activities. Registration and heartbeat maintain identity. Collectors observe the host. Exporters move batches without blocking the control loop.

| Source | Why collect it | Failure behavior |
|---|---|---|
| Docker events and full scans | Quickly detect changes and repair missed events | Preserve the last good snapshot and report stale state |
| Host counters | Explain CPU saturation, memory pressure and disk exhaustion | Mark unavailable counters individually |
| Container logs | Preserve crash context across restarts | Rotate cursors, redact before export and expose dropped bytes |
| Optional eBPF | Observe TCP behavior, workload relationships and later CPU or I/O profiles | Disable unsupported features individually and keep other collectors healthy |

### eBPF extension boundary

1. Probe kernel capabilities, required permissions and available type metadata at startup. Expose per-feature status and an actionable reason for disabled collection.
2. Evaluate C kernel programs and Go userspace bindings through cilium/ebpf. Use CO-RE where kernel BTF metadata supports it. Maintain a tested compatibility matrix.
3. Attribute observations using workload metadata captured at observation time. Cgroups, container IDs, process lifetimes and network namespaces help distinguish reused addresses.
4. Aggregate network metadata locally. Bound kernel maps, queues and event rates. Avoid payload capture, arguments and environment values by default.
5. Release resources on cancellation. Test restarts, partial startup, upgrade failure and unsupported hosts. Separate privileged collection into a restricted helper when the deployment requires stronger isolation.

**Why an optional helper?** Keeping everything in one process simplifies deployment. A privileged helper can reduce the permissions needed by exporters and network-facing code, at the cost of another local protocol, lifecycle and packaging step. A read-only socket mount does not limit the Docker API operations the daemon will accept. Review actual daemon access separately.

**What the graph can claim.** An observed connection supports an edge between two peers. It cannot establish that a particular Kafka producer triggered a downstream handler, or that an encrypted call executed a particular operation. Include source, last observation and uncertainty on every inferred edge.

## Capacity and scaling

### Worked capacity example

The following numbers are planning assumptions, not benchmark results. Assume 1,000 agents, a 15-second heartbeat, a separate 15-second inventory report and a 50 KiB average uncompressed snapshot.

| Quantity | Calculation | Result |
|---|---|---|
| Heartbeat rate | 1,000 / 15 | About 67 requests/s |
| Inventory rate | 1,000 / 15 | About 67 additional requests/s |
| Combined manager traffic | 2 × 1,000 / 15 | About 133 requests/s before bursts |
| Inventory ingress | 1,000 × 50 KiB / 15 | About 3.26 MiB/s |
| Daily snapshot traffic | 1,000 × 50 KiB × 5,760 | About 275 GiB/day before compression |
| Latest snapshot payload | 1,000 × 50 KiB | About 49 MiB before database overhead |

Traffic volume and stored snapshot size differ substantially. Keep the liveness heartbeat small. Compute a stable inventory digest that excludes volatile timestamps, upload changed snapshots and periodically reconcile. Add jitter to schedules so a fleet restart does not align every agent. The current application caps an inventory at 1,000 containers. Define a complete, ordered chunking protocol before supporting larger hosts. Never replace a complete snapshot with a partial scan.

### Scaling decisions

| Measured symptom | First intervention | When to introduce infrastructure |
|---|---|---|
| Repeated dashboard refreshes | Coalesce by organization and revision | Add shared fan-out when several Core replicas serve live sessions |
| Slow organization lookup | Profile queries and verify indexes | Cache only with bounded staleness and a revocation strategy |
| Email backlog grows | Inspect oldest job, provider throttling and retry causes | Run dedicated workers when jobs compete with request processing |
| Telemetry spikes increase login latency | Limit batch size, queue depth, pool size and concurrency | Extract ingestion when isolation within Core fails load tests |
| Multiple independent consumers require replay | Establish event schemas, identities and retention | Retain or adopt Kafka if replay and throughput justify it |
| Time-series costs grow rapidly | Limit label cardinality and downsample old data | Scale the metrics store independently of transactional state |

Keep raw URLs, request IDs and user emails out of metric labels. Limit concurrent queries and time ranges per organization. Measure per-host overhead before enabling costly profiling across the fleet.

## Operations and testing

### Runtime behavior

- **Startup.** Validate required configuration, verify migrations, open pools, register handlers and start supervised workers. Run schema migrations once per release under a lock. Refuse readiness on incompatible schema.
- **Health.** Liveness reports whether the process can run. Readiness checks essential dependencies for serving requests. A provider outage should show delayed delivery without making agent revocation unavailable.
- **Shutdown.** Stop admitting new work, signal long-lived streams, stop claiming jobs, drain requests within a deadline and close pools last. Return unfinished jobs through lease expiry.
- **Observability.** Follow a request ID through API logs, outbox job IDs and provider outcomes. Track enrollment rejections, oldest pending job, stale agents, queue drops, active SSE streams, database waits and ingestion lag.
- **Isolation.** Resolve organization scope from authenticated identity and membership. For agent writes, derive scope from its credential. Apply the same scope to exports, cache keys, traces, background jobs and notifications.
- **Recovery.** Test backup restoration, lost agent state, provider outages and replay. Document which historical data may be absent after recovery and what users see during gaps.

### Verification matrix

| Layer | Test | Acceptance criterion |
|---|---|---|
| Unit | Denied revocation using fake policy and store | No write is attempted |
| PostgreSQL | Concurrent redemption against one token | Exactly one committed agent |
| PostgreSQL | Failure during audit append | Revocation transaction rolls back |
| Delivery | Expired email followed by valid email | Expired job terminates and the next job proceeds |
| Delivery | Worker crashes after provider acceptance | Lease recovers and the same delivery ID is reused |
| Contract | Existing agent sends a heartbeat without inventory | Stored inventory remains intact |
| Ordering | Older snapshot arrives after newer snapshot | Latest revision remains unchanged |
| Tenant isolation | User reads another organization's list, stream or logs | No foreign data is returned |
| SSE | Two replicas, interrupted connection and reconnect | Updated inventory is visible after resynchronization |
| Host | Docker inaccessible and eBPF unsupported | Agent still reports health with feature-specific failures |
| Load | Exporter unavailable while hosts keep sending | Memory stays bounded and control requests remain responsive |
| Upgrade | Reuse persisted credential from the previous binary | Host retains identity without duplicate enrollment |

Run current module checks from the repository root in an environment with the required Go toolchain, dependency access and local test listeners.

```bash
set -e
for module in backend/services/*; do
  [ -f "$module/go.mod" ] || continue
  (cd "$module" && go test ./... && go vet ./...)
done
```

Add race tests for stream subscription and shutdown on supported CI runners. Keep integration tests with real disposable databases separate from mock-based unit tests. The matrix describes target coverage. It does not claim these scenarios already pass.

## Migration and rollback

| Step | Change | Gate before continuing | Recovery |
|---|---|---|---|
| 1. Freeze contracts | Capture API fixtures, agent state formats and database counts | Current clients replay successfully | Leave current deployments in place |
| 2. Repair existing delivery | Bound retries, add terminal handling and persist delivery intent | Registration survives broker outage and expired jobs stop blocking | Pause dispatch and reconcile queued work by ID |
| 3. Establish Core | Move identity and permission logic behind explicit interfaces | Login, refresh, membership and denied actions match expected behavior | Route traffic back to compatible identity deployment |
| 4. Move Fleet | Preserve organization IDs, credential digests and manager routes | Existing agents reconnect, and revoked ones remain rejected | Stop the new writer before restoring the old manager |
| 5. Consolidate delivery | Shift new jobs to Core worker and drain Kafka | No unexplained delivery gaps or duplicate sends | Stop new claims and reconcile before resuming old delivery |
| 6. Upgrade Agent | Wrap Docker behavior behind the supervisor | A canary host preserves credentials and reports accurate state | Restore previous binary and compatible state file |
| 7. Add telemetry | Enable host history, then opt-in eBPF on tested hosts | Measured overhead fits host budgets and unsupported hosts stay healthy | Disable optional collectors independently |
| 8. Retire old paths | Remove obsolete services, configuration and dependencies | No remaining consumers, writers or rollback dependencies | Retain backups and prior artifacts through the agreed recovery window |

**Database cutover deserves its own rehearsal.** Identity and Fleet currently have separate migration histories. Inventory the actual deployment databases before assuming they share one instance. Preserve applied versions, reconcile conflicting migration numbers and rehearse imports on a copy. Check ownership relationships, token digests and row counts. Coordinate a single writer per data set during the switch. Never run a fresh combined migration sequence blindly against a populated installation.

**First implementation slice.** Start with the expired-message regression test, an atomic verification delivery request and an authorized agent revocation test. These changes exercise the three boundaries that matter most during consolidation — durable work, transaction ownership and organization scope. Move directories only after those behaviors are protected.
