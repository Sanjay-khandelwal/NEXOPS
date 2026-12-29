package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	domainuser "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/domain/user"
	"github.com/jmoiron/sqlx"
)

type EmailVerificationRepository struct {
	db *sqlx.DB
}

func NewEmailVerificationRepository(db *sqlx.DB) *EmailVerificationRepository {
	return &EmailVerificationRepository{db: db}
}

func (r *EmailVerificationRepository) SaveEmailVerificationToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	const query = `
		INSERT INTO tbl_email_verification_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE
		SET token_hash = EXCLUDED.token_hash,
			expires_at = EXCLUDED.expires_at,
			created_at = NOW()`

	if _, err := r.db.ExecContext(ctx, query, userID, tokenHash, expiresAt); err != nil {
		return fmt.Errorf("insert email verification token: %w", err)
	}
	return nil
}

func (r *EmailVerificationRepository) VerifyEmailVerificationToken(ctx context.Context, tokenHash string, verifiedAt time.Time) (*domainuser.User, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin email verification: %w", err)
	}
	defer tx.Rollback()

	var userID string
	const consumeQuery = `
		DELETE FROM tbl_email_verification_tokens
		WHERE token_hash = $1 AND expires_at > $2
		RETURNING user_id::text`
	if err := tx.QueryRowContext(ctx, consumeQuery, tokenHash, verifiedAt).Scan(&userID); errors.Is(err, sql.ErrNoRows) {
		return nil, domainuser.ErrInvalidEmailVerificationToken
	} else if err != nil {
		return nil, fmt.Errorf("consume email verification token: %w", err)
	}

	const verifyQuery = `
		UPDATE tbl_users
		SET email_verified = TRUE, updated_at = $2
		WHERE id = $1::uuid
		RETURNING id::text, email, full_name, email_verified, created_at, updated_at`
	user := &domainuser.User{}
	if err := tx.QueryRowContext(ctx, verifyQuery, userID, verifiedAt).Scan(
		&user.ID,
		&user.Email,
		&user.FullName,
		&user.EmailVerified,
		&user.CreatedAt,
		&user.UpdatedAt,
	); errors.Is(err, sql.ErrNoRows) {
		return nil, domainuser.ErrInvalidEmailVerificationToken
	} else if err != nil {
		return nil, fmt.Errorf("mark user email verified: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit email verification: %w", err)
	}
	return user, nil
}
