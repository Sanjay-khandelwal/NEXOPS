package database

import (
	"context"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/config"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/platform"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

func Connect(ctx context.Context, cfg config.DatabaseConfig) (*sqlx.DB, error) {
	dsn := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.User, cfg.Password),
		Host:   net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:   cfg.Name,
	}

	query := url.Values{}
	query.Set("sslmode", cfg.SSLMode)
	dsn.RawQuery = query.Encode()

	db, err := sqlx.Open("pgx", dsn.String())
	if err != nil {
		return nil, platform.NewStartupError("open database connection", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, platform.NewStartupError("connect to database", err)
	}

	return db, nil
}
