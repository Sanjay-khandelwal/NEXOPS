package request

import "github.com/go-playground/validator/v10"

var requestValidator = validator.New()

type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	FullName string `json:"full_name" validate:"required,max=150"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,max=72"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required,min=32,max=256"`
}

type VerifyEmailRequest struct {
	Token string `json:"token" validate:"required,min=32,max=256"`
}
