# Email Service

Starter structure for the email service.

The domain, application, infrastructure, and interface files are placeholders
for their corresponding service components.

## Layer Responsibilities

| Layer | Responsibility |
| --- | --- |
| `domain` | Business entities, rules, and interfaces |
| `application` | Use cases and application DTOs |
| `infrastructure` | Kafka, PostgreSQL, SMTP, and Resend implementations |
| `interfaces` | Kafka handlers and HTTP handlers |
| `config` | Environment configuration |
| `bootstrap` | Dependency initialization and wiring |
| `cmd` | Application entry point |
