package config

import (
	"fmt"
)

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

func loadDatabaseConfig(fileValues map[string]string) (DatabaseConfig, error) {
	port, err := configPort(fileValues, EnvDatabasePort, DefaultDatabasePort)
	if err != nil {
		return DatabaseConfig{}, fmt.Errorf("configure database: %w", err)
	}

	return DatabaseConfig{
		Host:     configValue(fileValues, EnvDatabaseHost, DefaultDatabaseHost),
		Port:     port,
		User:     configValue(fileValues, EnvDatabaseUser, DefaultDatabaseUser),
		Password: configValue(fileValues, EnvDatabasePassword, ""),
		Name:     configValue(fileValues, EnvDatabaseName, DefaultDatabaseName),
		SSLMode:  configValue(fileValues, EnvDatabaseSSLMode, DefaultDatabaseSSLMode),
	}, nil
}
