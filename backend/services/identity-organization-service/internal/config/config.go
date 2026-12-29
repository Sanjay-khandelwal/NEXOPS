package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Kafka    KafkaConfig
}

func Load() (Config, error) {
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env file: %w", err)
	}

	server, err := loadServerConfig()
	if err != nil {
		return Config{}, err
	}
	database, err := loadDatabaseConfig()
	if err != nil {
		return Config{}, err
	}
	jwt, err := loadJWTConfig()
	if err != nil {
		return Config{}, err
	}
	kafka, err := loadKafkaConfig()
	if err != nil {
		return Config{}, err
	}

	return Config{
		Server:   server,
		Database: database,
		JWT:      jwt,
		Kafka:    kafka,
	}, nil
}

func configValue(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
