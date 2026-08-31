package handler

import (
	"encoding/json"
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := domain.UserFromContext(r.Context())
	if !ok {
		response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
		return
	}

	var in domain.CreateOrderInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	result, err := h.svc.Create(r.Context(), claims.UserID, in)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Created(w, "Order created.", result)
}

func (h *OrderHandler) Get(w http.ResponseWriter, r *http.Request) {
	orderNumber := r.PathValue("order_number")

	order, err := h.svc.GetByOrderNumber(r.Context(), orderNumber)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Order retrieved.", order)
}

func (h *OrderHandler) ConfirmPayment(w http.ResponseWriter, r *http.Request) {
	orderNumber := r.PathValue("order_number")

	order, err := h.svc.ConfirmPayment(r.Context(), orderNumber)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Payment confirmed.", order)
}

func (h *OrderHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	orderNumber := r.PathValue("order_number")
	order, err := h.svc.Cancel(r.Context(), orderNumber)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Order cancelled.", order)
}

func (h *OrderHandler) ListAdmin(w http.ResponseWriter, r *http.Request) {
	status := domain.OrderStatus(r.URL.Query().Get("status"))
	summaries, err := h.svc.ListAdmin(r.Context(), status)
	if err != nil {
		response.FromError(w, err)
		return
	}
	if summaries == nil {
		summaries = []domain.OrderSummary{}
	}
	response.OK(w, "Orders retrieved.", summaries)
}
