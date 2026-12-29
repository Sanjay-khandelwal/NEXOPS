package config

import "fmt"

type PostgresConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

func loadPosgressConfig() (PostgresConfig, error) {
	port, err := configPort(EnvDatabasePort, DefaultDatabasePort)
	if err != nil {
		return PostgresConfig{}, fmt.Errorf("configure database: %w", err)
	}

	return PostgresConfig{
		Host:     configValue(EnvDatabaseHost, DefaultDatabaseHost),
		Port:     port,
		User:     configValue(EnvDatabaseUser, DefaultDatabaseUser),
		Password: configValue(EnvDatabasePassword, ""),
		Name:     configValue(EnvDatabaseName, DefaultDatabaseName),
		SSLMode:  configValue(EnvDatabaseSSLMode, DefaultDatabaseSSLMode),
	}, nil
}
