package kafka

const (
    // User events
    TopicUserCreated = "identity.user.created"
    TopicUserUpdated = "identity.user.updated"
    TopicUserDeleted = "identity.user.deleted"

    // Email events
    TopicEmailVerificationRequested = "identity.email.verification"
    TopicPasswordResetRequested     = "identity.email.password-reset"
    TopicWelcomeEmailRequested      = "identity.email.welcome"

    // Authentication events
    TopicLoginSucceeded = "identity.auth.login-succeeded"
    TopicLoginFailed    = "identity.auth.login-failed"
    TopicPasswordChanged = "identity.auth.password-changed"

)
