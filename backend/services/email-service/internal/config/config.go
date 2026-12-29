package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Kafka    KafkaConfig
	Email    EmailConfig
	Postgres PostgresConfig
}

func Load() (Config, error) {
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env file: %w", err)
	}

	server, err := loadServerConfig()
	if err != nil {
		return Config{}, err
	}
	kafka, err := loadKafkaConfig()
	if err != nil {
		return Config{}, err
	}
	email, err := loadEmailConfig()
	if err != nil {
		return Config{}, err
	}
	postgres, err := loadPosgressConfig()
	if err != nil {
		return Config{}, err
	}
	return Config{Server: server, Kafka: kafka, Email: email, Postgres: postgres}, nil
}

func configValue(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func configInt(key string, fallback, min, max int) (int, error) {
	value, err := strconv.Atoi(configValue(key, strconv.Itoa(fallback)))
	if err != nil || value < min || (max > 0 && value > max) {
		if max > 0 {
			return 0, fmt.Errorf("%s must be between %d and %d", key, min, max)
		}
		return 0, fmt.Errorf("%s must be at least %d", key, min)
	}
	return value, nil
}

func configDuration(key string, fallback time.Duration) (time.Duration, error) {
	value, err := time.ParseDuration(configValue(key, fallback.String()))
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive Go duration", key)
	}
	return value, nil
}
func configPort(key string, fallback int) (int, error) {
	port, err := strconv.Atoi(configValue(key, strconv.Itoa(fallback)))
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("%s must be a port between 1 and 65535", key)
	}
	return port, nil
}
