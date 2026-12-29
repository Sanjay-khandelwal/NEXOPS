package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/application"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/domain"
)

type verificationRequested struct {
	Email             string    `json:"email"`
	FullName          string    `json:"full_name"`
	VerificationToken string    `json:"verification_token"`
	ExpiresAt         time.Time `json:"expires_at"`
}

type welcomeRequested struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

func VerificationHandler(service *application.EmailIdentityService) ConsumerFunc {
	return func(ctx context.Context, payload []byte) error {
		var event verificationRequested
		if err := json.Unmarshal(payload, &event); err != nil {
			return fmt.Errorf("decode email verification event: %w", err)
		}

		return service.SendVerification(ctx, domain.VerificationEmail{
			Email:             event.Email,
			FullName:          event.FullName,
			VerificationToken: event.VerificationToken,
			ExpiresAt:         event.ExpiresAt,
		})
	}
}

func WelcomeHandler(service *application.EmailIdentityService) ConsumerFunc {
	return func(ctx context.Context, payload []byte) error {
		var event welcomeRequested
		if err := json.Unmarshal(payload, &event); err != nil {
			return fmt.Errorf("decode welcome email event: %w", err)
		}

		return service.SendWelcome(ctx, domain.WelcomeEmail{
			Email:    event.Email,
			FullName: event.FullName,
		})
	}
}
