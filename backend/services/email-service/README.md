# Email Service Configuration

This module currently contains the typed environment configuration loader.
`config.Load()` reads `.env` when present; process environment variables take
precedence over values from the file. Copy `.env.example` to `.env` for local
configuration.

The loader returns server, Kafka, and email settings and validates numeric
ports, retry counts, Kafka broker addresses, and duration values.
