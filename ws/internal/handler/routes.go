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
	permRepo := repository.NewPermissionRepository(db)

	authSvc := service.NewAuthService(userRepo, permRepo, jwtSvc, cfg)
	productSvc := service.NewProductService(productRepo)
	categorySvc := service.NewCategoryService(categoryRepo, productRepo)

	authHandler := NewAuthHandler(authSvc)
	products := NewProductHandler(productSvc)
	categories := NewCategoryHandler(categorySvc)

	authenticate := middleware.Authenticate(jwtSvc, permRepo)

	perm := func(resource domain.Resource, action domain.Action) func(http.Handler) http.Handler {
		return middleware.RequirePermission(resource, action)
	}

	// Auth
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.Handle("GET /api/v1/auth/me", Chain(http.HandlerFunc(authHandler.Me), authenticate))

	// Products — reads public, writes need permission
	mux.HandleFunc("GET /api/v1/products", products.List)
	mux.HandleFunc("GET /api/v1/products/{id}", products.Get)
	mux.Handle("POST /api/v1/products",
		Chain(http.HandlerFunc(products.Create), authenticate, perm(domain.ResourceProducts, domain.ActionCreate)))
	mux.Handle("PATCH /api/v1/products/{id}",
		Chain(http.HandlerFunc(products.Update), authenticate, perm(domain.ResourceProducts, domain.ActionUpdate)))
	mux.Handle("DELETE /api/v1/products/{id}",
		Chain(http.HandlerFunc(products.Delete), authenticate, perm(domain.ResourceProducts, domain.ActionDelete)))

	// Categories — public GET; admin mutations in section 11
	mux.HandleFunc("GET /api/v1/categories", categories.List)
	mux.HandleFunc("GET /api/v1/categories/{slug}/products", categories.Products)
	mux.Handle("POST /api/v1/categories",
		Chain(http.HandlerFunc(categories.Create), authenticate, perm(domain.ResourceCategories, domain.ActionCreate)))
	mux.Handle("PATCH /api/v1/categories/{id}",
		Chain(http.HandlerFunc(categories.Update), authenticate, perm(domain.ResourceCategories, domain.ActionUpdate)))
	mux.Handle("DELETE /api/v1/categories/{id}",
		Chain(http.HandlerFunc(categories.Delete), authenticate, perm(domain.ResourceCategories, domain.ActionDelete)))

	var h http.Handler = mux
	h = middleware.Logging(h)
	h = middleware.CORS(cfg, h)
	return h

}
