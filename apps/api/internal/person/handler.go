package person

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/ficok/economist/apps/api/internal/httpx"
)

type IRepository interface {
	Search(ctx context.Context, params SearchParams) ([]Person, error)
	Add(ctx context.Context, data Person) (int64, error)
	Delete(ctx context.Context, ID int64) error
}

type Handler struct {
	repo IRepository
}

func NewHandler(repo IRepository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	params := SearchParams{
		Page:     1,
		PageSize: 20,
	}

	if name := query.Get("name"); name != "" {
		params.Name = &name
	}

	if surname := query.Get("surname"); surname != "" {
		params.Surname = &surname
	}

	if page := query.Get("page"); page != "" {
		value, err := strconv.Atoi(page)
		if err != nil || value < 1 {
			http.Error(w, "inavlid page", http.StatusBadRequest)
			return
		}
		params.Page = value
	}

	if pageSize := query.Get("page_size"); pageSize != "" {
		value, err := strconv.Atoi(pageSize)
		if err != nil || value > 100 {
			http.Error(w, "invalid page_size", http.StatusBadRequest)
			return
		}
		params.PageSize = value
	}

	persons, err := h.repo.Search(r.Context(), params)
	if err != nil {
		http.Error(w, "falied to search persons", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(persons); err != nil {
		// the response may alraedy have been partiall written??
		return
	}
}

func (h *Handler) Add(w http.ResponseWriter, r *http.Request) {
	var input Person

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"invalid_json",
			"request body must contain valid person json",
		)
		return
	}

	id, err := h.repo.Add(r.Context(), input)
	if err != nil {
		httpx.WriteError(
			w,
			http.StatusInternalServerError,
			"internal_error",
			"failed to add person",
		)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, map[string]any{
		"id":      id,
		"name":    input.Name,
		"surname": input.Surname,
	})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 0 {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"invalid_id",
			"id must be a positive integer",
		)
		return
	}

	err = h.repo.Delete(r.Context(), id)
	if err != nil {
		httpx.WriteError(
			w,
			http.StatusInternalServerError,
			"internal_error",
			"failed to delete a person",
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
