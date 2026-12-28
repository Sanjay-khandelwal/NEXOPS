package identity

import (
	"context"

	domainidentity "github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/domain/identity"
)

type TokenService interface {
	GenerateAccessToken(ctx context.Context, userID string) (string, error)
	ValidateAccessToken(ctx context.Context, token string) (*domainidentity.TokenClaims, error)
}
