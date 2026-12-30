package identity

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidAccessToken = errors.New("invalid or expired access token")

type UserOrganizationRepository interface {
	ListOrganizationIDs(ctx context.Context, userID string) ([]string, error)
}

type CurrentUserOrganizations struct {
	UserID          string   `json:"user_id"`
	OrganizationIDs []string `json:"organization_ids"`
}

type OrganizationMembershipService struct {
	tokens TokenOperations
	users  UserOrganizationRepository
}

func NewOrganizationMembershipService(tokens TokenOperations, users UserOrganizationRepository) *OrganizationMembershipService {
	return &OrganizationMembershipService{tokens: tokens, users: users}
}

func (s *OrganizationMembershipService) ListForAccessToken(ctx context.Context, accessToken string) (CurrentUserOrganizations, error) {
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return CurrentUserOrganizations{}, ErrInvalidAccessToken
	}
	claims, err := s.tokens.ValidateAccessToken(ctx, accessToken)
	if err != nil {
		return CurrentUserOrganizations{}, ErrInvalidAccessToken
	}
	if claims == nil || claims.UserID == "" || claims.TokenType != "access" {
		return CurrentUserOrganizations{}, ErrInvalidAccessToken
	}

	organizationIDs, err := s.users.ListOrganizationIDs(ctx, claims.UserID)
	if err != nil {
		return CurrentUserOrganizations{}, fmt.Errorf("list organizations for authenticated user: %w", err)
	}
	if organizationIDs == nil {
		organizationIDs = []string{}
	}
	return CurrentUserOrganizations{
		UserID:          claims.UserID,
		OrganizationIDs: organizationIDs,
	}, nil
}
