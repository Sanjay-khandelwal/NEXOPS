package identity

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	domainidentity "github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/domain/identity"
	domainuser "github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/domain/user"
)

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, hash string) (bool, error)
}

type AuthService interface {
	Register(ctx context.Context, email, fullName, password string) (*domainuser.User, error)
	Login(ctx context.Context, email, password string) (*domainidentity.LoginResult, error)
}

type authService struct {
	users        domainuser.Repository
	passwords    PasswordHasher
	tokenService TokenService
}

func NewAuthService(users domainuser.Repository, passwords PasswordHasher, tokenService TokenService) (AuthService, error) {
	if users == nil {
		return nil, errors.New("user repository is required")
	}
	if passwords == nil {
		return nil, errors.New("password hasher is required")
	}
	if tokenService == nil {
		return nil, errors.New("token service is required")
	}

	return &authService{
		users:        users,
		passwords:    passwords,
		tokenService: tokenService,
	}, nil
}

func (s *authService) Register(ctx context.Context, email, fullName, password string) (*domainuser.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	fullName = strings.TrimSpace(fullName)
	if email == "" || fullName == "" || password == "" {
		return nil, ErrInvalidRegistration
	}
	if len(password) > 72 {
		return nil, ErrInvalidRegistration
	}

	passwordHash, err := s.passwords.Hash(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	now := time.Now().UTC()
	user := &domainuser.User{
		Email:        email,
		PasswordHash: passwordHash,
		FullName:     fullName,
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return withoutPasswordHash(user), nil
}

func (s *authService) Login(ctx context.Context, email, password string) (*domainidentity.LoginResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, domainuser.ErrNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("find user by email: repository returned a nil user")
	}

	valid, err := s.passwords.Verify(password, user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("verify password: %w", err)
	}
	if !valid {
		return nil, ErrInvalidCredentials
	}

	accessToken, err := s.tokenService.GenerateAccessToken(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	return &domainidentity.LoginResult{
		User:        withoutPasswordHash(user),
		AccessToken: accessToken,
	}, nil
}

func withoutPasswordHash(user *domainuser.User) *domainuser.User {
	userCopy := *user
	userCopy.PasswordHash = ""
	return &userCopy
}
