package config

import "fmt"

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

func loadDatabaseConfig() (DatabaseConfig, error) {
	port, err := configPort(EnvDatabasePort, DefaultDatabasePort)
	if err != nil {
		return DatabaseConfig{}, fmt.Errorf("configure database: %w", err)
	}

	return DatabaseConfig{
		Host:     configValue(EnvDatabaseHost, DefaultDatabaseHost),
		Port:     port,
		User:     configValue(EnvDatabaseUser, DefaultDatabaseUser),
		Password: configValue(EnvDatabasePassword, ""),
		Name:     configValue(EnvDatabaseName, DefaultDatabaseName),
		SSLMode:  configValue(EnvDatabaseSSLMode, DefaultDatabaseSSLMode),
	}, nil
}
