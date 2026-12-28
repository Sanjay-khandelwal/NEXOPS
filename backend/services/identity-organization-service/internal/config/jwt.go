package config

import (
	"fmt"
	"strings"
	"time"
)

type JWTConfig struct {
	Secret string
	Issuer string
	Expiry time.Duration
}

func loadJWTConfig(fileValues map[string]string) (JWTConfig, error) {
	secret := configValue(fileValues, EnvJWTSecret, "")
	if len(secret) < 32 {
		return JWTConfig{}, fmt.Errorf("configure JWT: %s must be at least 32 bytes", EnvJWTSecret)
	}

	issuer := strings.TrimSpace(configValue(fileValues, EnvJWTIssuer, DefaultJWTIssuer))
	if issuer == "" {
		return JWTConfig{}, fmt.Errorf("configure JWT: %s is required", EnvJWTIssuer)
	}

	expiry, err := time.ParseDuration(configValue(fileValues, EnvJWTExpiry, DefaultJWTExpiry))
	if err != nil || expiry <= 0 {
		return JWTConfig{}, fmt.Errorf("configure JWT: %s must be a positive Go duration", EnvJWTExpiry)
	}

	return JWTConfig{
		Secret: secret,
		Issuer: issuer,
		Expiry: expiry,
	}, nil
}
