package config

import (
	"errors"
	"os"
	"strings"
	"time"
)

const (
	defaultListenAddress     = ":8085"
	defaultAgentStateDir     = "/var/lib/docker-agent"
	defaultHeartbeatInterval = 60 * time.Second
)

var (
	ErrEnrollmentTokenFileRequired = errors.New("AGENT_ENROLLMENT_TOKEN_FILE is required when AGENT_MANAGER_URL is set")
	ErrInvalidHeartbeatInterval    = errors.New("AGENT_HEARTBEAT_INTERVAL must be a positive Go duration")
)

type Config struct {
	ListenAddress       string
	ManagerURL          string
	EnrollmentTokenFile string
	StateDirectory      string
	HeartbeatInterval   time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		ListenAddress:       envOrDefault("AGENT_LISTEN_ADDR", defaultListenAddress),
		ManagerURL:          strings.TrimRight(strings.TrimSpace(os.Getenv("AGENT_MANAGER_URL")), "/"),
		EnrollmentTokenFile: strings.TrimSpace(os.Getenv("AGENT_ENROLLMENT_TOKEN_FILE")),
		StateDirectory:      envOrDefault("AGENT_STATE_DIR", defaultAgentStateDir),
		HeartbeatInterval:   defaultHeartbeatInterval,
	}
	if cfg.ManagerURL != "" && cfg.EnrollmentTokenFile == "" {
		return Config{}, ErrEnrollmentTokenFileRequired
	}
	if value := strings.TrimSpace(os.Getenv("AGENT_HEARTBEAT_INTERVAL")); value != "" {
		interval, err := time.ParseDuration(value)
		if err != nil || interval <= 0 {
			return Config{}, ErrInvalidHeartbeatInterval
		}
		cfg.HeartbeatInterval = interval
	}
	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
