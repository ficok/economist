package httpx_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"api/internal/httpx"
	"api/internal/transaction"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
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

	tokens, err := httpx.NewTokenService(strings.Repeat("test", 8))
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.IssueAccessToken(t.Context(), httpx.SessionIdentity{UserID: 4})
	if err != nil {
		t.Fatal(err)
	}
	identity, err := tokens.ValidateAccessToken(t.Context(), token)
	if err != nil || identity.SessionID == "" {
		t.Fatalf("invalid session correlation: %+v, %v", identity, err)
	}

	router := chi.NewRouter()
	router.Use(httpx.AccessLog)
	router.Group(func(r chi.Router) {
		r.Use(httpx.Middleware(tokens))
		r.Mount("/api/transactions", transaction.NewHandler(
			transaction.NewService(transaction.NewRepository(pool)),
		).Routes())
	})

	const path = "/api/transactions"
	const requestID = "a8f989b281744e688891f75172a86d65"
	const clientID = "a93b80c7f0854acda5586952b9c74b2c"
	req := httptest.NewRequest(http.MethodPost, path+"?private=hidden-query", strings.NewReader(
		`{"type_id":1,"currency_id":941,"value":"123.4321","date":"2026-12-26"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Request-ID", requestID)
	req.Header.Set("X-Client-ID", clientID)

	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusInternalServerError || res.Header().Get("X-Request-ID") != requestID {
		t.Fatalf("response status %d, request ID %q", res.Code, res.Header().Get("X-Request-ID"))
	}

	for _, sensitive := range []string{token, "private database diagnostic", "123.4321", "hidden-query"} {
		if strings.Contains(output.String(), sensitive) {
			t.Fatal("log output contains sensitive input")
		}
	}

	logs := json.NewDecoder(&output)
	expected := []struct {
		component, operation, level, code string
	}{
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

func TestLegacyTokensRemainValidWithoutSessionCorrelation(t *testing.T) {
	secret := strings.Repeat("test", 8)
	tokens, err := httpx.NewTokenService(secret)
	if err != nil {
		t.Fatal(err)
	}
	oldToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject: "4", Issuer: "economist-api", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	identity, err := tokens.ValidateAccessToken(t.Context(), oldToken)
	if err != nil || identity.UserID != 4 || identity.SessionID != "" {
		t.Fatalf("legacy token identity = %+v, error = %v", identity, err)
	}
}
