package httpx

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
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
			h := r.Header.Get("Authorization")
			token, ok := strings.CutPrefix(h, "Bearer ")
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			session, err := t.ValidateAccessToken(r.Context(), token)
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), sessionContextKey{}, session)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
