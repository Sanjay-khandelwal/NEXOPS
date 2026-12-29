package email

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/application"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
)

func NewProvider(cfg *config.EmailConfig) (application.EmailSender, error) {
	if cfg == nil {
		return nil, errors.New("email configuration is required")
	}

	switch strings.ToLower(strings.TrimSpace(cfg.Provider)) {
	case "console":
		return NewConsoleProvider(), nil
	case "resend":
		return NewResendProvider(cfg), nil
	default:
		return nil, fmt.Errorf("unsupported email provider %q", cfg.Provider)
	}
}
