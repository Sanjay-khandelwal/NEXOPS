package application

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/domain"
)

type EmailIdentityService struct {
	sender           EmailSender
	templates        EmailTemplateRenderer
	verificationBase *url.URL
}

const (
	VerificationEmailSubject = "Verify your email address"
	WelcomeEmailSubject      = "Welcome to NexOps"
)

func NewEmailIdentityService(sender EmailSender, templates EmailTemplateRenderer, verificationURL string) (*EmailIdentityService, error) {
	if sender == nil {
		return nil, errors.New("email sender is required")
	}
	if templates == nil {
		return nil, errors.New("email template renderer is required")
	}

	baseURL, err := url.Parse(strings.TrimSpace(verificationURL))
	if err != nil || !baseURL.IsAbs() || baseURL.Host == "" ||
		(baseURL.Scheme != "http" && baseURL.Scheme != "https") {
		return nil, errors.New("email verification URL must be an absolute HTTP or HTTPS URL")
	}

	return &EmailIdentityService{
		sender:           sender,
		templates:        templates,
		verificationBase: baseURL,
	}, nil
}

func (s *EmailIdentityService) SendVerification(ctx context.Context, request domain.VerificationEmail) error {
	recipient := strings.TrimSpace(request.Email)
	if err := validateEmailAddress(recipient); err != nil {
		return err
	}
	if request.VerificationToken == "" {
		return errors.New("email verification token is required")
	}
	remaining := time.Until(request.ExpiresAt)
	if request.ExpiresAt.IsZero() || remaining <= 0 {
		return errors.New("email verification token is expired")
	}

	verificationURL := *s.verificationBase
	query := verificationURL.Query()
	query.Set("token", request.VerificationToken)
	verificationURL.RawQuery = query.Encode()

	body, err := s.templates.RenderVerification(VerificationTemplateData{
		VerificationURL: verificationURL.String(),
		ExpiryMinutes:   int(math.Ceil(remaining.Minutes())),
		FullName:        nameOrThere(request.FullName),
	})
	if err != nil {
		return fmt.Errorf("render email verification template: %w", err)
	}
	if err := s.sender.Send(ctx, EmailMessage{
		To:              recipient,
		Subject:         VerificationEmailSubject,
		HTML:            body,
		VerificationURL: verificationURL.String(),
	}); err != nil {
		return fmt.Errorf("send email verification message: %w", err)
	}
	return nil
}

func (s *EmailIdentityService) SendWelcome(ctx context.Context, request domain.WelcomeEmail) error {
	recipient := strings.TrimSpace(request.Email)
	if err := validateEmailAddress(recipient); err != nil {
		return err
	}

	body, err := s.templates.RenderWelcome(WelcomeTemplateData{FullName: nameOrThere(request.FullName)})
	if err != nil {
		return fmt.Errorf("render welcome email template: %w", err)
	}
	if err := s.sender.Send(ctx, EmailMessage{
		To:      recipient,
		Subject: WelcomeEmailSubject,
		HTML:    body,
	}); err != nil {
		return fmt.Errorf("send welcome email: %w", err)
	}
	return nil
}

func nameOrThere(name string) string {
	if name = strings.TrimSpace(name); name != "" {
		return name
	}
	return "there"
}

func validateEmailAddress(address string) error {
	address = strings.TrimSpace(address)
	parsed, err := mail.ParseAddress(address)
	if err != nil || parsed.Address != address {
		return errors.New("valid email address is required")
	}
	return nil
}

type EmailSender interface {
	Send(ctx context.Context, message EmailMessage) error
}

type EmailMessage struct {
	To              string
	Subject         string
	HTML            string
	VerificationURL string
}

type EmailTemplateRenderer interface {
	RenderVerification(VerificationTemplateData) (string, error)
	RenderWelcome(WelcomeTemplateData) (string, error)
}

type VerificationTemplateData struct {
	VerificationURL string
	ExpiryMinutes   int
	FullName        string
}

type WelcomeTemplateData struct {
	FullName string
}
