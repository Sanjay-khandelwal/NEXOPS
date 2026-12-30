package postgres

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
)

//go:embed migrations/001_agent_registry.sql
var migrationFiles embed.FS

func Migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin agent database migration: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS agent_schema_migrations (
			version INTEGER PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`); err != nil {
		return fmt.Errorf("create agent migration table: %w", err)
	}

	var applied bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM agent_schema_migrations WHERE version = 1)
	`).Scan(&applied); err != nil {
		return fmt.Errorf("check agent migration version: %w", err)
	}
	if applied {
		return tx.Commit()
	}

	schema, err := migrationFiles.ReadFile("migrations/001_agent_registry.sql")
	if err != nil {
		return fmt.Errorf("read agent schema migration: %w", err)
	}
	if _, err := tx.ExecContext(ctx, string(schema)); err != nil {
		return fmt.Errorf("apply agent schema migration: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO agent_schema_migrations (version) VALUES (1)`); err != nil {
		return fmt.Errorf("record agent schema migration: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit agent schema migration: %w", err)
	}
	return nil
}
