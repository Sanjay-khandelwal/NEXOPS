# Email Service

The email service sends HTML messages through a provider-independent domain
interface. Resend is the currently supported provider; the Kafka consumer
handles identity email-verification events. SMTP is not wired yet.

## Configuration

Set `EMAIL_PROVIDER=resend`, `RESEND_API_KEY`, and `RESEND_FROM_EMAIL`.
`RESEND_FROM_NAME` defaults to `NexOps`; `EMAIL_REQUEST_TIMEOUT` defaults to
`10s`. Configure `KAFKA_BROKERS` and set `EMAIL_VERIFICATION_URL` to the
frontend's `/verify-email` route (for local development:
`http://localhost:5173/verify-email`). That page sends the token to the
identity service's `/api/v1/identity/email/verify` endpoint. Environment
variables take precedence over `.env`.

When `APP_ENV=development`, leaving `RESEND_API_KEY` empty selects console-only
delivery: the service prints each clickable one-time verification link and
commits the event without calling Resend. If Resend delivery fails, the link
is printed in development and the same Kafka event remains uncommitted while
the consumer retries it after the configured backoff. Later events wait until
the failed event succeeds. Links are never printed in other environments
because they contain a verification token.

Run the Gin health server with:

```powershell
go run ./cmd/api
```

## Sending an email

The application depends only on the domain `Sender` interface. After loading
configuration and constructing the provider as `main.go` does, send a message
through the application service:

```go
err := emailService.Send(ctx, email.Message{
    To:      "recipient@example.com",
    Subject: "Welcome",
    HTML:    "<p>Welcome!</p>",
})
```

## Layer Responsibilities

| Layer | Responsibility |
| --- | --- |
| `domain/email` | Provider-independent email message and sender interface |
| `application` | Email validation and sending service |
| `infrastructure` | Resend SDK and Kafka consumer |
| `interfaces` | HTTP health endpoint |
| `config` | Environment configuration |
| `bootstrap` | Dependency initialization and wiring |
| `cmd` | Application entry point |
