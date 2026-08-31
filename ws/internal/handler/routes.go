package handler

import (
	"database/sql"
	"net/http"

	"golang-monorepo/internal/config"
	"golang-monorepo/internal/middleware"
	"golang-monorepo/internal/repository"
	"golang-monorepo/internal/service"
)

func NewRouter(cfg *config.Config, db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /up", Health(db))

	categoryRepo := repository.NewCategoryRepository(db)
	productRepo := repository.NewProductRepository(db)

	productSvc := service.NewProductService(productRepo)
	categorySvc := service.NewCategoryService(categoryRepo, productRepo)

	products := NewProductHandler(productSvc)
	categories := NewCategoryHandler(categorySvc)

	// Products API
	mux.HandleFunc("GET /api/v1/products", products.List)
	mux.HandleFunc("GET /api/v1/products/{id}", products.Get)
	mux.HandleFunc("POST /api/v1/products", products.Create)
	mux.HandleFunc("PATCH /api/v1/products/{id}", products.Update)
	mux.HandleFunc("DELETE /api/v1/products/{id}", products.Delete)

	// Categories API
	mux.HandleFunc("GET /api/v1/categories", categories.List)
	mux.HandleFunc("GET /api/v1/categories/{slug}/products", categories.Products)

	var h http.Handler = mux
	h = middleware.Logging(h)
	h = middleware.CORS(cfg, h)
	return h

}
