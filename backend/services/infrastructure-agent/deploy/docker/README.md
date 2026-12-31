# Infrastructure agent manager

This service is the central registry for runtime agents. It does not access a
Docker socket. Docker hosts run the separate `docker-agent` service and send
heartbeats to this manager over HTTPS.

## Local manager setup

Copy the example environment file and set a random database password. Set
`IDENTITY_SERVICE_URL` to an address reachable from the manager container. The
identity service must expose `GET /api/v1/identity/me/organizations`.

```sh
cp deploy/docker/manager.env.example deploy/docker/manager.env
docker compose --env-file deploy/docker/manager.env -f deploy/docker/compose.yaml up --build -d
```

For production, use a managed PostgreSQL instance and place the manager behind
an HTTPS reverse proxy. The Compose port is bound to localhost for local
validation and must not be published directly to the internet.

## Enrollment API

A signed-in NEXOPS user creates a one-use token for an organization:

```http
POST /api/v1/agents/enrollment-tokens
Authorization: Bearer <NEXOPS access token>
Content-Type: application/json

{"organization_id":"<organization UUID>","name":"prod-docker-host-01"}
```

The identity service validates the access token and returns the user's active
organization memberships. The manager refuses to issue a token for an
organization outside that membership list. Enrollment tokens expire after ten
minutes and can be redeemed only once.

To replace an unredeemed token, the authenticated owner can call
`POST /api/v1/agents/enrollment-tokens/reset` with the same organization,
agent name, and current token. The manager invalidates the old token and issues
its replacement atomically.

The manager lists the user's organization agents at
`GET /api/v1/agents?organization_id=<organization UUID>` and revokes an agent
with `DELETE /api/v1/agents/<agent UUID>?organization_id=<organization UUID>`.
The authenticated `GET /api/v1/agents/events?organization_id=<organization UUID>`
endpoint streams inventory updates to dashboard clients. Agents authenticate
heartbeats and inventory reports with their own revocable credentials.

The manager tracks agent name, organization, runtime, version, health, and
last-seen time. It also stores the latest container inventory. Container
resource samples are grouped under `metrics.cpu`, `metrics.memory`, and
`metrics.network`; CPU includes utilization, user/system CPU time, configured
limits, and throttling where the Docker Engine reports them. Inventory is
returned only through the authenticated organization-scoped agent list.
Environment variables, logs, and container contents are not collected.
