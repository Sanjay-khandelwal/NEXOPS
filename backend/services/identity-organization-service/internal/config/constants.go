package config

const (
	EnvServerPort       = "SERVER"
	EnvGinMode          = "GIN_MODE"
	EnvDatabaseHost     = "DB_HOST"
	EnvDatabasePort     = "DB_PORT"
	EnvDatabaseUser     = "DB_USER"
	EnvDatabasePassword = "DB_PASSWORD"
	EnvDatabaseName     = "DB_NAME"
	EnvDatabaseSSLMode  = "DB_SSLMODE"
	EnvJWTSecret        = "JWT_SECRET"
	EnvJWTIssuer        = "JWT_ISSUER"
	EnvJWTExpiry        = "JWT_EXPIRY"
	EnvJWTRefreshExpiry = "JWT_REFRESH_EXPIRY"
	EnvKafkaBrokers     = "KAFKA_BROKERS"
)

const (
	DefaultServerPort       = 8080
	DefaultGinMode          = "release"
	DefaultDatabaseHost     = "localhost"
	DefaultDatabasePort     = 5432
	DefaultDatabaseUser     = "postgres"
	DefaultDatabaseName     = "identity_organization"
	DefaultDatabaseSSLMode  = "disable"
	DefaultJWTIssuer        = "identity-organization-service"
	DefaultJWTExpiry        = "15m"
	DefaultJWTRefreshExpiry = "720h"
	DefaultKafkaBrokers     = "localhost:9092"
)
