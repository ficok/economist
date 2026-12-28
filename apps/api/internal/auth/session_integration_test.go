package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"api/internal/httpx"
	"api/internal/user"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPersistentSessionLifecycle(t *testing.T) {
	databaseURL := os.Getenv("TEST_DB_URL")
	if databaseURL == "" {
		t.Skip("TEST_DB_URL is not set")
	}
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	users := user.NewRepository(pool)
	hasher := NewArgon2Hasher()
	const password = "local-integration-test"
	hash, err := hasher.Hash(password)
	if err != nil {
		t.Fatal(err)
	}
	username := fmt.Sprintf("persistent-session-test-%d", time.Now().UnixNano())
	userID, err := users.Add(ctx, user.CreateUser{User: user.User{Username: username}, Password: hash})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := pool.Exec(ctx, "delete from users where id = $1", userID); err != nil {
			t.Error(err)
		}
	}()

	const origin = "https://economist.example"
	guard, err := httpx.RequireOrigin(origin)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(NewService(users, NewSessionRepository(pool), hasher))
	router := chi.NewRouter()
	router.Use(guard)
	router.Mount("/auth", handler.Routes())
	router.With(handler.RequireSession).Post("/write", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	request := func(method, path, from, expectedID string, body []byte, cookie *http.Cookie, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		if from != "" {
			req.Header.Set("Origin", from)
		}
		if expectedID != "" {
			req.Header.Set(sessionIDHeader, expectedID)
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s got status %d, want %d", method, path, res.Code, status)
		}
		return res
	}

	body, err := json.Marshal(LoginRequest{Username: username, Password: password})
	if err != nil {
		t.Fatal(err)
	}
	for _, from := range []string{"", "null", "https://other.economist.example", "https://economist.example:8443"} {
		request(http.MethodPost, "/auth/login", from, "", body, nil, http.StatusForbidden)
	}

	login := func(prior *http.Cookie) (*http.Cookie, httpx.SessionIdentity) {
		t.Helper()
		res := request(http.MethodPost, "/auth/login", origin, "", body, prior, http.StatusOK)
		cookies := res.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatal("expected one session cookie")
		}
		cookie := cookies[0]
		if cookie.Name != sessionCookieName || !cookie.Secure || !cookie.HttpOnly ||
			cookie.SameSite != http.SameSiteStrictMode || cookie.Domain != "" || cookie.Path != "/" ||
			cookie.Expires.Before(time.Now().Add(29*24*time.Hour)) {
			t.Fatal("expected a persistent host-only, secure session cookie")
		}
		var identity httpx.SessionIdentity
		if err := json.Unmarshal(res.Body.Bytes(), &identity); err != nil || identity.UserID != userID || identity.SessionID == "" {
			t.Fatalf("unexpected login identity: %+v, %v", identity, err)
		}
		if strings.Contains(res.Body.String(), cookie.Value) || res.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("expected a no-store response with only public session details")
		}
		return cookie, identity
	}

	cookie, identity := login(nil)
	res := request(http.MethodGet, "/auth/session", "", "", nil, cookie, http.StatusOK)
	var restored httpx.SessionIdentity
	if err := json.Unmarshal(res.Body.Bytes(), &restored); err != nil || restored != identity {
		t.Fatalf("restored identity = %+v, want %+v, error = %v", restored, identity, err)
	}

	var digest []byte
	if err := pool.QueryRow(ctx, "select credential_hash from auth_sessions where id = $1", identity.SessionID).Scan(&digest); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(digest, credentialDigest(cookie.Value)) || bytes.Equal(digest, []byte(cookie.Value)) {
		t.Fatal("expected the database to contain only the credential digest")
	}

	exec := func(query string, value any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, value); err != nil {
			t.Fatal(err)
		}
	}
	lastSeen := func() time.Time {
		t.Helper()
		var value time.Time
		if err := pool.QueryRow(ctx, "select last_seen_at from auth_sessions where id = $1", identity.SessionID).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}

	exec("update auth_sessions set last_seen_at = now() - interval '2 minutes' where id = $1", identity.SessionID)
	oldActivity := lastSeen()
	request(http.MethodPost, "/write", origin, strings.Repeat("a", 32), nil, cookie, http.StatusConflict)
	request(http.MethodPost, "/write", "https://other.economist.example", identity.SessionID, nil, cookie, http.StatusForbidden)
	request(http.MethodPost, "/auth/logout", "https://other.economist.example", identity.SessionID, nil, cookie, http.StatusForbidden)
	if !lastSeen().Equal(oldActivity) {
		t.Fatal("rejected requests must not record activity")
	}
	request(http.MethodPost, "/write", origin, identity.SessionID, nil, cookie, http.StatusNoContent)
	newActivity := lastSeen()
	request(http.MethodPost, "/write", origin, identity.SessionID, nil, cookie, http.StatusNoContent)
	if !newActivity.After(oldActivity) || !lastSeen().Equal(newActivity) {
		t.Fatal("expected activity to advance at most once within the update interval")
	}

	exec("update auth_sessions set last_seen_at = now() - interval '8 days' where id = $1", identity.SessionID)
	request(http.MethodGet, "/auth/session", "", "", nil, cookie, http.StatusUnauthorized)
	exec("update auth_sessions set last_seen_at = now(), expires_at = now() - interval '1 second' where id = $1", identity.SessionID)
	request(http.MethodGet, "/auth/session", "", "", nil, cookie, http.StatusUnauthorized)

	secondCookie, second := login(cookie)
	exec("update users set active = false where id = $1", userID)
	request(http.MethodGet, "/auth/session", "", "", nil, secondCookie, http.StatusUnauthorized)
	exec("update users set active = true where id = $1", userID)
	thirdCookie, third := login(secondCookie)
	request(http.MethodGet, "/auth/session", "", "", nil, secondCookie, http.StatusUnauthorized)
	request(http.MethodPost, "/auth/logout", origin, second.SessionID, nil, thirdCookie, http.StatusConflict)
	logout := request(http.MethodPost, "/auth/logout", origin, third.SessionID, nil, thirdCookie, http.StatusNoContent)
	if cookies := logout.Result().Cookies(); len(cookies) != 1 || cookies[0].MaxAge != -1 {
		t.Fatal("expected logout to clear the cookie")
	}
	request(http.MethodGet, "/auth/session", "", "", nil, thirdCookie, http.StatusUnauthorized)
}
