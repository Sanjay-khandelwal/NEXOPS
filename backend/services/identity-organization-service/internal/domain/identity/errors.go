package identity

import "errors"

var ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
