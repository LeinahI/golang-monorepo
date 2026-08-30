package handler

import (
	"encoding/json"
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type ProductHandler struct {
	svc *service.ProductService
}

func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := domain.ListProductsFilter{
		CategorySlug: r.URL.Query().Get("category_slug"),
		Query:        r.URL.Query().Get("q"),
	}

	products, err := h.svc.List(r.Context(), filter)
	if err != nil {
		response.FromError(w, err)
		return
	}

	if products == nil {
		products = []domain.Product{}
	}

	response.OK(w, "Products retrieved.", products)
}

func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	product, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Product retrieved.", product)
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in domain.CreateProductInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	product, err := h.svc.Create(r.Context(), in)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Created(w, "Product created.", product)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var in domain.UpdateProductInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	product, err := h.svc.Update(r.Context(), id, in)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Product updated.", product)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.svc.Delete(r.Context(), id); err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Product deleted.", nil)
}
