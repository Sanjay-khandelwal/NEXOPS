# NexOps frontend

React, TypeScript, Vite, React Router, and Tailwind CSS frontend for identity
registration, verification, and login.

## Run locally

1. Start the identity service with its PostgreSQL and Kafka dependencies.
2. From this directory, install dependencies and start Vite:

   ```powershell
   npm install
   npm run dev
   ```

3. Open the URL printed by Vite (normally `http://localhost:5173`).

Vite proxies identity requests to `http://localhost:8081` and agent connector
requests to `http://localhost:8086`. Override those local development targets
with `VITE_IDENTITY_API_TARGET` and `VITE_AGENT_CONNECTOR_API_TARGET`. For local
Docker Desktop testing, set `VITE_AGENT_CONNECTOR_PUBLIC_URL` to
`http://host.docker.internal:8086`; this HTTP address is accepted only during
Vite development and is reachable from containers on that same Docker
Desktop. Remote/customer installs require a public HTTPS URL. In production,
the installer uses the current HTTPS app origin unless that variable
overrides it, so route `/api/v1/identity` and `/api/v1/agents` through the
HTTPS reverse proxy to their respective services.
Set `VITE_DOCKER_AGENT_IMAGE` to the versioned image reference used by the
installer. Its current default is `sanjay932/nexops:tagname`; the image tag
must exist in Docker Hub before customers can pull it.

The registration form posts to `/api/v1/identity/register`. After registration,
the service publishes the email-verification event to Kafka; delivery requires
the email service's consumer to be running. Successful verification creates the
user's default organization. Login returns access and refresh tokens; refresh
tokens are rotated on session restore and logout revokes the active refresh
token.

## Structure

- `src/App.tsx`: route composition.
- `src/pages`: route-level pages.
- `src/features/auth/api`: identity HTTP requests.
- `src/features/auth/model`: persisted client session shape.
- `src/features/auth/state`: login, refresh, and logout session lifecycle.
- `src/features/auth/components`: registration, login, and route protection.
- `src/pages/AgentInstallPage.tsx`: runtime selection, organization-authorized enrollment, and Docker host install instructions.
- `src/features/agents/api`: identity organization lookup and agent connector API calls.
- `src/components`: shared layout and reusable form controls.
- `src/shared`: generic API utilities.

The agent setup page creates a one-use, organization-scoped token through Agent
Connector and provides a single Linux install command that securely prompts for
the token, saves it, and starts the Docker agent. An unused token can be reset
from the install step; resetting invalidates the previous token. The Docker
agent redeems the token, persists its credential, and sends runtime health
heartbeats. The workspace separates overview, host, container, and live
activity pages. Container resource data is grouped by CPU, memory, and network;
CPU includes utilization, user/system time, configured limits, and throttling
where available. Docker lifecycle changes arrive through the live event stream;
resource metrics are sampled every 15 seconds. The Docker agent can optionally
export the same CPU samples to an OTLP HTTP OpenTelemetry collector when its
endpoint is configured. Environment variables, logs, and container contents
are not collected. Docker image publishing is still a manual release step.

The browser session keeps the access and rotating refresh tokens in
`sessionStorage`. On reload, the auth provider rotates the refresh token before
restoring the protected workspace.
