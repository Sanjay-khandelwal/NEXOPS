package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Kafka    KafkaConfig
}

func Load() (Config, error) {
	fileValues, err := readDotEnv(".env")
	if err != nil {
		return Config{}, err
	}

	server, err := loadServerConfig(fileValues)
	if err != nil {
		return Config{}, err
	}

	database, err := loadDatabaseConfig(fileValues)
	if err != nil {
		return Config{}, err
	}

	jwt, err := loadJWTConfig(fileValues)
	if err != nil {
		return Config{}, err
	}

	kafka, err := loadKafkaConfig(fileValues)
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

func readDotEnv(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open config file: %w", err)
	}
	defer file.Close()

	values := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !found || key == "" {
			return nil, fmt.Errorf("invalid config entry on line %d", lineNumber)
		}

		value = strings.TrimSpace(value)
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') ||
			(value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		values[key] = value
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	return values, nil
}

func configValue(fileValues map[string]string, key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	if value, ok := fileValues[key]; ok {
		return value
	}
	return fallback
}
