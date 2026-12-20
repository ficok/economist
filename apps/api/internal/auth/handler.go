package auth

import (
	"api/internal/httpx"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	authService Service
}

func NewHandler(service Service) *Handler {
	return &Handler{authService: service}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/login", h.Login)
	r.Post("/changePassword", h.ChangePassword)
	r.Post("/forgotPassword", h.ForgotPassword)
	return r
}

func (s *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var input LoginRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		httpx.WriteStatus(w, http.StatusBadRequest)
		fmt.Println(fmt.Errorf("json decoding: %w", err))
	}

	token, err := s.authService.Login(r.Context(), input)
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	if token == "" {
		httpx.WriteStatus(w, http.StatusUnauthorized)
		return
	}

	httpx.AppendToken(w, token)
}

func (s *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {

}

func (s *Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {

}
