package logging

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"
)

type requestKey struct{}

type requestFields struct {
	requestID string
	clientID  string
	identity  atomic.Pointer[identityFields]
}

type identityFields struct {
	userID    int64
	sessionID string
}

func WithRequest(ctx context.Context, requestID, clientID string) context.Context {
	return context.WithValue(ctx, requestKey{}, &requestFields{requestID: requestID, clientID: clientID})
}

// SetIdentity also enriches the HTTP completion event emitted by the outer middleware.
func SetIdentity(ctx context.Context, userID int64, sessionID string) {
	if fields, ok := ctx.Value(requestKey{}).(*requestFields); ok {
		fields.identity.Store(&identityFields{userID: userID, sessionID: sessionID})
	}
}

func Event(ctx context.Context, level slog.Level, component, operation, outcome string, details ...slog.Attr) {
	attrs := []slog.Attr{
		slog.String("component", component),
		slog.String("operation", operation),
		slog.String("outcome", outcome),
	}
	if fields, ok := ctx.Value(requestKey{}).(*requestFields); ok {
		attrs = append(attrs, slog.String("request_id", fields.requestID))
		if fields.clientID != "" {
			attrs = append(attrs, slog.String("client_id", fields.clientID))
		}
		if identity := fields.identity.Load(); identity != nil {
			attrs = append(attrs, slog.Int64("user_id", identity.userID))
			if identity.sessionID != "" {
				attrs = append(attrs, slog.String("session_id", identity.sessionID))
			}
		}
	}
	slog.LogAttrs(ctx, level, operation, append(attrs, details...)...)
}

// Track captures the duration at the call site and observes the returned error at defer time.
func Track(ctx context.Context, component, operation string, classify func(error) (slog.Level, string)) func(*error) {
	start := time.Now()
	return func(result *error) {
		duration := slog.Int64("duration_ms", time.Since(start).Milliseconds())
		if recovered := recover(); recovered != nil {
			Event(ctx, slog.LevelError, component, operation, "failed", duration, slog.String("error_code", "panic"))
			panic(recovered)
		}
		if *result == nil {
			Event(ctx, slog.LevelInfo, component, operation, "ok", duration)
			return
		}
		if classify == nil {
			classify = Failure
		}
		level, code := classify(*result)
		Event(ctx, level, component, operation, "failed", duration, slog.String("error_code", code))
	}
}

func Failure(err error) (slog.Level, string) {
	switch {
	case errors.Is(err, context.Canceled):
		return slog.LevelInfo, "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return slog.LevelWarn, "deadline_exceeded"
	default:
		return slog.LevelError, "operation_failed"
	}
}

func InvalidInput(error) (slog.Level, string) {
	return slog.LevelWarn, "invalid_input"
}
