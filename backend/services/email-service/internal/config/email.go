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

func loadEmailConfig(fileValues map[string]string) (EmailConfig, error) {
	timeout, err := configDuration(fileValues, envEmailRequestTimeout, defaultEmailRequestTimeout)
	if err != nil {
		return EmailConfig{}, fmt.Errorf("configure email: %w", err)
	}
	provider := strings.ToLower(strings.TrimSpace(configValue(fileValues, envEmailProvider, defaultEmailProvider)))

	return EmailConfig{
		Provider:        provider,
		ResendAPIKey:    configValue(fileValues, envResendAPIKey, ""),
		ResendFromEmail: configValue(fileValues, envResendFromEmail, ""),
		ResendFromName:  configValue(fileValues, envResendFromName, defaultResendFromName),
		VerificationURL: configValue(fileValues, envEmailVerificationURL, ""),
		RequestTimeout:  timeout,
	}, nil
}
