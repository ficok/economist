package transaction_test

import (
	"api/internal/auth"
	"api/internal/httpx"
	"api/internal/transaction"
	"api/internal/user"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestTransactionOwnership(t *testing.T) {
	databaseURL := os.Getenv("TEST_DB_URL")
	if databaseURL == "" {
		t.Skip("TEST_DB_URL is not set")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	var personID int64
	err = pool.QueryRow(ctx, "insert into persons (name, surname) values ('Transaction', 'Test') returning id").
		Scan(&personID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "delete from persons where id = $1", personID); err != nil {
			t.Error(err)
		}
	})

	hash := auth.NewArgon2Hasher()
	users := user.NewRepository(pool)
	authHandler := auth.NewHandler(auth.NewService(users, auth.NewSessionRepository(pool), hash))
	originGuard, err := httpx.RequireOrigin("https://economist.example")
	if err != nil {
		t.Fatal(err)
	}
	router := chi.NewRouter()
	router.Use(originGuard)
	router.Mount("/auth", authHandler.Routes())
	router.Group(func(r chi.Router) {
		r.Use(authHandler.RequireSession)
		r.Mount("/transactions", transaction.NewHandler(transaction.NewService(transaction.NewRepository(pool))).Routes())
	})

	type session struct {
		cookie *http.Cookie
		id     string
	}

	const password = "ownership-test-password"
	passwordHash, err := hash.Hash(password)
	if err != nil {
		t.Fatal(err)
	}

	createAccount := func(name string, linkedPerson *int64) (session, int64) {
		t.Helper()
		username := fmt.Sprintf("transaction-%s-%d", name, time.Now().UnixNano())
		id, err := users.Add(ctx, user.CreateUser{
			User:     user.User{Username: username, PersonID: linkedPerson},
			Password: passwordHash,
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := pool.Exec(ctx, "delete from transactions where user_id = $1", id); err != nil {
				t.Error(err)
			}
			if _, err := pool.Exec(ctx, "delete from users where id = $1", id); err != nil {
				t.Error(err)
			}
		})
		body, err := json.Marshal(auth.LoginRequest{Username: username, Password: password})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(string(body)))
		req.Header.Set("Origin", "https://economist.example")
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != http.StatusOK || len(res.Result().Cookies()) != 1 {
			t.Fatalf("login status %d, want 200 and a session cookie", res.Code)
		}
		var identity httpx.SessionIdentity
		if err := json.Unmarshal(res.Body.Bytes(), &identity); err != nil || identity.UserID != id || identity.SessionID == "" {
			t.Fatalf("unexpected session identity: %+v, %v", identity, err)
		}
		return session{cookie: res.Result().Cookies()[0], id: identity.SessionID}, id
	}

	owner, ownerID := createAccount("owner", &personID)
	other, _ := createAccount("other", &personID)
	unlinked, _ := createAccount("unlinked", nil)

	request := func(method, path, body string, authSession session, status int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, "/transactions"+path, strings.NewReader(body))
		req.Header.Set("Origin", "https://economist.example")
		if authSession.cookie != nil {
			req.AddCookie(authSession.cookie)
			req.Header.Set("X-Session-ID", authSession.id)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		if response.Code != status {
			t.Fatalf("%s %s returned %d, want %d: %s", method, path, response.Code, status, response.Body)
		}
		return response.Body.Bytes()
	}

	create := func(token session) int64 {
		t.Helper()
		body := request(http.MethodPost, "", `{"type_id":1,"currency_id":941,"value":"12.3401","date":"2026-12-26"}`, token, http.StatusCreated)
		var id int64
		if err := json.Unmarshal(body, &id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	assertOwned := func(token session, id int64) {
		t.Helper()
		body := request(http.MethodPost, "/search", "{}", token, http.StatusOK)
		var rows []transaction.Transaction
		if err := json.Unmarshal(body, &rows); err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 || rows[0].ID != id {
			t.Fatalf("expected only transaction %d, got %s", id, body)
		}
	}

	request(http.MethodPost, "/search", "{}", session{}, http.StatusUnauthorized)
	id := create(owner)
	request(http.MethodPost, "/search", "{}", session{cookie: other.cookie, id: owner.id}, http.StatusConflict)
	assertOwned(other, create(other))
	assertOwned(unlinked, create(unlinked))
	path := fmt.Sprintf("/%d", id)
	request(http.MethodPost, "/search", fmt.Sprintf(`{"user_id":%d}`, ownerID), other, http.StatusBadRequest)
	request(http.MethodPost, "", fmt.Sprintf(`{"user_id":%d,"type_id":1,"currency_id":941,"value":"1","date":"2026-12-26"}`, ownerID), other, http.StatusBadRequest)
	request(http.MethodDelete, path, "", other, http.StatusNotFound)
	assertOwned(owner, id)
	request(http.MethodDelete, path, "", owner, http.StatusNoContent)
	if body := request(http.MethodPost, "/search", "{}", owner, http.StatusOK); string(body) != "[]\n" {
		t.Fatalf("expected an empty ledger after deletion, got %s", body)
	}
}
