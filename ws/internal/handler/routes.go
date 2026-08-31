/* Note: Go 1.22+ ServeMux accepts Handle for http.Handler (middleware chains) and HandleFunc for plain handlers. */
package handler

import (
	"database/sql"
	"net/http"

	"golang-monorepo/internal/auth"
	"golang-monorepo/internal/config"
	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/middleware"
	"golang-monorepo/internal/repository"
	"golang-monorepo/internal/service"
)

func NewRouter(cfg *config.Config, db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /up", Health(db))

	jwtSvc := auth.NewJWTService(cfg.JWTSecret, cfg.JWTTTLHours)

	userRepo := repository.NewUserRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	productRepo := repository.NewProductRepository(db)

	authSvc := service.NewAuthService(userRepo, jwtSvc, cfg)
	productSvc := service.NewProductService(productRepo)
	categorySvc := service.NewCategoryService(categoryRepo, productRepo)

	authHandler := NewAuthHandler(authSvc)
	products := NewProductHandler(productSvc)
	categories := NewCategoryHandler(categorySvc)

	authenticate := middleware.Authenticate(jwtSvc)
	staffOnly := middleware.RequireRoles(domain.RoleCashier, domain.RoleSuperAdmin)

	// Auth (public)
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.Handle("GET /api/v1/auth/me", Chain(http.HandlerFunc(authHandler.Me), authenticate))

	// Products — reads public, writes staff-only
	mux.HandleFunc("GET /api/v1/products", products.List)
	mux.HandleFunc("GET /api/v1/products/{id}", products.Get)
	mux.Handle("POST /api/v1/products", Chain(http.HandlerFunc(products.Create), authenticate, staffOnly))
	mux.Handle("PATCH /api/v1/products/{id}", Chain(http.HandlerFunc(products.Update), authenticate, staffOnly))
	mux.Handle("DELETE /api/v1/products/{id}", Chain(http.HandlerFunc(products.Delete), authenticate, staffOnly))

	// Categories — read-only (CRUD in Step 07)
	mux.HandleFunc("GET /api/v1/categories", categories.List)
	mux.HandleFunc("GET /api/v1/categories/{slug}/products", categories.Products)

	var h http.Handler = mux
	h = middleware.Logging(h)
	h = middleware.CORS(cfg, h)
	return h

}
