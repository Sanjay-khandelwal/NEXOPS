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
)

const (
	DefaultServerPort      = 8080
	DefaultGinMode         = "release"
	DefaultDatabaseHost    = "localhost"
	DefaultDatabasePort    = 5432
	DefaultDatabaseUser    = "postgres"
	DefaultDatabaseName    = "identity_organization"
	DefaultDatabaseSSLMode = "disable"
)
