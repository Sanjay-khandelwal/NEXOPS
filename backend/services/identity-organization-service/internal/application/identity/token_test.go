package identity

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	domainidentity "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/domain/identity"
)

func TestTokenServiceRotatesRefreshTokensAndRejectsReplay(t *testing.T) {
	ctx := context.Background()
	refreshRepository := &memoryRefreshTokenRepository{
		records: make(map[string]memoryRefreshToken),
	}
	service, err := NewTokenService(
		&testAccessTokenService{},
		refreshRepository,
		15*time.Minute,
		24*time.Hour,
	)
	if err != nil {
		t.Fatalf("NewTokenService() error = %v", err)
	}

	initial, err := service.Issue(ctx, "user-123")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	initialHash := hashRefreshToken(initial.RefreshToken)
	if _, exists := refreshRepository.records[initialHash]; !exists {
		t.Fatal("refresh token hash was not stored")
	}
	if _, exists := refreshRepository.records[initial.RefreshToken]; exists {
		t.Fatal("raw refresh token was stored")
	}

	rotated, err := service.Refresh(ctx, initial.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}
	if rotated.RefreshToken == initial.RefreshToken {
		t.Fatal("refresh token did not rotate")
	}
	if !refreshRepository.records[initialHash].revoked {
		t.Fatal("previous refresh token was not revoked")
	}

	_, err = service.Refresh(ctx, initial.RefreshToken)
	if !errors.Is(err, domainidentity.ErrInvalidRefreshToken) {
		t.Fatalf("replayed refresh token error = %v, want invalid refresh token", err)
	}
}

type testAccessTokenService struct {
	next int
}

func (s *testAccessTokenService) GenerateAccessToken(_ context.Context, userID string) (string, error) {
	s.next++
	return fmt.Sprintf("access-%s-%d", userID, s.next), nil
}

func (*testAccessTokenService) ValidateAccessToken(context.Context, string) (*domainidentity.TokenClaims, error) {
	return nil, errors.New("not used in this test")
}

type memoryRefreshToken struct {
	userID    string
	expiresAt time.Time
	revoked   bool
}

type memoryRefreshTokenRepository struct {
	records map[string]memoryRefreshToken
}

func (r *memoryRefreshTokenRepository) Create(_ context.Context, userID, tokenHash string, expiresAt time.Time) error {
	r.records[tokenHash] = memoryRefreshToken{userID: userID, expiresAt: expiresAt}
	return nil
}

func (r *memoryRefreshTokenRepository) FindActive(_ context.Context, tokenHash string, now time.Time) (string, error) {
	record, exists := r.records[tokenHash]
	if !exists || record.revoked || !record.expiresAt.After(now) {
		return "", domainidentity.ErrInvalidRefreshToken
	}
	return record.userID, nil
}

func (r *memoryRefreshTokenRepository) Rotate(
	_ context.Context,
	oldHash, userID, newHash string,
	now, expiresAt time.Time,
) error {
	record, exists := r.records[oldHash]
	if !exists || record.revoked || !record.expiresAt.After(now) || record.userID != userID {
		return domainidentity.ErrInvalidRefreshToken
	}
	record.revoked = true
	r.records[oldHash] = record
	r.records[newHash] = memoryRefreshToken{userID: userID, expiresAt: expiresAt}
	return nil
}

func (r *memoryRefreshTokenRepository) Revoke(_ context.Context, tokenHash string, now time.Time) error {
	record, exists := r.records[tokenHash]
	if !exists || record.revoked || !record.expiresAt.After(now) {
		return domainidentity.ErrInvalidRefreshToken
	}
	record.revoked = true
	r.records[tokenHash] = record
	return nil
}
