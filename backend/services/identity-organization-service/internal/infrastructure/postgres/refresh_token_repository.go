package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	appidentity "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/application/identity"
	domainidentity "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/domain/identity"
	"github.com/jmoiron/sqlx"
)

type RefreshTokenRepository struct {
	db *sqlx.DB
}

func NewRefreshTokenRepository(db *sqlx.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	const query = `
		INSERT INTO tbl_refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1::uuid, $2, $3)`
	if _, err := r.db.ExecContext(ctx, query, userID, tokenHash, expiresAt); err != nil {
		return fmt.Errorf("insert refresh token: %w", err)
	}
	return nil
}

func (r *RefreshTokenRepository) FindActive(ctx context.Context, tokenHash string, now time.Time) (string, error) {
	const query = `
		SELECT user_id::text
		FROM tbl_refresh_tokens
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > $2`

	var userID string
	if err := r.db.QueryRowContext(ctx, query, tokenHash, now).Scan(&userID); errors.Is(err, sql.ErrNoRows) {
		return "", domainidentity.ErrInvalidRefreshToken
	} else if err != nil {
		return "", fmt.Errorf("select active refresh token: %w", err)
	}
	return userID, nil
}

func (r *RefreshTokenRepository) Rotate(
	ctx context.Context,
	oldHash, userID, newHash string,
	now, expiresAt time.Time,
) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin refresh token rotation: %w", err)
	}
	defer tx.Rollback()

	var oldID string
	const lockQuery = `
		SELECT id::text
		FROM tbl_refresh_tokens
		WHERE token_hash = $1
			AND user_id = $2::uuid
			AND revoked_at IS NULL
			AND expires_at > $3
		FOR UPDATE`
	if err := tx.QueryRowContext(ctx, lockQuery, oldHash, userID, now).Scan(&oldID); errors.Is(err, sql.ErrNoRows) {
		return domainidentity.ErrInvalidRefreshToken
	} else if err != nil {
		return fmt.Errorf("lock refresh token: %w", err)
	}

	var replacementID string
	const insertQuery = `
		INSERT INTO tbl_refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1::uuid, $2, $3)
		RETURNING id::text`
	if err := tx.QueryRowContext(ctx, insertQuery, userID, newHash, expiresAt).Scan(&replacementID); err != nil {
		return fmt.Errorf("insert replacement refresh token: %w", err)
	}

	const revokeQuery = `
		UPDATE tbl_refresh_tokens
		SET revoked_at = $2, replaced_by = $3::uuid
		WHERE id = $1::uuid AND revoked_at IS NULL`
	result, err := tx.ExecContext(ctx, revokeQuery, oldID, now, replacementID)
	if err != nil {
		return fmt.Errorf("revoke replaced refresh token: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check refresh token rotation: %w", err)
	}
	if rowsAffected != 1 {
		return domainidentity.ErrInvalidRefreshToken
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit refresh token rotation: %w", err)
	}
	return nil
}

func (r *RefreshTokenRepository) Revoke(ctx context.Context, tokenHash string, now time.Time) error {
	const query = `
		UPDATE tbl_refresh_tokens
		SET revoked_at = $2
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > $2`
	result, err := r.db.ExecContext(ctx, query, tokenHash, now)
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check refresh token revocation: %w", err)
	}
	if rowsAffected != 1 {
		return domainidentity.ErrInvalidRefreshToken
	}
	return nil
}

var _ appidentity.RefreshTokenRepository = (*RefreshTokenRepository)(nil)
