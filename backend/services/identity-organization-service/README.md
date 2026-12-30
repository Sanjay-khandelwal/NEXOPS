# Identity Organization Service

Identity and organization service with a Gin HTTP server.

## Development

- `make run` connects to PostgreSQL, applies pending Goose migrations, then starts the API.
- `make test` runs Go tests.
- `make build` builds the API.

The server exposes `GET /health`. Configuration is loaded from `.env` when present;
process environment variables take precedence.
Copy `.env.example` to `.env` and adjust the values for your environment.

After registration, the service saves a SHA-256 hash of a random verification token
for 24 hours and publishes the raw token to the `identity.email.verification` Kafka
topic. An email-service consumer must use that event to deliver the verification link.
Kafka publishing is asynchronous: registration does not wait for broker delivery,
and delivery failures are logged. The queue is in memory, so a process crash can
lose messages that have not yet been delivered.
Submit the token to `POST /api/v1/identity/email/verify` as `{"token":"..."}` to verify
the address. Tokens are single-use and expired tokens are rejected. Successful
verification creates a default organization for the user and an active membership.

Login is available at `POST /api/v1/identity/login`. It requires a verified email
and returns a short-lived access token and a rotating refresh token. Send the refresh
token to `POST /api/v1/identity/refresh` to rotate the pair, or to
`POST /api/v1/identity/logout` to revoke it. Refresh tokens are opaque, stored hashed,
and replaced on use. The login response includes the user's default organization ID.

`GET /api/v1/identity/me/organizations` accepts the access token as a Bearer token and
returns the authenticated user ID and their active organization IDs. The agent
management service uses this endpoint to verify organization membership before
creating enrollment tokens or listing and revoking organization agents.

For local development, create the topic before registering users:

```bash
docker exec kafka /opt/kafka/bin/kafka-topics.sh \
  --bootstrap-server kafka:29092 \
  --create --if-not-exists \
  --topic identity.email.verification \
  --partitions 3 --replication-factor 1
```

## Database migrations

The server applies pending migrations from `migrations/` automatically at startup.
The database itself must already exist. To manage migrations manually, use Goose:

```bash
goose -dir migrations postgres "postgres://postgres@localhost:5432/identity_organization?sslmode=disable" up
```

Migration status and rollback commands:

```bash
goose -dir migrations postgres "postgres://postgres@localhost:5432/identity_organization?sslmode=disable" status
goose -dir migrations postgres "postgres://postgres@localhost:5432/identity_organization?sslmode=disable" down
```

| Variable | Default | Description |
| --- | --- | --- |
| `SERVER` | `8080` | HTTP port |
| `GIN_MODE` | `release` | Gin mode: `debug`, `release`, or `test` |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `postgres` | PostgreSQL user |
| `DB_PASSWORD` | empty | PostgreSQL password |
| `DB_NAME` | `identity_organization` | PostgreSQL database name |
| `DB_SSLMODE` | `disable` | PostgreSQL SSL mode |
| `JWT_SECRET` | required | JWT signing secret, at least 32 bytes |
| `JWT_ISSUER` | `identity-organization-service` | JWT issuer |
| `JWT_EXPIRY` | `15m` | Access-token lifetime as a Go duration |
| `JWT_REFRESH_EXPIRY` | `720h` | Refresh-token lifetime as a Go duration |
| `KAFKA_BROKERS` | `localhost:9092` | Comma-separated Kafka broker addresses |
