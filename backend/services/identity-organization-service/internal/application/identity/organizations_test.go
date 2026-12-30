package identity

import (
	"context"
	"errors"
	"reflect"
	"testing"

	domainidentity "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/domain/identity"
)

type organizationTokenStub struct {
	claims *domainidentity.TokenClaims
	err    error
}

func (s organizationTokenStub) Issue(context.Context, string) (*domainidentity.TokenPair, error) {
	return nil, nil
}

func (s organizationTokenStub) Refresh(context.Context, string) (*domainidentity.TokenPair, error) {
	return nil, nil
}

func (s organizationTokenStub) Revoke(context.Context, string) error {
	return nil
}

func (s organizationTokenStub) ValidateAccessToken(context.Context, string) (*domainidentity.TokenClaims, error) {
	return s.claims, s.err
}

type organizationRepositoryStub struct {
	organizationIDs []string
	userID          string
}

func (s *organizationRepositoryStub) ListOrganizationIDs(_ context.Context, userID string) ([]string, error) {
	s.userID = userID
	return s.organizationIDs, nil
}

func TestListForAccessToken(t *testing.T) {
	repository := &organizationRepositoryStub{organizationIDs: []string{"org-1", "org-2"}}
	service := NewOrganizationMembershipService(
		organizationTokenStub{claims: &domainidentity.TokenClaims{UserID: "user-1", TokenType: "access"}},
		repository,
	)

	result, err := service.ListForAccessToken(context.Background(), "access-token")
	if err != nil {
		t.Fatal(err)
	}
	if result.UserID != "user-1" || !reflect.DeepEqual(result.OrganizationIDs, repository.organizationIDs) {
		t.Fatalf("identity = %+v, want user and memberships from repository", result)
	}
	if repository.userID != "user-1" {
		t.Fatalf("repository user ID = %q, want user-1", repository.userID)
	}
}

func TestListForAccessTokenRejectsInvalidToken(t *testing.T) {
	service := NewOrganizationMembershipService(
		organizationTokenStub{err: errors.New("bad signature")},
		&organizationRepositoryStub{},
	)

	_, err := service.ListForAccessToken(context.Background(), "invalid")
	if !errors.Is(err, ErrInvalidAccessToken) {
		t.Fatalf("error = %v, want ErrInvalidAccessToken", err)
	}
}
