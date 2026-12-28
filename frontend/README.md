# NexOps frontend

React, TypeScript, Vite, React Router, and Tailwind CSS frontend for identity
registration.

## Run locally

1. Start the identity service with its PostgreSQL and Kafka dependencies.
2. From this directory, install dependencies and start Vite:

   ```powershell
   npm install
   npm run dev
   ```

3. Open the URL printed by Vite (normally `http://localhost:5173`).

Vite proxies `/api` requests to `http://localhost:8080`. The registration form
posts to `/api/v1/identity/register`. After registration, the service publishes
the email-verification event to Kafka; delivery requires the email service's
consumer to be running.

## Structure

- `src/App.tsx`: route composition.
- `src/pages`: route-level pages.
- `src/features/auth`: registration workflow and API calls.
- `src/components`: shared layout and reusable form controls.
- `src/shared`: generic API utilities.
