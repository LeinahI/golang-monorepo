package handler

import (
	"encoding/json"
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type CartHandler struct {
	svc *service.CartService
}

func NewCartHandler(svc *service.CartService) *CartHandler {
	return &CartHandler{svc: svc}
}

func (h *CartHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := domain.UserFromContext(r.Context())
	if !ok {
		response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
		return
	}
	items, err := h.svc.List(r.Context(), claims.UserID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Cart retrieved.", items)
}

func (h *CartHandler) Sync(w http.ResponseWriter, r *http.Request) {
	claims, ok := domain.UserFromContext(r.Context())
	if !ok {
		response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
		return
	}
	var in domain.SyncCartInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}
	items, err := h.svc.Sync(r.Context(), claims.UserID, in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Cart updated.", items)
}
