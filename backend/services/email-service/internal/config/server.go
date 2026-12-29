package config

import "fmt"

type ServerConfig struct {
	Environment string
	Port        int
}

func loadServerConfig() (ServerConfig, error) {
	port, err := configInt(envAppPort, defaultAppPort, 1, 65535)
	if err != nil {
		return ServerConfig{}, fmt.Errorf("configure server: %w", err)
	}
	return ServerConfig{
		Environment: configValue(envAppEnvironment, defaultAppEnvironment),
		Port:        port,
	}, nil
}
