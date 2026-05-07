package transactions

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

func (h *Handler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req CreateTransactionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	// TODO:
	// extract user from context
	// extract idempotency key
	// call service

	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	// TODO
}

func (h *Handler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	// TODO
}
