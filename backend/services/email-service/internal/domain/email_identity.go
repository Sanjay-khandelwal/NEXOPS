package domain

import "time"

type VerificationEmail struct {
	Email             string
	FullName          string
	VerificationToken string
	ExpiresAt         time.Time
}

type WelcomeEmail struct {
	Email    string
	FullName string
}
