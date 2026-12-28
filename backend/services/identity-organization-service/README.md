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
Submit the token to `POST /api/v1/identity/email/verify` as `{"token":"..."}` to verify
the address. Tokens are single-use and expired tokens are rejected.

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
| `KAFKA_BROKERS` | `localhost:9092` | Comma-separated Kafka broker addresses |
