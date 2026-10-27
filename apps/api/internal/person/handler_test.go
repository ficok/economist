package person

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

type fakeIRepository struct {
	persons   []Person
	err       error
	params    SearchParams
	called    bool
	added     Person
	addID     int64
	deletedID int64
}

func (f *fakeIRepository) Search(
	_ context.Context,
	params SearchParams,
) ([]Person, error) {
	f.called = true
	f.params = params
	return f.persons, f.err
}
func (f *fakeIRepository) Add(_ context.Context, data Person) (int64, error) {
	f.added = data
	return f.addID, f.err
}
func (f *fakeIRepository) Delete(_ context.Context, ID int64) error {
	f.deletedID = ID
	return f.err
}

func TestHandlerSearchReturnsPersons(t *testing.T) {
	name := "Ana"
	surname := "Petrovic"
	createdAt := time.Date(2026, 10, 27, 10, 0, 0, 0, time.UTC)

	repo := &fakeIRepository{
		persons: []Person{
			{
				ID:        1,
				Name:      name,
				Surname:   surname,
				CreatedAt: createdAt,
			},
		},
	}

	handler := NewHandler(repo)
	req := httptest.NewRequest(
		http.MethodGet,
		"/api/persons?name=Ana&surname=Petrovic&page=2&page_size=10",
		nil,
	)

	rec := httptest.NewRecorder()
	handler.Search(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if !repo.called {
		t.Fatal("expected repository to be called")
	}

	if repo.params.Name == nil || *repo.params.Name != "Ana" {
		t.Fatalf("unexpected name param: %v", repo.params.Name)
	}

	if repo.params.Surname == nil || *repo.params.Surname != "Petrovic" {
		t.Fatalf("unexpected surname param: %v", repo.params.Surname)
	}

	if repo.params.Page != 2 || repo.params.PageSize != 10 {
		t.Fatalf(
			"expected page=2 and page_size=10, got page=%d page_size=%d",
			repo.params.Page,
			repo.params.PageSize,
		)
	}

	var got []Person
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if !reflect.DeepEqual(got, repo.persons) {
		t.Fatalf("unexpected response: git %#v, want %#v", got, repo.persons)
	}
}

func TestHandlerSearchRejectsInvalidPage(t *testing.T) {
	repo := &fakeIRepository{}
	handler := NewHandler(repo)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/persons?page=abc",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Search(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if repo.called {
		t.Fatal("repository should not be called for invalid input")
	}
}

func TestHandlerSearchReturnsInternalServerError(t *testing.T) {
	repo := &fakeIRepository{
		err: errors.New("database unavailable"),
	}
	handler := NewHandler(repo)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/persons",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.Search(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			rec.Code,
		)
	}
}

func TestHandlerAdd(t *testing.T) {
	repo := &fakeIRepository{addID: 42}
	handler := NewHandler(repo)

	body := strings.NewReader(`{"name":"Ada","surname":"Lovelace"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/persons", body)
	rec := httptest.NewRecorder()

	handler.Add(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var got map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if got["id"] != float64(42) {
		t.Errorf("expected ID 42, got %v", got["id"])
	}
	if got["name"] != "Ada" {
		t.Errorf("expected name Ada, got %v", got["name"])
	}
	if got["surname"] != "Lovelace" {
		t.Errorf("expected surname Lovelace, got %v", got["surname"])
	}

	if repo.added.Name != "Ada" || repo.added.Surname != "Lovelace" {
		t.Errorf("unexpected person passed to repository: %+v", repo.added)
	}
}

func TestHandlerDelete(t *testing.T) {
	repo := &fakeIRepository{}
	handler := NewHandler(repo)

	req := httptest.NewRequest(http.MethodDelete, "/api/persons/42", nil)
	req.SetPathValue("id", "42")
	rec := httptest.NewRecorder()

	handler.Delete(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d: %s", rec.Code, rec.Body.String())
	}
	if repo.deletedID != 42 {
		t.Errorf("expected repository to delete ID 42, got %d", repo.deletedID)
	}
}
