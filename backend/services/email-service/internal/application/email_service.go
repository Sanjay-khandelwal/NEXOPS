package application

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/domain/email"
)

type EmailService struct {
	sender email.Sender
}

func NewEmailService(sender email.Sender) (*EmailService, error) {
	if sender == nil {
		return nil, errors.New("email sender is required")
	}
	return &EmailService{sender: sender}, nil
}

func (s *EmailService) Send(ctx context.Context, message email.Message) error {
	message.To = strings.TrimSpace(message.To)
	message.Subject = strings.TrimSpace(message.Subject)
	if message.To == "" {
		return errors.New("email recipient is required")
	}
	if _, err := mail.ParseAddress(message.To); err != nil {
		return fmt.Errorf("invalid email recipient: %w", err)
	}
	if message.Subject == "" {
		return errors.New("email subject is required")
	}
	if strings.TrimSpace(message.HTML) == "" {
		return errors.New("email HTML body is required")
	}
	if err := s.sender.Send(ctx, message); err != nil {
		return fmt.Errorf("send email: %w", err)
	}
	return nil
}
