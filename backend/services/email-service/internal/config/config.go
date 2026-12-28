package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Server ServerConfig
	Kafka  KafkaConfig
	Email  EmailConfig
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
	kafka, err := loadKafkaConfig(fileValues)
	if err != nil {
		return Config{}, err
	}
	email, err := loadEmailConfig(fileValues)
	if err != nil {
		return Config{}, err
	}

	return Config{Server: server, Kafka: kafka, Email: email}, nil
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

func configInt(fileValues map[string]string, key string, fallback, min, max int) (int, error) {
	value, err := strconv.Atoi(configValue(fileValues, key, strconv.Itoa(fallback)))
	if err != nil || value < min || (max > 0 && value > max) {
		if max > 0 {
			return 0, fmt.Errorf("%s must be between %d and %d", key, min, max)
		}
		return 0, fmt.Errorf("%s must be at least %d", key, min)
	}
	return value, nil
}

func configDuration(fileValues map[string]string, key string, fallback time.Duration) (time.Duration, error) {
	value, err := time.ParseDuration(configValue(fileValues, key, fallback.String()))
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive Go duration", key)
	}
	return value, nil
}
