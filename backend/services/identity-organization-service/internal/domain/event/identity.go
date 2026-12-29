package event

import "time"

type EmailVerificationRequested struct {
	UserID            string    `json:"user_id"`
	Email             string    `json:"email"`
	FullName          string    `json:"full_name"`
	VerificationToken string    `json:"verification_token"`
	ExpiresAt         time.Time `json:"expires_at"`
}

type WelcomeEmailRequested struct {
	UserID     string    `json:"user_id"`
	Email      string    `json:"email"`
	FullName   string    `json:"full_name"`
	VerifiedAt time.Time `json:"verified_at"`
}
