package handler

import (
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type CategoryHandler struct {
	svc *service.CategoryService
}

func NewCategoryHandler(svc *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{svc: svc}
}

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	categories, err := h.svc.List(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Categories retrieved.", categories)
}

func (h *CategoryHandler) Products(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	params := parsePageParams(r)

	result, err := h.svc.ProductsBySlug(
		r.Context(),
		slug,
		params.Page,
		params.PerPage,
		r.URL.Query().Get("q"),
	)
	if err != nil {
		response.FromError(w, err)
		return
	}

	if result.Items == nil {
		result.Items = []domain.Product{}
	}

	response.OK(w, "Products retrieved.", result)
}
