
package security

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type BcryptPasswordHasher struct {
	cost int
}
func NewBcryptPasswordHasher() *BcryptPasswordHasher {
	return &BcryptPasswordHasher{
		cost: bcrypt.DefaultCost,
	}
}
func (b *BcryptPasswordHasher) Hash(password string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}

	if len(password) > 72 {
		return "", errors.New("password exceeds bcrypt's 72-byte limit")
	}
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		b.cost,
	)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

func (b *BcryptPasswordHasher) Verify(password, hash string) (bool, error) {
	if password == "" || hash == "" {
		return false, errors.New("password and hash are required")
	}

	if len(password) > 72 {
		return false, errors.New("password exceeds bcrypt's 72-byte limit")
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(hash),
		[]byte(password),
	)

	if err == nil {
		return true, nil
	}

	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}

	return false, fmt.Errorf("verify password: %w", err)
}

