package transaction

import (
	"api/internal/httpx"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type IService interface {
	Balance(ctx context.Context, userID int64, asOf string) (Balance, error)
	Search(ctx context.Context, userID int64, params SearchParams) ([]Transaction, error)
	Categories(ctx context.Context, userID int64) ([]string, error)
	Sources(ctx context.Context, userID int64) ([]Source, error)
	Add(ctx context.Context, userID int64, data CreateTransaction) (int64, error)
	Delete(ctx context.Context, userID, id int64) error
	ValidateCreateInput(ctx context.Context, data CreateTransaction) error
	ValidateSearchParams(ctx context.Context, params SearchParams) error
}

type Handler struct {
	service IService
}

func NewHandler(service IService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/balance", h.Balance)
	r.Get("/categories", h.Categories)
	r.Get("/sources", h.Sources)
	r.Post("/search", h.Search)
	r.Post("/", h.Add)
	r.Delete("/{id}", h.Delete)
	return r
}

func (h *Handler) Balance(w http.ResponseWriter, r *http.Request) {
	session, ok := httpx.SessionFromContext(r.Context())
	if !ok {
		httpx.WriteStatus(w, http.StatusUnauthorized)
		return
	}
	response, err := h.service.Balance(r.Context(), session.UserID, r.URL.Query().Get("as_of"))
	switch {
	case errors.Is(err, errInvalidBalanceDate):
		httpx.WriteJSON(w, http.StatusBadRequest, err.Error())
	case err != nil:
		httpx.WriteJSON(w, http.StatusInternalServerError, "could not load transaction balance")
	default:
		httpx.WriteJSON(w, http.StatusOK, response)
	}
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	session, ok := httpx.SessionFromContext(r.Context())
	if !ok {
		httpx.WriteStatus(w, http.StatusUnauthorized)
		return
	}
	var input SearchParams
	if !decodeInput(r.Body, &input) {
		httpx.WriteJSON(w, http.StatusBadRequest, "invalid search input")
		return
	}
	if err := h.service.ValidateSearchParams(r.Context(), input); err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	response, err := h.service.Search(r.Context(), session.UserID, input)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, "could not search transactions")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) Categories(w http.ResponseWriter, r *http.Request) {
	session, ok := httpx.SessionFromContext(r.Context())
	if !ok {
		httpx.WriteStatus(w, http.StatusUnauthorized)
		return
	}
	names, err := h.service.Categories(r.Context(), session.UserID)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, "could not load categories")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, names)
}

func (h *Handler) Sources(w http.ResponseWriter, r *http.Request) {
	session, ok := httpx.SessionFromContext(r.Context())
	if !ok {
		httpx.WriteStatus(w, http.StatusUnauthorized)
		return
	}
	sources, err := h.service.Sources(r.Context(), session.UserID)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, "could not load sources")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, sources)
}

func (h *Handler) Add(w http.ResponseWriter, r *http.Request) {
	session, ok := httpx.SessionFromContext(r.Context())
	if !ok {
		httpx.WriteStatus(w, http.StatusUnauthorized)
		return
	}
	var input CreateTransaction
	if !decodeInput(r.Body, &input) {
		httpx.WriteJSON(w, http.StatusBadRequest, "invalid transaction input")
		return
	}
	if err := h.service.ValidateCreateInput(r.Context(), input); err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := h.service.Add(r.Context(), session.UserID, input)
	if errors.Is(err, errSourceUnavailable) || errors.Is(err, errDebtPersonUnavailable) {
		httpx.WriteJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, "could not create transaction")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, id)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	session, ok := httpx.SessionFromContext(r.Context())
	if !ok {
		httpx.WriteStatus(w, http.StatusUnauthorized)
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 32)
	if err != nil || id <= 0 {
		httpx.WriteJSON(w, http.StatusBadRequest, "invalid transaction ID")
		return
	}
	err = h.service.Delete(r.Context(), session.UserID, id)
	if errors.Is(err, errNotFound) {
		httpx.WriteJSON(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, "could not delete transaction")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func decodeInput[T any](body io.Reader, input *T) bool {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	var decoded *T
	if err := decoder.Decode(&decoded); err != nil || decoded == nil {
		return false
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return false
	}
	*input = *decoded
	return true
}
