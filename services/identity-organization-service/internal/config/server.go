package config

import (
	"fmt"
	"strconv"
)

type ServerConfig struct {
	Port int
}

func loadServerConfig(fileValues map[string]string) (ServerConfig, error) {
	port, err := configPort(fileValues, EnvServerPort, DefaultServerPort)
	if err != nil {
		return ServerConfig{}, fmt.Errorf("configure server: %w", err)
	}
	return ServerConfig{Port: port}, nil
}

func configPort(fileValues map[string]string, key string, fallback int) (int, error) {
	value := configValue(fileValues, key, strconv.Itoa(fallback))
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("%s must be a port between 1 and 65535", key)
	}
	return port, nil
}
