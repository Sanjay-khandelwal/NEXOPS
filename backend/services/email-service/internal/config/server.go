package config

import "fmt"

type ServerConfig struct {
	Environment string
	Port        int
}

func loadServerConfig(fileValues map[string]string) (ServerConfig, error) {
	port, err := configInt(fileValues, envAppPort, defaultAppPort, 1, 65535)
	if err != nil {
		return ServerConfig{}, fmt.Errorf("configure server: %w", err)
	}
	return ServerConfig{
		Environment: configValue(fileValues, envAppEnvironment, defaultAppEnvironment),
		Port:        port,
	}, nil
}
