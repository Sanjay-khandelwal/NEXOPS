package identity

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	domainevent "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/domain/event"
	domainidentity "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/domain/identity"
	domainuser "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/domain/user"
)

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, hash string) (bool, error)
}

type AuthService interface {
	Register(ctx context.Context, email, fullName, password string) (*domainuser.User, error)
	Login(ctx context.Context, email, password string) (*domainidentity.LoginResult, error)
	VerifyEmail(ctx context.Context, token string) error
}

type EmailVerificationPublisher interface {
	PublishEmailVerification(ctx context.Context, message domainevent.EmailVerificationRequested) error
}

type EmailVerificationTokenStore interface {
	SaveEmailVerificationToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	VerifyEmailVerificationToken(ctx context.Context, tokenHash string, verifiedAt time.Time) error
}

type EmailVerificationTokenService interface {
	Generate() (token, tokenHash string, err error)
	Hash(token string) string
}

type authService struct {
	users                         domainuser.Repository
	passwords                     PasswordHasher
	tokenService                  TokenService
	emailVerificationPublisher    EmailVerificationPublisher
	emailVerificationTokenStore   EmailVerificationTokenStore
	emailVerificationTokenService EmailVerificationTokenService
}

func NewAuthService(
	users domainuser.Repository,
	passwords PasswordHasher,
	tokenService TokenService,
	emailVerificationPublisher EmailVerificationPublisher,
	emailVerificationTokenStore EmailVerificationTokenStore,
	emailVerificationTokenService EmailVerificationTokenService,
) (AuthService, error) {
	if users == nil {
		return nil, errors.New("user repository is required")
	}
	if passwords == nil {
		return nil, errors.New("password hasher is required")
	}
	if tokenService == nil {
		return nil, errors.New("token service is required")
	}
	if emailVerificationPublisher == nil {
		return nil, errors.New("email verification publisher is required")
	}
	if emailVerificationTokenStore == nil {
		return nil, errors.New("email verification token store is required")
	}
	if emailVerificationTokenService == nil {
		return nil, errors.New("email verification token service is required")
	}

	return &authService{
		users:                         users,
		passwords:                     passwords,
		tokenService:                  tokenService,
		emailVerificationPublisher:    emailVerificationPublisher,
		emailVerificationTokenStore:   emailVerificationTokenStore,
		emailVerificationTokenService: emailVerificationTokenService,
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

	verificationToken, verificationTokenHash, err := s.emailVerificationTokenService.Generate()
	if err != nil {
		return nil, fmt.Errorf("generate email verification token: %w", err)
	}

	passwordHash, err := s.passwords.Hash(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	now := time.Now().UTC()
	verificationExpiresAt := now.Add(24 * time.Hour)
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
	if err := s.emailVerificationTokenStore.SaveEmailVerificationToken(ctx, user.ID, verificationTokenHash, verificationExpiresAt); err != nil {
		return nil, fmt.Errorf("save email verification token: %w", err)
	}
	if err := s.emailVerificationPublisher.PublishEmailVerification(ctx, domainevent.EmailVerificationRequested{
		UserID:            user.ID,
		Email:             user.Email,
		FullName:          user.FullName,
		VerificationToken: verificationToken,
		ExpiresAt:         verificationExpiresAt,
	}); err != nil {
		return nil, fmt.Errorf("publish email verification request: %w", err)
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

func (s *authService) VerifyEmail(ctx context.Context, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return domainuser.ErrInvalidEmailVerificationToken
	}

	if err := s.emailVerificationTokenStore.VerifyEmailVerificationToken(
		ctx,
		s.emailVerificationTokenService.Hash(token),
		time.Now().UTC(),
	); err != nil {
		return fmt.Errorf("verify email token: %w", err)
	}
	return nil
}

func withoutPasswordHash(user *domainuser.User) *domainuser.User {
	userCopy := *user
	userCopy.PasswordHash = ""
	return &userCopy
}
