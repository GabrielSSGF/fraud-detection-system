package auth

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Register(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	// TODO: call service

	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) Login(
	w http.ResponseWriter,
	r *http.Request,
) {
	// TODO
}

func (h *Handler) Refresh(
	w http.ResponseWriter,
	r *http.Request,
) {
	// TODO
}

func (h *Handler) Logout(
	w http.ResponseWriter,
	r *http.Request,
) {
	// TODO
}

func (h *Handler) Me(
	w http.ResponseWriter,
	r *http.Request,
) {
	// TODO
}
