package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	domainidentity "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/domain/identity"
)

type AccessTokenService interface {
	GenerateAccessToken(ctx context.Context, userID string) (string, error)
	ValidateAccessToken(ctx context.Context, token string) (*domainidentity.TokenClaims, error)
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	FindActive(ctx context.Context, tokenHash string, now time.Time) (string, error)
	Rotate(ctx context.Context, oldHash, userID, newHash string, now, expiresAt time.Time) error
	Revoke(ctx context.Context, tokenHash string, now time.Time) error
}

type TokenOperations interface {
	Issue(ctx context.Context, userID string) (*domainidentity.TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (*domainidentity.TokenPair, error)
	Revoke(ctx context.Context, refreshToken string) error
	ValidateAccessToken(ctx context.Context, token string) (*domainidentity.TokenClaims, error)
}

type TokenService struct {
	accessTokens  AccessTokenService
	refreshTokens RefreshTokenRepository
	accessExpiry  time.Duration
	refreshExpiry time.Duration
}

func NewTokenService(
	accessTokens AccessTokenService,
	refreshTokens RefreshTokenRepository,
	accessExpiry time.Duration,
	refreshExpiry time.Duration,
) (*TokenService, error) {
	if accessTokens == nil {
		return nil, errors.New("access token service is required")
	}
	if refreshTokens == nil {
		return nil, errors.New("refresh token repository is required")
	}
	if accessExpiry <= 0 || refreshExpiry <= 0 {
		return nil, errors.New("access and refresh token expiries must be positive")
	}

	return &TokenService{
		accessTokens:  accessTokens,
		refreshTokens: refreshTokens,
		accessExpiry:  accessExpiry,
		refreshExpiry: refreshExpiry,
	}, nil
}

func (s *TokenService) Issue(ctx context.Context, userID string) (*domainidentity.TokenPair, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, errors.New("user ID is required")
	}

	now := time.Now().UTC()
	accessToken, err := s.accessTokens.GenerateAccessToken(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}
	refreshToken, refreshHash, err := generateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	refreshExpiresAt := now.Add(s.refreshExpiry)
	if err := s.refreshTokens.Create(ctx, userID, refreshHash, refreshExpiresAt); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}

	return &domainidentity.TokenPair{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		AccessExpiresAt:  now.Add(s.accessExpiry),
		RefreshExpiresAt: refreshExpiresAt,
	}, nil
}

func (s *TokenService) Refresh(ctx context.Context, rawToken string) (*domainidentity.TokenPair, error) {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return nil, domainidentity.ErrInvalidRefreshToken
	}

	now := time.Now().UTC()
	oldHash := hashRefreshToken(rawToken)
	userID, err := s.refreshTokens.FindActive(ctx, oldHash, now)
	if err != nil {
		return nil, fmt.Errorf("find active refresh token: %w", err)
	}

	accessToken, err := s.accessTokens.GenerateAccessToken(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}
	newToken, newHash, err := generateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generate replacement refresh token: %w", err)
	}

	refreshExpiresAt := now.Add(s.refreshExpiry)
	if err := s.refreshTokens.Rotate(ctx, oldHash, userID, newHash, now, refreshExpiresAt); err != nil {
		return nil, fmt.Errorf("rotate refresh token: %w", err)
	}

	return &domainidentity.TokenPair{
		AccessToken:      accessToken,
		RefreshToken:     newToken,
		AccessExpiresAt:  now.Add(s.accessExpiry),
		RefreshExpiresAt: refreshExpiresAt,
	}, nil
}

func (s *TokenService) Revoke(ctx context.Context, rawToken string) error {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return domainidentity.ErrInvalidRefreshToken
	}
	if err := s.refreshTokens.Revoke(ctx, hashRefreshToken(rawToken), time.Now().UTC()); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

func (s *TokenService) ValidateAccessToken(ctx context.Context, token string) (*domainidentity.TokenClaims, error) {
	return s.accessTokens.ValidateAccessToken(ctx, token)
}

func generateRefreshToken() (string, string, error) {
	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", "", err
	}
	rawToken := base64.RawURLEncoding.EncodeToString(randomBytes)
	return rawToken, hashRefreshToken(rawToken), nil
}

func hashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

var _ TokenOperations = (*TokenService)(nil)
