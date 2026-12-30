package user

import "context"

type Repository interface {
	Create(ctx context.Context, user *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	ListOrganizationIDs(ctx context.Context, userID string) ([]string, error)
}
