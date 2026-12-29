package config

import "time"

const (
	envAppEnvironment            = "APP_ENV"
	envAppPort                   = "APP_PORT"
	envResendAPIKey              = "RESEND_API_KEY"
	envResendFromEmail           = "RESEND_FROM_EMAIL"
	envResendFromName            = "RESEND_FROM_NAME"
	envEmailProvider             = "EMAIL_PROVIDER"
	envKafkaBrokers              = "KAFKA_BROKERS"
	envKafkaConsumerGroup        = "KAFKA_CONSUMER_GROUP"
	envKafkaConsumerMaxRetries   = "KAFKA_CONSUMER_MAX_RETRIES"
	envKafkaConsumerRetryBackoff = "KAFKA_CONSUMER_RETRY_BACKOFF"
	envEmailVerificationURL      = "EMAIL_VERIFICATION_URL"
	envEmailRequestTimeout       = "EMAIL_REQUEST_TIMEOUT"

	//posgress
	EnvDatabaseHost     = "DB_HOST"
	EnvDatabasePort     = "DB_PORT"
	EnvDatabaseUser     = "DB_USER"
	EnvDatabasePassword = "DB_PASSWORD"
	EnvDatabaseName     = "DB_NAME"
	EnvDatabaseSSLMode  = "DB_SSLMODE"
)

const (
	defaultAppEnvironment            = "development"
	defaultAppPort                   = 8083
	defaultEmailProvider             = "console"
	defaultResendFromName            = "NexOps"
	defaultKafkaBrokers              = "localhost:9092"
	defaultKafkaConsumerGroup        = "email-service"
	defaultKafkaConsumerMaxRetries   = 3
	defaultKafkaConsumerRetryBackoff = 5 * time.Second
	defaultEmailRequestTimeout       = 10 * time.Second

	//posgress
	DefaultDatabaseHost    = "localhost"
	DefaultDatabasePort    = 5432
	DefaultDatabaseUser    = "postgres"
	DefaultDatabaseName    = "identity_organization"
	DefaultDatabaseSSLMode = "disable"
)
