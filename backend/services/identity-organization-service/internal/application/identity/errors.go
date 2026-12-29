package identity

import "errors"

var ErrInvalidCredentials = errors.New("invalid email or password")

var ErrInvalidRegistration = errors.New("invalid registration details")

var ErrEmailNotVerified = errors.New("email address is not verified")
