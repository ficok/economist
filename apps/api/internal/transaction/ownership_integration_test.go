package transaction_test

import (
	"api/internal/auth"
	"api/internal/httpx"
	"api/internal/transaction"
	"api/internal/user"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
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
	rates := &fixedRates{}
	router := chi.NewRouter()
	router.Use(originGuard)
	router.Mount("/auth", authHandler.Routes())
	router.Group(func(r chi.Router) {
		r.Use(authHandler.RequireSession)
		r.Mount("/transactions", transaction.NewHandler(transaction.NewService(transaction.NewRepository(pool), rates)).Routes())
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
			if _, err := pool.Exec(ctx, "delete from categories where user_id = $1", id); err != nil {
				t.Error(err)
			}
			if _, err := pool.Exec(ctx, "delete from sources where user_id = $1", id); err != nil {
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
	other, otherID := createAccount("other", &personID)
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

	const balancePath = "/balance?as_of=2026-12-28"
	request(http.MethodGet, balancePath, "", session{}, http.StatusUnauthorized)
	request(http.MethodGet, "/balance?as_of=2026-02-30", "", owner, http.StatusBadRequest)
	checkBalance := func(token session) transaction.Balance {
		t.Helper()
		body := request(http.MethodGet, balancePath, "", token, http.StatusOK)
		var balance transaction.Balance
		if err := json.Unmarshal(body, &balance); err != nil {
			t.Fatal(err)
		}
		return balance
	}

	empty := checkBalance(owner)
	if empty.Currencies != (transaction.CurrencyBalances{RSD: "0", EUR: "0", USD: "0"}) ||
		empty.TotalRSD == nil || *empty.TotalRSD != "0.00" || rates.calls != 0 {
		t.Fatalf("expected empty balances without an exchange-rate request, got %+v", empty)
	}

	for _, body := range []string{
		`{"type_id":1,"currency_id":941,"value":"999999999999999.9999","date":"2026-11-30"}`,
		`{"type_id":1,"currency_id":941,"value":"0.1001","date":"2026-12-01"}`,
		`{"type_id":2,"currency_id":941,"value":"0.2001","date":"2026-12-02"}`,
		`{"type_id":1,"currency_id":978,"value":"10.1234","date":"2026-12-02"}`,
		`{"type_id":2,"currency_id":978,"value":"2.0001","date":"2026-12-02"}`,
		`{"type_id":2,"currency_id":840,"value":"3.0001","date":"2026-12-28"}`,
		`{"type_id":1,"currency_id":941,"value":"100","date":"2026-12-29"}`,
	} {
		request(http.MethodPost, "", body, owner, http.StatusCreated)
	}

	balance := checkBalance(owner)
	expectedCurrencies := transaction.CurrencyBalances{RSD: "999999999999999.8999", EUR: "8.1233", USD: "-3.0001"}
	if balance.Currencies != expectedCurrencies || balance.TotalRSD == nil || *balance.TotalRSD != "1000000000000625.20" ||
		len(balance.Rates) != 2 || balance.Rates[0].Date != "2026-12-28" || rates.calls != 2 {
		t.Fatalf("unexpected owner balance: %+v, rates requested: %d", balance, rates.calls)
	}
	if otherBalance := checkBalance(other); otherBalance.Currencies.RSD != "12.3401" {
		t.Fatalf("unexpected balance for another account: %+v", otherBalance)
	}

	rates.unavailable = true
	if offline := checkBalance(owner); offline.Currencies != expectedCurrencies || offline.TotalRSD != nil {
		t.Fatalf("expected original currency balances during provider outage, got %+v", offline)
	}

	t.Run("expense categories", func(t *testing.T) {
		const expense = `{"type_id":2,"currency_id":941,"value":"5","date":"2026-12-30","category_names":[" Movies ","movies","Snacks"]}`
		request(http.MethodGet, "/categories", "", session{}, http.StatusUnauthorized)
		request(http.MethodPost, "", strings.Replace(expense, `"type_id":2`, `"type_id":1`, 1), owner, http.StatusBadRequest)
		request(http.MethodPost, "", expense, owner, http.StatusCreated)
		request(http.MethodPost, "", strings.Replace(expense, `[" Movies ","movies","Snacks"]`, `["MOVIES"]`, 1), owner, http.StatusCreated)
		request(http.MethodPost, "", strings.Replace(expense, `[" Movies ","movies","Snacks"]`, `["movies"]`, 1), other, http.StatusCreated)

		assertCategories := func(token session, want []string) {
			t.Helper()
			body := request(http.MethodGet, "/categories", "", token, http.StatusOK)
			var names []string
			if err := json.Unmarshal(body, &names); err != nil || !slices.Equal(names, want) {
				t.Fatalf("categories: got %s, want %v, error %v", body, want, err)
			}
		}
		assertCategories(owner, []string{"Movies", "Snacks"})
		assertCategories(other, []string{"movies"})

		var rows []transaction.Transaction
		body := request(http.MethodPost, "/search", `{"date_from":"2026-12-30"}`, owner, http.StatusOK)
		if err := json.Unmarshal(body, &rows); err != nil || len(rows) != 2 ||
			!slices.Equal(rows[0].Categories, []string{"Movies"}) ||
			!slices.Equal(rows[1].Categories, []string{"Movies", "Snacks"}) {
			t.Fatalf("expected two expenses with attached categories, got %s, error %v", body, err)
		}

		if _, err := pool.Exec(ctx, `insert into transaction_categories (transaction_id, category_id, user_id)
			select $1, id, $2 from categories where user_id = $3`, rows[0].ID, ownerID, otherID); err == nil {
			t.Fatal("expected the database to reject another account's category")
		}

		repo := transaction.NewRepository(pool)
		if _, err := repo.Add(ctx, ownerID, transaction.CreateTransaction{
			TypeID: transaction.Income, CurrencyID: transaction.RSD, Value: "1",
			Date: "2026-12-31", CategoryNames: []string{"Rollback"},
		}); err == nil {
			t.Fatal("expected the database to reject an income with a category")
		}
		assertCategories(owner, []string{"Movies", "Snacks"})
		if body := request(http.MethodPost, "/search", `{"date_from":"2026-12-31"}`, owner, http.StatusOK); string(body) != "[]\n" {
			t.Fatalf("expected the failed transaction to roll back, got %s", body)
		}
	})
	t.Run("debt transactions", func(t *testing.T) {
		const date = "2027-01-04"
		const expense = `{"type_id":2,"currency_id":978,"value":"100","date":"%s","category_names":["Loan"],"debt_person_id":%d}`
		const income = `{"type_id":1,"currency_id":978,"value":"30","date":"%s","debt_person_id":%d}`
		request(http.MethodPost, "", fmt.Sprintf(expense, date, personID), owner, http.StatusCreated)
		request(http.MethodPost, "", fmt.Sprintf(income, date, personID), owner, http.StatusCreated)
		request(http.MethodPost, "", fmt.Sprintf(income, date, 0), owner, http.StatusBadRequest)

		search := fmt.Sprintf(`{"date_from":%q,"date_to":%q}`, date, date)
		body := request(http.MethodPost, "/search", search, owner, http.StatusOK)
		var rows []transaction.Transaction
		if err := json.Unmarshal(body, &rows); err != nil || len(rows) != 2 ||
			rows[0].TypeID != transaction.Income || rows[1].TypeID != transaction.Expense ||
			!slices.Equal(rows[1].Categories, []string{"Loan"}) {
			t.Fatalf("expected an income and an expense with debt, got %s, error %v", body, err)
		}
		for _, row := range rows {
			if row.DebtPersonID == nil || *row.DebtPersonID != personID ||
				row.DebtPersonName == nil || *row.DebtPersonName != "Transaction Test" {
				t.Fatalf("expected the linked person on each transaction, got %s", body)
			}
		}
		if body := request(http.MethodPost, "/search", search, other, http.StatusOK); string(body) != "[]\n" {
			t.Fatalf("expected debt entries to be private to the account, got %s", body)
		}

		if _, err := pool.Exec(ctx, "insert into debts (transaction_id, person_id) values ($1, $2)", rows[0].ID, personID); err == nil {
			t.Fatal("expected the database to reject a second debt link")
		}
		if _, err := pool.Exec(ctx, "update persons set deleted = true, deleted_at = now() where id = $1", personID); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := pool.Exec(ctx, "update persons set deleted = false, deleted_at = null where id = $1", personID); err != nil {
				t.Error(err)
			}
		})
		failed := strings.Replace(fmt.Sprintf(expense, date, personID), `"Loan"`, `"Failed debt"`, 1)
		request(http.MethodPost, "", failed, owner, http.StatusBadRequest)
		if bodyAfter := request(http.MethodPost, "/search", search, owner, http.StatusOK); string(bodyAfter) != string(body) {
			t.Fatalf("expected unchanged debt history after the person was deleted and the new expense rolled back, got %s", bodyAfter)
		}
		if body := request(http.MethodGet, "/categories", "", owner, http.StatusOK); strings.Contains(string(body), "Failed debt") {
			t.Fatalf("expected the category from the failed debt transaction to roll back, got %s", body)
		}
	})

	t.Run("income sources", func(t *testing.T) {
		const income = `{"type_id":1,"currency_id":941,"value":"5","date":"2027-01-02","source":%s}`
		const named = `{"name":" Acme "}`
		person := fmt.Sprintf(`{"person_id":%d}`, personID)
		request(http.MethodGet, "/sources", "", session{}, http.StatusUnauthorized)
		request(http.MethodPost, "", strings.Replace(fmt.Sprintf(income, named), `"type_id":1`, `"type_id":2`, 1), owner, http.StatusBadRequest)
		request(http.MethodPost, "", fmt.Sprintf(income, fmt.Sprintf(`{"name":"Acme","person_id":%d}`, personID)), owner, http.StatusBadRequest)
		request(http.MethodPost, "", fmt.Sprintf(income, named), owner, http.StatusCreated)
		request(http.MethodPost, "", fmt.Sprintf(income, `{"name":"ACME"}`), owner, http.StatusCreated)
		request(http.MethodPost, "", fmt.Sprintf(income, person), owner, http.StatusCreated)
		request(http.MethodPost, "", fmt.Sprintf(income, person), owner, http.StatusCreated)
		request(http.MethodPost, "", fmt.Sprintf(income, `{"name":"acme"}`), other, http.StatusCreated)

		assertSources := func(token session, want []string) []transaction.Source {
			t.Helper()
			body := request(http.MethodGet, "/sources", "", token, http.StatusOK)
			var sources []transaction.Source
			if err := json.Unmarshal(body, &sources); err != nil || len(sources) != len(want) {
				t.Fatalf("sources: got %s, want %v, error %v", body, want, err)
			}
			for i, source := range sources {
				if source.Name != want[i] {
					t.Fatalf("sources: got %s, want %v", body, want)
				}
			}
			return sources
		}
		sources := assertSources(owner, []string{"Acme", "Transaction Test"})
		if sources[0].PersonID != nil || sources[1].PersonID == nil || *sources[1].PersonID != personID {
			t.Fatalf("unexpected source identities: %+v", sources)
		}
		assertSources(other, []string{"acme"})

		assertIncomeSources := func() {
			t.Helper()
			body := request(http.MethodPost, "/search", `{"date_from":"2027-01-02","date_to":"2027-01-02"}`, owner, http.StatusOK)
			var rows []transaction.Transaction
			want := []string{"Transaction Test", "Transaction Test", "Acme", "Acme"}
			if err := json.Unmarshal(body, &rows); err != nil || len(rows) != len(want) {
				t.Fatalf("unexpected incomes: %s, error %v", body, err)
			}
			for i, row := range rows {
				if row.SourceName == nil || *row.SourceName != want[i] {
					t.Fatalf("expected sources %v, got %s", want, body)
				}
			}
		}
		assertIncomeSources()

		if _, err := pool.Exec(ctx, `insert into transaction_sources (transaction_id, source_id, user_id)
			select transactions.id, sources.id, transactions.user_id
			from transactions cross join sources
			where transactions.user_id = $1 and sources.user_id = $2
				and transactions.type_id = 1 and transactions.date < '2027-01-02'
			limit 1`, ownerID, otherID); err == nil {
			t.Fatal("expected the database to reject another account's source")
		}
		if _, err := pool.Exec(ctx, `insert into transaction_sources (transaction_id, source_id, user_id)
			select transactions.id, sources.id, transactions.user_id
			from transactions join sources using (user_id)
			where transactions.user_id = $1 and transactions.type_id = 2
			limit 1`, ownerID); err == nil {
			t.Fatal("expected the database to reject a source on an expense")
		}
		if _, err := pool.Exec(ctx, `insert into transaction_sources (transaction_id, source_id, user_id)
			select transaction_sources.transaction_id, sources.id, sources.user_id
			from transaction_sources join sources using (user_id)
			where sources.user_id = $1 and sources.id <> transaction_sources.source_id
			limit 1`, ownerID); err == nil {
			t.Fatal("expected the database to reject a second source")
		}

		if _, err := pool.Exec(ctx, "update persons set deleted = true, deleted_at = now() where id = $1", personID); err != nil {
			t.Fatal(err)
		}
		request(http.MethodPost, "", fmt.Sprintf(income, person), owner, http.StatusBadRequest)
		assertSources(owner, []string{"Acme"})
		assertIncomeSources()
	})
}

type fixedRates struct {
	calls       int
	unavailable bool
}

func (f *fixedRates) RateToRSD(_ context.Context, currency string) (transaction.ExchangeRate, error) {
	f.calls++
	if f.unavailable {
		return transaction.ExchangeRate{}, errors.New("rate provider unavailable")
	}
	values := map[string]string{"EUR": "117.6486", "USD": "110.1269"}
	return transaction.ExchangeRate{Value: values[currency], Date: "2026-12-28"}, nil
}
