package email

import (
	"context"
	"log"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/application"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	"github.com/resend/resend-go/v2"
)

type ResendProvider struct {
	client    *resend.Client
	fromEmail string
}

func NewResendProvider(email *config.EmailConfig) *ResendProvider {
	return &ResendProvider{
		client:    resend.NewClient(email.ResendAPIKey),
		fromEmail: email.ResendFromEmail,
	}
}

func (r *ResendProvider) Send(ctx context.Context, message application.EmailMessage) error {
	log.Printf("sending email through Resend: subject=%q", message.Subject)
	params := &resend.SendEmailRequest{
		From:    r.fromEmail,
		To:      []string{message.To},
		Subject: message.Subject,
		Html:    message.HTML,
	}
	_, err := r.client.Emails.SendWithContext(ctx, params)
	return err
}

var _ application.EmailSender = (*ResendProvider)(nil)
