package database

import (
	"context"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/platform"
	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose/v3"
)

func Migrate(ctx context.Context, db *sqlx.DB, migrationsDir string) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return platform.NewStartupError("configure database migrations", err)
	}

	if err := goose.UpContext(ctx, db.DB, migrationsDir); err != nil {
		return platform.NewStartupError("run database migrations", err)
	}

	return nil
}
