package auth

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"api/internal/httpx"
	"api/internal/logging"

	"github.com/go-chi/chi/v5"
)

const (
	sessionCookieName = "__Host-economist_session"
	sessionIDHeader   = "X-Session-ID"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/login", h.Login)
	r.With(h.authenticate(false)).Get("/session", h.Session)
	r.With(h.RequireSession).Post("/logout", h.Logout)
	return r
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var input LoginRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		httpx.WriteStatus(w, http.StatusBadRequest)
		return
	}

	session, err := h.service.Login(r.Context(), input, sessionCredential(r))
	if errors.Is(err, ErrInvalidCredentials) {
		httpx.WriteStatus(w, http.StatusUnauthorized)
		return
	}
	if err != nil {
		httpx.WriteStatus(w, http.StatusServiceUnavailable)
		return
	}

	setSessionCookie(w, session.credential, session.expiresAt, 0)
	httpx.WriteJSON(w, http.StatusOK, session.identity)
}

func (h *Handler) Session(w http.ResponseWriter, r *http.Request) {
	identity, _ := httpx.SessionFromContext(r.Context())
	httpx.WriteJSON(w, http.StatusOK, identity)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	identity, _ := httpx.SessionFromContext(r.Context())
	if err := h.service.logout(r.Context(), identity.SessionID); err != nil {
		httpx.WriteStatus(w, http.StatusServiceUnavailable)
		return
	}
	setSessionCookie(w, "", time.Unix(1, 0), -1)
	httpx.WriteStatus(w, http.StatusNoContent)
}

// RequireSession binds feature requests to the session the browser UI expects.
func (h *Handler) RequireSession(next http.Handler) http.Handler {
	return h.authenticate(true)(next)
}

func (h *Handler) authenticate(requireMatch bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			ctx := r.Context()
			// Only requests carrying the expected session can extend its idle lifetime.
			var expected string
			if requireMatch {
				expected = r.Header.Get(sessionIDHeader)
			}
			identity, err := h.service.authenticate(ctx, sessionCredential(r), expected, requireMatch)
			switch {
			case errors.Is(err, errInvalidSession):
				logging.Event(ctx, slog.LevelWarn, "auth.middleware", "authenticate", "rejected", slog.String("error_code", "invalid_session"))
				httpx.WriteStatus(w, http.StatusUnauthorized)
			case errors.Is(err, errSessionChanged):
				logging.Event(ctx, slog.LevelWarn, "auth.middleware", "authenticate", "rejected", slog.String("error_code", "session_changed"))
				httpx.WriteJSON(w, http.StatusConflict, map[string]string{"code": "session_changed"})
			case err != nil:
				logging.Event(ctx, slog.LevelError, "auth.middleware", "authenticate", "failed", slog.String("error_code", "session_store_unavailable"))
				httpx.WriteStatus(w, http.StatusServiceUnavailable)
			default:
				logging.Event(ctx, slog.LevelInfo, "auth.middleware", "authenticate", "ok")
				next.ServeHTTP(w, r.WithContext(httpx.WithSession(ctx, identity)))
			}
		})
	}
}

func sessionCredential(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func setSessionCookie(w http.ResponseWriter, credential string, expiresAt time.Time, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookieName, Value: credential, Path: "/", Expires: expiresAt, MaxAge: maxAge,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	})
}
