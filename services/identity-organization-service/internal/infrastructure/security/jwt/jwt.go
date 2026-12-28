package security

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	appidentity "github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/application/identity"
	domainidentity "github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/domain/identity"
	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

type JWTService struct {
	secret []byte
	issuer string
	expiry time.Duration
}

type jwtClaims struct {
	jwt.RegisteredClaims
}

func NewJWTService(secret string, issuer string, expiry time.Duration) (*JWTService, error) {

	if len(secret) < 32 {
		return nil, errors.New("JWT secret must be at least 32 bytes")
	}

	if strings.TrimSpace(issuer) == "" {
		return nil, errors.New("JWT issuer is required")
	}

	if expiry <= 0 {
		return nil, errors.New("JWT expiry must be positive")
	}

	return &JWTService{
		secret: []byte(secret),
		issuer: issuer,
		expiry: expiry,
	}, nil
}

func (s *JWTService) GenerateAccessToken(ctx context.Context, userID string) (string, error) {

	if strings.TrimSpace(userID) == "" {
		return "", errors.New("user ID is required")
	}
	now := time.Now()
	claims := jwtClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			Issuer:    s.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.expiry)),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	signedToken, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}

	return signedToken, nil
}

func (s *JWTService) ValidateAccessToken(ctx context.Context, tokenString string) (*domainidentity.TokenClaims, error) {

	if strings.TrimSpace(tokenString) == "" {
		return nil, ErrInvalidToken
	}

	claims := &jwtClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, ErrInvalidToken
			}

			return s.secret, nil
		},
		jwt.WithValidMethods([]string{
			jwt.SigningMethodHS256.Alg(),
		}),
		jwt.WithIssuer(s.issuer),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}

		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	if token == nil || !token.Valid {
		return nil, ErrInvalidToken
	}

	if claims.Subject == "" {
		return nil, ErrInvalidToken
	}

	if claims.IssuedAt == nil {
		return nil, ErrInvalidToken
	}

	return &domainidentity.TokenClaims{
		UserID:    claims.Subject,
		Issuer:    claims.Issuer,
		ExpiresAt: claims.ExpiresAt.Unix(),
	}, nil
}

// Compile-time interface implementation check.
var _ appidentity.TokenService = (*JWTService)(nil)
