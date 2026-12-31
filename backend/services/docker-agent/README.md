# Docker agent

The Docker agent runs on a Linux Docker host. It provides a local health and
container API and enrolls with Agent Connector to report its version and Docker
reachability. It watches Docker lifecycle events (including start, stop, update,
restart, health, and removal) and forwards each action with its Docker timestamp
to the workspace live-activity stream. It also refreshes inventory on events and
samples resource metrics every 15 seconds. The authorized workspace dashboard
receives container IDs, names, images, state, health, port mappings, start times,
restart counts, CPU, memory, container-network bytes/packets/errors/drops by
interface, and disk read/write counters when Docker reports them. The database stores the
latest inventory snapshot; live activity is session-only and is not retained as
event history.

Container logs are fetched only on request by an authenticated organization
member. The UI requests the latest 100 lines, capped at 64 KiB; the Manager
relays the response without storing it. Logs can contain secrets or personal
data, so limit organization access appropriately. The agent does not collect
environment variables or container contents.

## Container lifecycle control

The install flow includes an organization-scoped permission checkbox, enabled
by default for new agents. When enabled, organization members can issue
start/stop/restart/pause/resume/kill/remove actions from the NEXOPS container
table. Existing hosts can change the permission from their host details page.
The Manager validates the permission and organization membership, then sends
commands over the agent's authenticated outbound connection. Removal preserves
Docker volumes. Replacing an image or recreating a container is not part of
these lifecycle actions.

The Docker socket grants the agent broad host control regardless of the socket
mount's `:ro` flag; the permission is enforced by the Manager command path, not
by Docker's socket file permissions.

CPU, memory, per-interface network, and disk-I/O metrics are collected from
Docker Engine's stats API and emitted as OpenTelemetry metrics when
`OTEL_EXPORTER_OTLP_ENDPOINT` or `OTEL_EXPORTER_OTLP_METRICS_ENDPOINT` is
configured. The agent uses OTLP over HTTP/protobuf. For a customer install,
export the collector endpoint in the host shell before running the generated
install command, for example
`export OTEL_EXPORTER_OTLP_ENDPOINT=http://host.docker.internal:4318`. Without
an endpoint, the dashboard inventory still carries sampled metrics and no
external telemetry export is attempted.

The agent does not infer application request failures, distributed traces, or
root causes from Docker statistics. NEXOPS does not currently ingest or store
those application-level signals; they require application instrumentation and
a future Manager ingestion/correlation path. Disk operations and per-interface
counters are exported only when Docker reports them.

## Publish a versioned Docker Hub image

The customer installer defaults to `sanjay932/nexops:tagname`. Build and push
that image before offering the install flow to customers:

```sh
docker login --username sanjay932
docker build --build-arg AGENT_VERSION=tagname -t sanjay932/nexops:tagname .
docker push sanjay932/nexops:tagname
```

The `sanjay932` account must own the `nexops` repository. Do not put Docker Hub
credentials in source code or frontend configuration. Set
`VITE_DOCKER_AGENT_IMAGE` in the frontend build environment when changing the
image reference.

## Customer installation

The NEXOPS UI generates an organization-scoped, one-use enrollment token and
shows the customer Docker commands. The customer runs those commands in a
Linux shell on the Docker host. The token is entered through a hidden prompt
and saved with restricted file permissions; it is not embedded in the Docker
command. The agent stores its long-term credential in a Docker volume.

Use the manager's HTTPS URL, reachable from the Docker host. `localhost` is
not the manager from inside the container.

## Local Compose deployment

For development from this source checkout, provide the manager URL, token file
path, and Docker socket group ID, then start the Compose overlay:

```sh
export AGENT_MANAGER_URL=https://agents.example.com
export AGENT_ENROLLMENT_TOKEN_FILE="$PWD/.agent-enrollment-token"
export DOCKER_SOCKET_PATH=/var/run/docker.sock
export DOCKER_GID="$(stat -c '%g' "$DOCKER_SOCKET_PATH")"
docker compose -f compose.yaml -f compose.manager.yaml up --build -d
```

After Agent Connector reports the agent online, clear the one-time token file:

```sh
sudo truncate -s 0 "$AGENT_ENROLLMENT_TOKEN_FILE"
```

## Verify

Run on the Docker host:

```sh
curl http://127.0.0.1:8085/health
curl http://127.0.0.1:8085/api/v1/containers
curl 'http://127.0.0.1:8085/api/v1/containers?all=true'
```

The local API is bound to host loopback only. Docker socket access grants broad
control over the host; deploy only an image you trust. The socket bind mount is
read-only, but this does not restrict Docker API operations, so the connector
image itself must also be trusted.
