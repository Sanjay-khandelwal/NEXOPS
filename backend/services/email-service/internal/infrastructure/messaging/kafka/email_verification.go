package kafka

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/domain/email"
)

type emailVerificationRequested struct {
	Email             string    `json:"email"`
	FullName          string    `json:"full_name"`
	VerificationToken string    `json:"verification_token"`
	ExpiresAt         time.Time `json:"expires_at"`
}

func (c *Consumer) deliverEmailVerification(ctx context.Context, payload []byte) error {
	event, err := decodeEmailVerification(payload)
	if err != nil {
		return err
	}

	verifyLink := c.verificationLink(event.VerificationToken)
	if c.options.ConsoleOnly {
		log.Printf("development-only email verification link (contains a one-time token): %s", verifyLink)
	}
	name := strings.TrimSpace(event.FullName)
	if name == "" {
		name = "there"
	}
	var body bytes.Buffer
	if err := c.template.Execute(&body, struct {
		Name      string
		URL       string
		ExpiresAt string
	}{
		Name:      name,
		URL:       verifyLink,
		ExpiresAt: event.ExpiresAt.UTC().Format(time.RFC1123),
	}); err != nil {
		return fmt.Errorf("render email-verification message: %w", err)
	}

	if err := c.emailService.Send(ctx, email.Message{
		To:      event.Email,
		Subject: "Verify your email address",
		HTML:    body.String(),
	}); err != nil {
		return fmt.Errorf("send identity email-verification message: %w", err)
	}
	return nil
}

func decodeEmailVerification(payload []byte) (emailVerificationRequested, error) {
	var event emailVerificationRequested
	if err := json.Unmarshal(payload, &event); err != nil {
		return emailVerificationRequested{}, fmt.Errorf("decode identity email-verification event: %w", err)
	}
	if strings.TrimSpace(event.Email) == "" || event.VerificationToken == "" || event.ExpiresAt.IsZero() {
		return emailVerificationRequested{}, errors.New("identity email-verification event is missing required fields")
	}
	return event, nil
}

func (c *Consumer) verificationLink(token string) string {
	verifyURL := *c.verificationURL
	query := verifyURL.Query()
	query.Set("token", token)
	verifyURL.RawQuery = query.Encode()
	return verifyURL.String()
}
