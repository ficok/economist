package httpx

import "context"

type SessionIdentity struct {
	SessionID string `json:"session_id"`
	UserID    int64  `json:"user_id"`
	PersonID  *int64 `json:"-"`
}

type sessionContextKey struct{}

func WithSession(ctx context.Context, session SessionIdentity) context.Context {
	return context.WithValue(ctx, sessionContextKey{}, session)
}

func SessionFromContext(ctx context.Context) (SessionIdentity, bool) {
	session, ok := ctx.Value(sessionContextKey{}).(SessionIdentity)
	return session, ok
}
