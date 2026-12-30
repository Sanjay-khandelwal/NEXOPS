package security

import (
	"context"
	"errors"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidUserToken = errors.New("invalid user access token")

type userClaims struct {
	jwt.RegisteredClaims
	TokenUse string `json:"token_use"`
}

type UserJWTAuthenticator struct {
	secret []byte
	issuer string
}

func NewUserJWTAuthenticator(secret, issuer string) *UserJWTAuthenticator {
	return &UserJWTAuthenticator{secret: []byte(secret), issuer: issuer}
}

func (a *UserJWTAuthenticator) Authenticate(ctx context.Context, tokenString string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	claims := &userClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, ErrInvalidUserToken
			}
			return a.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(a.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil || token == nil || !token.Valid || strings.TrimSpace(claims.Subject) == "" || claims.TokenUse != "access" {
		return "", ErrInvalidUserToken
	}
	return claims.Subject, nil
}
