package database

import (
	"errors"
	"log/slog"
	"net"

	"api/internal/logging"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func Failure(err error) (slog.Level, string) {
	var rejected *pgconn.PgError
	var connection *pgconn.ConnectError
	var network *net.OpError
	var scan pgx.ScanArgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return slog.LevelInfo, "no_rows"
	case errors.As(err, &rejected):
		// SQLSTATE is diagnostic without exposing values from queries or PostgreSQL error details.
		return slog.LevelError, rejected.SQLState()
	case errors.As(err, &connection), errors.As(err, &network):
		return slog.LevelError, "database_connection_failed"
	case errors.As(err, &scan):
		return slog.LevelError, "database_row_decode_failed"
	default:
		return logging.Failure(err)
	}
}
