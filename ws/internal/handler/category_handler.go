package handler

import (
	"encoding/json"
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
	if categories == nil {
		categories = []domain.Category{}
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

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in domain.CreateCategoryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	category, err := h.svc.Create(r.Context(), in)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Created(w, "Category created.", category)
}

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var in domain.UpdateCategoryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	category, err := h.svc.Update(r.Context(), id, in)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Category updated.", category)
}

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.svc.Delete(r.Context(), id); err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Category deleted.", nil)
}
