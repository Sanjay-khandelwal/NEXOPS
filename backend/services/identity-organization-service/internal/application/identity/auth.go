package identity

import (
	"context"
	"errors"
	"fmt"
	"log"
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
	Refresh(ctx context.Context, refreshToken string) (*domainidentity.TokenPair, error)
	Logout(ctx context.Context, refreshToken string) error
	VerifyEmail(ctx context.Context, token string) error
}

type EmailEventPublisher interface {
	PublishEmailVerification(ctx context.Context, message domainevent.EmailVerificationRequested) error
	PublishWelcomeEmail(ctx context.Context, message domainevent.WelcomeEmailRequested) error
}

type EmailVerificationTokenStore interface {
	SaveEmailVerificationToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	VerifyEmailVerificationToken(ctx context.Context, tokenHash string, verifiedAt time.Time) (*domainuser.User, error)
}

type EmailVerificationTokenService interface {
	Generate() (token, tokenHash string, err error)
	Hash(token string) string
}

type authService struct {
	users                         domainuser.Repository
	passwords                     PasswordHasher
	tokenService                  TokenOperations
	emailEventPublisher           EmailEventPublisher
	emailVerificationTokenStore   EmailVerificationTokenStore
	emailVerificationTokenService EmailVerificationTokenService
}

func NewAuthService(
	users domainuser.Repository,
	passwords PasswordHasher,
	tokenService TokenOperations,
	emailEventPublisher EmailEventPublisher,
	emailVerificationTokenStore EmailVerificationTokenStore,
	emailVerificationTokenService EmailVerificationTokenService,
) (AuthService, error) {

	return &authService{
		users:                         users,
		passwords:                     passwords,
		tokenService:                  tokenService,
		emailEventPublisher:           emailEventPublisher,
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
	if err := s.emailEventPublisher.PublishEmailVerification(ctx, domainevent.EmailVerificationRequested{
		UserID:            user.ID,
		Email:             user.Email,
		FullName:          user.FullName,
		VerificationToken: verificationToken,
		ExpiresAt:         verificationExpiresAt,
	}); err != nil {
		log.Printf("publish email verification request: %v", err)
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

	if !user.EmailVerified {
		return nil, ErrEmailNotVerified
	}
	if user.Status != "active" {
		return nil, ErrInvalidCredentials
	}

	tokens, err := s.tokenService.Issue(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("issue login tokens: %w", err)
	}

	return &domainidentity.LoginResult{
		User:   withoutPasswordHash(user),
		Tokens: *tokens,
	}, nil
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (*domainidentity.TokenPair, error) {
	return s.tokenService.Refresh(ctx, refreshToken)
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	return s.tokenService.Revoke(ctx, refreshToken)
}

func (s *authService) VerifyEmail(ctx context.Context, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return domainuser.ErrInvalidEmailVerificationToken
	}

	user, err := s.emailVerificationTokenStore.VerifyEmailVerificationToken(
		ctx,
		s.emailVerificationTokenService.Hash(token),
		time.Now().UTC(),
	)
	if err != nil {
		return fmt.Errorf("verify email token: %w", err)
	}
	if user == nil {
		return errors.New("verify email token: token store returned no user")
	}
	if err := s.emailEventPublisher.PublishWelcomeEmail(ctx, domainevent.WelcomeEmailRequested{
		UserID:     user.ID,
		Email:      user.Email,
		FullName:   user.FullName,
		VerifiedAt: user.UpdatedAt,
	}); err != nil {
		return fmt.Errorf("publish welcome email request: %w", err)
	}
	return nil
}

func withoutPasswordHash(user *domainuser.User) *domainuser.User {
	userCopy := *user
	userCopy.PasswordHash = ""
	return &userCopy
}
