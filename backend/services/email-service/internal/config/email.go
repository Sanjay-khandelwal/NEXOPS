package config

import (
	"fmt"
	"strings"
	"time"
)

type EmailConfig struct {
	Provider        string
	ResendAPIKey    string
	ResendFromEmail string
	ResendFromName  string
	VerificationURL string
	RequestTimeout  time.Duration
}

func loadEmailConfig() (EmailConfig, error) {
	timeout, err := configDuration(envEmailRequestTimeout, defaultEmailRequestTimeout)
	if err != nil {
		return EmailConfig{}, fmt.Errorf("configure email: %w", err)
	}
	provider := strings.ToLower(strings.TrimSpace(configValue(envEmailProvider, defaultEmailProvider)))

	return EmailConfig{
		Provider:        provider,
		ResendAPIKey:    configValue(envResendAPIKey, ""),
		ResendFromEmail: configValue(envResendFromEmail, ""),
		ResendFromName:  configValue(envResendFromName, defaultResendFromName),
		VerificationURL: configValue(envEmailVerificationURL, ""),
		RequestTimeout:  timeout,
	}, nil
}
