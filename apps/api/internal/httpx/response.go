package httpx

import (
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
	_ = json.NewEncoder(w).Encode(map[string]any{"access_token": token})
}

type ctxKey struct{}

func Middleware(t *TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			token, ok := strings.CutPrefix(h, "Bearer ")
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			valid, err := t.ValidateAccessToken(r.Context(), token)
			if err != nil {
				http.Error(w, "token parse", http.StatusInternalServerError)
				return
			}

			if !valid {
				http.Error(w, "unauthorized: invalid token", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
