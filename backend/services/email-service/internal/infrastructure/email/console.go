package email

import (
	"context"
	"log"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/application"
)

type ConsoleProvider struct{}

func NewConsoleProvider() *ConsoleProvider {
	return &ConsoleProvider{}
}

func (*ConsoleProvider) Send(_ context.Context, message application.EmailMessage) error {
	if message.VerificationURL != "" {
		log.Printf(
			"email dry-run: subject=%q verification_url=%s",
			message.Subject,
			message.VerificationURL,
		)
		return nil
	}

	log.Printf("email dry-run: would send subject=%q", message.Subject)
	return nil
}

var _ application.EmailSender = (*ConsoleProvider)(nil)
