package request

import "github.com/go-playground/validator/v10"

var requestValidator = validator.New()

type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	FullName string `json:"full_name" validate:"required,max=150"`
	Password string `json:"password" validate:"required,min=8"`
}

func (r RegisterRequest) Validate() error {
	return requestValidator.Struct(r)
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required"`
}

func (r LoginRequest) Validate() error {
	return requestValidator.Struct(r)
}
