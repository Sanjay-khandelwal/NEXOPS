package config

import "time"

const (
	envAppEnvironment              = "APP_ENV"
	envAppPort                     = "APP_PORT"
	envResendAPIKey                = "RESEND_API_KEY"
	envResendFromEmail             = "RESEND_FROM_EMAIL"
	envResendFromName              = "RESEND_FROM_NAME"
	envEmailProvider               = "EMAIL_PROVIDER"
	envKafkaBrokers                = "KAFKA_BROKERS"
	envKafkaConsumerGroup          = "KAFKA_CONSUMER_GROUP"
	envKafkaEmailVerificationTopic = "KAFKA_EMAIL_VERIFICATION_TOPIC"
	envKafkaConsumerMaxRetries     = "KAFKA_CONSUMER_MAX_RETRIES"
	envKafkaConsumerRetryBackoff   = "KAFKA_CONSUMER_RETRY_BACKOFF"
	envEmailVerificationURL        = "EMAIL_VERIFICATION_URL"
	envEmailRequestTimeout         = "EMAIL_REQUEST_TIMEOUT"
)

const (
	defaultAppEnvironment              = "development"
	defaultAppPort                     = 8083
	defaultEmailProvider               = "resend"
	defaultResendFromName              = "NexOps"
	defaultKafkaBrokers                = "localhost:9092"
	defaultKafkaConsumerGroup          = "email-service"
	defaultKafkaEmailVerificationTopic = "identity.email.verification"
	defaultKafkaConsumerMaxRetries     = 3
	defaultKafkaConsumerRetryBackoff   = 5 * time.Second
	defaultEmailRequestTimeout         = 10 * time.Second
)
