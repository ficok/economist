package httpx

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"

	"api/internal/logging"
)

func RequireOrigin(origin string) (func(http.Handler) http.Handler, error) {
	target, err := url.Parse(origin)
	if err != nil || target.Hostname() == "" || target.User != nil ||
		origin != target.Scheme+"://"+target.Host ||
		(target.Scheme != "https" && (target.Scheme != "http" || target.Hostname() != "localhost")) {
		return nil, errors.New("APP_ORIGIN must be an HTTPS origin or an HTTP localhost origin")
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)
			default:
				origins := r.Header.Values("Origin")
				if len(origins) != 1 || origins[0] != origin {
					logging.Event(r.Context(), slog.LevelWarn, "http.origin", "verify", "rejected", slog.String("error_code", "origin_mismatch"))
					http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
					return
				}
				next.ServeHTTP(w, r)
			}
		})
	}, nil
}
