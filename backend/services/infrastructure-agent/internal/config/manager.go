package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultManagerAddr          = ":8086"
	defaultEnrollmentTokenTTL   = 10 * time.Minute
	defaultAgentHeartbeatWindow = 2 * time.Minute
)

type ManagerConfig struct {
	Address            string
	DatabaseURL        string
	IdentityServiceURL string
	EnrollmentTTL      time.Duration
	HeartbeatTimeout   time.Duration
}

func LoadManager() (ManagerConfig, error) {
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return ManagerConfig{}, fmt.Errorf("load .env file: %w", err)
	}

	cfg := ManagerConfig{
		Address:            envOrDefault("SERVER_ADDR", defaultManagerAddr),
		DatabaseURL:        strings.TrimSpace(os.Getenv("DATABASE_URL")),
		IdentityServiceURL: envOrDefault("IDENTITY_SERVICE_URL", "http://identity-organization-service:8080"),
		EnrollmentTTL:      defaultEnrollmentTokenTTL,
		HeartbeatTimeout:   defaultAgentHeartbeatWindow,
	}
	if cfg.DatabaseURL == "" {
		return ManagerConfig{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.IdentityServiceURL == "" {
		return ManagerConfig{}, fmt.Errorf("IDENTITY_SERVICE_URL is required")
	}
	if value := strings.TrimSpace(os.Getenv("ENROLLMENT_TOKEN_TTL")); value != "" {
		duration, err := time.ParseDuration(value)
		if err != nil || duration <= 0 {
			return ManagerConfig{}, fmt.Errorf("ENROLLMENT_TOKEN_TTL must be a positive Go duration")
		}
		cfg.EnrollmentTTL = duration
	}
	if value := strings.TrimSpace(os.Getenv("AGENT_HEARTBEAT_WINDOW")); value != "" {
		duration, err := time.ParseDuration(value)
		if err != nil || duration <= 0 {
			return ManagerConfig{}, fmt.Errorf("AGENT_HEARTBEAT_WINDOW must be a positive Go duration")
		}
		cfg.HeartbeatTimeout = duration
	}
	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
