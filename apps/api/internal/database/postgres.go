package database

import (
	"api/internal/logging"
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		logging.Event(ctx, slog.LevelError, "database.pool", "configure", "failed", slog.String("error_code", "invalid_database_configuration"))
		return nil, fmt.Errorf("parse database configuration: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		logging.Event(ctx, slog.LevelError, "database.pool", "configure", "failed", slog.String("error_code", "pool_initialization_failed"))
		return nil, fmt.Errorf("create database connection pool: %w", err)
	}

	finish := logging.Track(ctx, "database.pool", "connect", Failure)
	pingErr := pool.Ping(ctx)
	finish(&pingErr)
	if pingErr != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to database: %w", pingErr)
	}

	return pool, nil
}
