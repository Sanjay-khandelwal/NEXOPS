package config

import (
	"fmt"
	"strconv"
)

type ServerConfig struct {
	Port int
	Mode string
}

func loadServerConfig() (ServerConfig, error) {
	port, err := configPort(EnvServerPort, DefaultServerPort)
	if err != nil {
		return ServerConfig{}, fmt.Errorf("configure server: %w", err)
	}

	mode := configValue(EnvGinMode, DefaultGinMode)
	switch mode {
	case "debug", "release", "test":
	default:
		return ServerConfig{}, fmt.Errorf("configure server: %s must be debug, release, or test", EnvGinMode)
	}

	return ServerConfig{Port: port, Mode: mode}, nil
}

func configPort(key string, fallback int) (int, error) {
	port, err := strconv.Atoi(configValue(key, strconv.Itoa(fallback)))
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("%s must be a port between 1 and 65535", key)
	}
	return port, nil
}
