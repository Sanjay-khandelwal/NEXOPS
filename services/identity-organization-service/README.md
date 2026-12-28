# Identity Organization Service

Identity and organization service with a Gin HTTP server.

## Development

- `make run` starts the API entry point.
- `make test` runs Go tests.
- `make build` builds the API.

The server exposes `GET /health`. Configuration is loaded from `.env` when present;
process environment variables take precedence.
Copy `.env.example` to `.env` and adjust the values for your environment.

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
