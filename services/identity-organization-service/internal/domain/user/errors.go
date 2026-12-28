package user

import "errors"

var (
	ErrNotFound                      = errors.New("user not found")
	ErrEmailAlreadyExists            = errors.New("email already exists")
	ErrInvalidEmailVerificationToken = errors.New("invalid or expired email verification token")
)
