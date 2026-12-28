package httpx_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"api/internal/auth"
	"api/internal/httpx"
	"api/internal/transaction"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCreateFailureCorrelatesLogsAcrossAPILayers(t *testing.T) {
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	config, err := pgxpool.ParseConfig("postgres://test@localhost/test")
	if err != nil {
		t.Fatal(err)
	}
	// Fail pool acquisition with a database error without opening a network connection.
	config.BeforeConnect = func(context.Context, *pgx.ConnConfig) error {
		return &pgconn.PgError{Code: "08006", Message: "private database diagnostic"}
	}
	pool, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	identity := httpx.SessionIdentity{UserID: 4, SessionID: strings.Repeat("a", 32)}
	credential := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	authHandler := auth.NewHandler(auth.NewService(nil, loggingSessions{identity}, nil))

	router := chi.NewRouter()
	router.Use(httpx.AccessLog)
	router.Group(func(r chi.Router) {
		r.Use(authHandler.RequireSession)
		r.Mount("/api/transactions", transaction.NewHandler(
			transaction.NewService(transaction.NewRepository(pool), transaction.NewFrankfurter()),
		).Routes())
	})

	const path = "/api/transactions"
	const requestID = "a8f989b281744e688891f75172a86d65"
	const clientID = "a93b80c7f0854acda5586952b9c74b2c"
	req := httptest.NewRequest(http.MethodPost, path+"?private=hidden-query", strings.NewReader(
		`{"type_id":1,"currency_id":941,"value":"123.4321","date":"2026-12-26"}`))
	req.AddCookie(&http.Cookie{Name: "__Host-economist_session", Value: credential})
	req.Header.Set("X-Session-ID", identity.SessionID)
	req.Header.Set("X-Request-ID", requestID)
	req.Header.Set("X-Client-ID", clientID)

	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusInternalServerError || res.Header().Get("X-Request-ID") != requestID {
		t.Fatalf("response status %d, request ID %q", res.Code, res.Header().Get("X-Request-ID"))
	}

	for _, sensitive := range []string{credential, "private database diagnostic", "123.4321", "hidden-query"} {
		if strings.Contains(output.String(), sensitive) {
			t.Fatal("log output contains sensitive input")
		}
	}

	logs := json.NewDecoder(&output)
	expected := []struct {
		component, operation, level, code string
	}{
		{"auth.service", "authenticate", "INFO", ""},
		{"auth.middleware", "authenticate", "INFO", ""},
		{"transaction.service", "validate_create", "INFO", ""},
		{"transaction.repository", "create", "ERROR", "08006"},
		{"transaction.service", "create", "ERROR", "operation_failed"},
		{"http.handler", "request", "ERROR", ""},
	}
	for _, want := range expected {
		var record map[string]any
		if err := logs.Decode(&record); err != nil {
			t.Fatal(err)
		}
		if record["component"] != want.component || record["operation"] != want.operation || record["level"] != want.level {
			t.Errorf("unexpected record for %s %s: %v", want.component, want.operation, record)
		}
		if want.code != "" && record["error_code"] != want.code {
			t.Errorf("%s error_code = %v, want %s", want.component, record["error_code"], want.code)
		}
		if record["request_id"] != requestID || record["client_id"] != clientID ||
			record["session_id"] != identity.SessionID || record["user_id"] != float64(4) || record["time"] == nil {
			t.Errorf("missing correlation fields: %v", record)
		}
		if want.component == "http.handler" && (record["route"] != path || record["status"] != float64(500)) {
			t.Errorf("unexpected HTTP summary: %v", record)
		}
	}
}

type loggingSessions struct {
	identity httpx.SessionIdentity
}

func (r loggingSessions) Find(context.Context, []byte, string) (httpx.SessionIdentity, error) {
	return r.identity, nil
}

func (r loggingSessions) Create(context.Context, httpx.SessionIdentity, []byte, []byte) (time.Time, error) {
	panic("unexpected create")
}

func (r loggingSessions) Revoke(context.Context, string) error {
	panic("unexpected revoke")
}
