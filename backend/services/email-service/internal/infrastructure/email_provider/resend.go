package email_provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"time"

	domainemail "github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/domain/email"
	resendSDK "github.com/resend/resend-go/v2"
)

type ResendSender struct {
	client *resendSDK.Client
	from   string
}

var _ domainemail.Sender = (*ResendSender)(nil)

func NewResendSender(apiKey, fromEmail, fromName string, timeout time.Duration) (*ResendSender, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("Resend API key is required")
	}
	from, err := mail.ParseAddress(fromEmail)
	if err != nil {
		return nil, fmt.Errorf("invalid Resend sender email: %w", err)
	}
	from.Name = fromName
	if timeout <= 0 {
		return nil, errors.New("email request timeout must be positive")
	}
	client := resendSDK.NewCustomClient(&http.Client{Timeout: timeout}, apiKey)
	return &ResendSender{client: client, from: from.String()}, nil
}

func (s *ResendSender) Send(ctx context.Context, message domainemail.Message) error {
	request, err := s.client.NewRequest(ctx, http.MethodPost, "/emails", &resendSDK.SendEmailRequest{
		From:    s.from,
		To:      []string{message.To},
		Subject: message.Subject,
		Html:    message.HTML,
	})
	if err != nil {
		return fmt.Errorf("create Resend request: %w", err)
	}
	if _, err := s.client.Perform(request, &resendSDK.SendEmailResponse{}); err != nil {
		return fmt.Errorf("send email with Resend: %w", err)
	}
	return nil
}
