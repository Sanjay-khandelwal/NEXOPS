package emailverification

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

type TokenService struct{}

func NewTokenService() *TokenService {
	return &TokenService{}
}

func (*TokenService) Generate() (string, string, error) {
	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", "", err
	}

	token := base64.RawURLEncoding.EncodeToString(randomBytes)
	return token, hash(token), nil
}

func (*TokenService) Hash(token string) string {
	return hash(token)
}

func hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
