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

Vite proxies `/api` requests to `http://localhost:8081`. The registration form
posts to `/api/v1/identity/register`. After registration, the service publishes
the email-verification event to Kafka; delivery requires the email service's
consumer to be running. Successful verification creates the user's default
organization. Login returns access and refresh tokens; refresh tokens are rotated
on session restore and logout revokes the active refresh token.

## Structure

- `src/App.tsx`: route composition.
- `src/pages`: route-level pages.
- `src/features/auth/api`: identity HTTP requests.
- `src/features/auth/model`: persisted client session shape.
- `src/features/auth/state`: login, refresh, and logout session lifecycle.
- `src/features/auth/components`: registration, login, and route protection.
- `src/pages/AgentInstallPage.tsx`: runtime selection and Docker host install instructions.
- `src/components`: shared layout and reusable form controls.
- `src/shared`: generic API utilities.

The current agent setup page provides local Docker-agent installation
instructions from a NEXOPS source checkout. The Docker agent does not yet enroll
with the central agent connector, so it will not appear in a managed-agent
list after installation.

The browser session keeps the access and rotating refresh tokens in
`sessionStorage`. On reload, the auth provider rotates the refresh token before
restoring the protected workspace.
