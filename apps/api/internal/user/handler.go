package user

import (
	"api/internal/httpx"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type IService interface {
	Search(ctx context.Context, params SearchParams) ([]User, error)
	Add(ctx context.Context, data CreateUser) (int64, error)
	Delete(ctx context.Context, ID int64) error

	ValidateCreateInput(data CreateUser) error
	ValidateSearchParams(data SearchParams) error
}

type Handler struct {
	service IService
}

func NewHandler(service IService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/search", h.Search)
	r.Post("/", h.Add)
	r.Delete("/{id}", h.Delete)
	return r
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	var input SearchParams
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		httpx.WriteStatus(w, http.StatusBadRequest)
		fmt.Println(fmt.Errorf("json decoding: %w", err))
		return
	}

	if err := h.service.ValidateSearchParams(input); err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, err)
		return
	}

	response, err := h.service.Search(r.Context(), input)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	httpx.WriteJSON(w, http.StatusOK, response)

}

func (h *Handler) Add(w http.ResponseWriter, r *http.Request) {
	var input CreateUser

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println(fmt.Errorf("json decode: %w", err))
		return
	}

	if err := h.service.ValidateCreateInput(input); err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, err.Error())
		fmt.Println(fmt.Errorf("input validation: %w", err))
	}

	response, err := h.service.Add(r.Context(), input)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, err.Error())
		fmt.Println(fmt.Errorf("saving to database: %w", err))
	}

	httpx.WriteJSON(w, http.StatusCreated, response)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 0 {
		httpx.WriteJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	err = h.service.Delete(r.Context(), id)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
