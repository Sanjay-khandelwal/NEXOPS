package kafka

const (
	TopicEmailVerificationRequested = "identity.email.verification"
	TopicPasswordResetRequested     = "identity.email.password-reset"
	TopicWelcomeEmailRequested      = "identity.email.welcome"
)

func GetTopics() []string {
	return []string{
		TopicEmailVerificationRequested,
		TopicPasswordResetRequested,
		TopicWelcomeEmailRequested,
	}
}
