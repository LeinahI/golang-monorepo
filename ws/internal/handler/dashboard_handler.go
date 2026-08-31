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

func (h *DashboardHandler) Charts(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.Charts(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Dashboard charts retrieved.", data)
}

func (h *DashboardHandler) PrestigeTrend(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	data, err := h.svc.PrestigeTrend(r.Context(), period)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Prestige trend retrieved.", data)
}

func (h *DashboardHandler) ListPrestige(w http.ResponseWriter, r *http.Request) {
	rows, err := h.svc.ListPrestige(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Prestige passes retrieved.", rows)
}
