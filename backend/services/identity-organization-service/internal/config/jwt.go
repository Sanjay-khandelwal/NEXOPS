package config

import (
	"fmt"
	"strings"
	"time"
)

type JWTConfig struct {
	Secret        string
	Issuer        string
	Expiry        time.Duration
	RefreshExpiry time.Duration
}

func loadJWTConfig() (JWTConfig, error) {
	secret := configValue(EnvJWTSecret, "")
	if len(secret) < 32 {
		return JWTConfig{}, fmt.Errorf("configure JWT: %s must be at least 32 bytes", EnvJWTSecret)
	}

	issuer := strings.TrimSpace(configValue(EnvJWTIssuer, DefaultJWTIssuer))
	if issuer == "" {
		return JWTConfig{}, fmt.Errorf("configure JWT: %s is required", EnvJWTIssuer)
	}

	expiry, err := time.ParseDuration(configValue(EnvJWTExpiry, DefaultJWTExpiry))
	if err != nil || expiry <= 0 {
		return JWTConfig{}, fmt.Errorf("configure JWT: %s must be a positive Go duration", EnvJWTExpiry)
	}
	refreshExpiry, err := time.ParseDuration(configValue(EnvJWTRefreshExpiry, DefaultJWTRefreshExpiry))
	if err != nil || refreshExpiry <= 0 {
		return JWTConfig{}, fmt.Errorf("configure JWT: %s must be a positive Go duration", EnvJWTRefreshExpiry)
	}

	return JWTConfig{Secret: secret, Issuer: issuer, Expiry: expiry, RefreshExpiry: refreshExpiry}, nil
}
