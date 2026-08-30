package handler

import (
	"database/sql"
	"net/http"

	"golang-monorepo/internal/config"
	"golang-monorepo/internal/repository"
	"golang-monorepo/internal/service"
)

func NewRouter(cfg *config.Config, db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /up", Health(db))

	// Products API
	productRepo := repository.NewProductRepository(db)
	productSvc := service.NewProductService(productRepo)
	products := NewProductHandler(productSvc)

	mux.HandleFunc("GET /api/v1/products", products.List)
	mux.HandleFunc("GET /api/v1/products/{id}", products.Get)
	mux.HandleFunc("POST /api/v1/products", products.Create)
	mux.HandleFunc("PATCH /api/v1/products/{id}", products.Update)
	mux.HandleFunc("DELETE /api/v1/products/{id}", products.Delete)
	return mux
}
