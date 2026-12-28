package httpx

import (
	"api/internal/logging"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

func WriteJSON[R any](w http.ResponseWriter, status int, r R) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(r)
}

func WriteStatus(w http.ResponseWriter, status int) {
	w.WriteHeader(status)
}

func AppendToken(w http.ResponseWriter, token string) {
	w.Header().Set("Cache-Control", "no-store")
	WriteJSON(w, http.StatusOK, map[string]any{"access_token": token})
}

type sessionContextKey struct{}

func SessionFromContext(ctx context.Context) (SessionIdentity, bool) {
	session, ok := ctx.Value(sessionContextKey{}).(SessionIdentity)
	return session, ok
}

func Middleware(t *TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			h := r.Header.Get("Authorization")
			token, ok := strings.CutPrefix(h, "Bearer ")
			if !ok {
				logging.Event(ctx, slog.LevelWarn, "auth.middleware", "authenticate", "rejected", slog.String("error_code", "missing_bearer_token"))
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			session, err := t.ValidateAccessToken(ctx, token)
			if err != nil {
				code := "invalid_access_token"
				if errors.Is(err, jwt.ErrTokenExpired) {
					code = "expired_access_token"
				}
				logging.Event(ctx, slog.LevelWarn, "auth.middleware", "authenticate", "rejected", slog.String("error_code", code))
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			logging.SetIdentity(ctx, session.UserID, session.SessionID)
			logging.Event(ctx, slog.LevelInfo, "auth.middleware", "authenticate", "ok")
			next.ServeHTTP(w, r.WithContext(context.WithValue(ctx, sessionContextKey{}, session)))
		})
	}
}
