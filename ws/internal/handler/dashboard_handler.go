package handler

import (
	"net/http"

	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type DashboardHandler struct {
	svc *service.DashboardService
}

func NewDashboardHandler(svc *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{svc: svc}
}

func (h *DashboardHandler) Stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.svc.Stats(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Dashboard stats retrieved.", stats)
}
