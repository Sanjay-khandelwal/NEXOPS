package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	domainuser "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/domain/user"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *domainuser.User) error {
	const query = `
		INSERT INTO tbl_users (
			email, password_hash, full_name, status, email_verified, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id::text, email, password_hash, full_name, status,
			email_verified, created_at, updated_at`

	err := r.db.QueryRowContext(
		ctx,
		query,
		user.Email,
		user.PasswordHash,
		user.FullName,
		user.Status,
		user.EmailVerified,
		user.CreatedAt,
		user.UpdatedAt,
	).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.FullName,
		&user.Status,
		&user.EmailVerified,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) &&
			postgresError.Code == "23505" &&
			postgresError.ConstraintName == "tbl_users_email_key" {
			return fmt.Errorf("%w: %v", domainuser.ErrEmailAlreadyExists, err)
		}
		return fmt.Errorf("insert user: %w", err)
	}

	return nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domainuser.User, error) {
	const query = `
		SELECT u.id::text, u.email, u.password_hash, u.full_name, u.status,
			u.email_verified, u.created_at, u.updated_at,
			COALESCE(default_member.organization_id::text, '')
		FROM tbl_users AS u
		LEFT JOIN tbl_organization_members AS default_member
			ON default_member.user_id = u.id AND default_member.is_default = TRUE
		WHERE u.email = $1`

	user := &domainuser.User{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.FullName,
		&user.Status,
		&user.EmailVerified,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DefaultOrganizationID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domainuser.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select user by email: %w", err)
	}

	return user, nil
}

func (r *UserRepository) ListOrganizationIDs(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT organization_id::text
		FROM tbl_organization_members
		WHERE user_id = $1::uuid AND status = 'active'
		ORDER BY is_default DESC, joined_at
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list user organizations: %w", err)
	}
	defer rows.Close()

	organizationIDs := make([]string, 0)
	for rows.Next() {
		var organizationID string
		if err := rows.Scan(&organizationID); err != nil {
			return nil, fmt.Errorf("scan user organization: %w", err)
		}
		organizationIDs = append(organizationIDs, organizationID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user organizations: %w", err)
	}
	return organizationIDs, nil
}

var _ domainuser.Repository = (*UserRepository)(nil)
