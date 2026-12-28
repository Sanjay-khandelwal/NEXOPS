package email_provider

import (
	"fmt"
	"strings"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/domain/email"
)

func NewSender(cfg config.EmailConfig) (email.Sender, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Provider)) {
	case "resend":
		return NewResendSender(cfg.ResendAPIKey, cfg.ResendFromEmail, cfg.ResendFromName, cfg.RequestTimeout)
	default:
		return nil, fmt.Errorf("unsupported email provider %q", cfg.Provider)
	}
}
