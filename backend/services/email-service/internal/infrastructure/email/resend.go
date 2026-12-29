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

func (r *ResendProvider) Send(ctx context.Context, to, subject, html string) error {
	log.Printf("sending email: subject=%q", subject)
	params := &resend.SendEmailRequest{
		From:    r.fromEmail,
		To:      []string{to},
		Subject: subject,
		Html:    html,
	}
	_, err := r.client.Emails.SendWithContext(ctx, params)
	return err
}

var _ application.EmailSender = (*ResendProvider)(nil)
