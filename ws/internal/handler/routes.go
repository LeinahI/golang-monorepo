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
	prestigeRepo := repository.NewPrestigeRepository(db)

	authSvc := service.NewAuthService(userRepo, prestigeRepo, permRepo, jwtSvc, cfg)
	productSvc := service.NewProductService(productRepo)
	categorySvc := service.NewCategoryService(categoryRepo, productRepo)

	authHandler := NewAuthHandler(authSvc)
	products := NewProductHandler(productSvc)
	categories := NewCategoryHandler(categorySvc)

	authenticate := middleware.Authenticate(jwtSvc, permRepo)

	perm := func(resource domain.Resource, action domain.Action) func(http.Handler) http.Handler {
		return middleware.RequirePermission(resource, action)
	}
	staff := middleware.RequireStaff()

	prestigeRepo = repository.NewPrestigeRepository(db)

	// Auth — prestige on register / login / me
	authSvc = service.NewAuthService(userRepo, prestigeRepo, permRepo, jwtSvc, cfg)

	orderRepo := repository.NewOrderRepository(db)
	cartRepo := repository.NewCartRepository(db)
	cartSvc := service.NewCartService(cartRepo, userRepo, productRepo)
	carts := NewCartHandler(cartSvc)

	orderSvc := service.NewOrderService(orderRepo, productRepo, userRepo, prestigeRepo, cartRepo)
	dashboardSvc := service.NewDashboardService(orderRepo, productRepo, userRepo, prestigeRepo)

	orders := NewOrderHandler(orderSvc)
	dashboard := NewDashboardHandler(dashboardSvc)

	roleRepo := repository.NewRoleRepository(db)
	roleAdminSvc := service.NewRoleAdminService(roleRepo)
	roleAdmin := NewRoleAdminHandler(roleAdminSvc)

	userAdminSvc := service.NewUserAdminService(userRepo, cfg)
	userAdmin := NewUserAdminHandler(userAdminSvc)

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

	// Orders — authenticated shoppers
	mux.Handle("POST /api/v1/orders",
		Chain(http.HandlerFunc(orders.Create), authenticate))
	mux.Handle("GET /api/v1/orders/{order_number}",
		Chain(http.HandlerFunc(orders.Get), authenticate))

	// Payment confirm — cashier_two / super_admin (Step 09 UI)
	mux.Handle("PATCH /api/v1/orders/{order_number}/pay",
		Chain(http.HandlerFunc(orders.ConfirmPayment), authenticate,
			perm(domain.ResourcePayments, domain.ActionUpdate)))

	// Admin dashboard — any staff role with admin-panel access
	mux.Handle("GET /api/v1/admin/dashboard",
		Chain(http.HandlerFunc(dashboard.Stats), authenticate, staff))

	// Admin roles
	mux.Handle("GET /api/v1/admin/roles",
		Chain(http.HandlerFunc(roleAdmin.List), authenticate, perm(domain.ResourceRoles, domain.ActionRead)))
	mux.Handle("POST /api/v1/admin/roles",
		Chain(http.HandlerFunc(roleAdmin.Create), authenticate, perm(domain.ResourceRoles, domain.ActionCreate)))
	mux.Handle("PATCH /api/v1/admin/roles/{slug}",
		Chain(http.HandlerFunc(roleAdmin.Update), authenticate, perm(domain.ResourceRoles, domain.ActionUpdate)))
	mux.Handle("DELETE /api/v1/admin/roles/{slug}",
		Chain(http.HandlerFunc(roleAdmin.Delete), authenticate, perm(domain.ResourceRoles, domain.ActionDelete)))
	mux.Handle("PUT /api/v1/admin/roles/{slug}/permissions",
		Chain(http.HandlerFunc(roleAdmin.UpdatePermissions), authenticate, perm(domain.ResourceRoles, domain.ActionUpdate)))

	/* User admins */
	mux.Handle("GET /api/v1/admin/users",
		Chain(http.HandlerFunc(userAdmin.List), authenticate, perm(domain.ResourceUsers, domain.ActionRead)))
	mux.Handle("POST /api/v1/admin/users",
		Chain(http.HandlerFunc(userAdmin.Create), authenticate, perm(domain.ResourceUsers, domain.ActionCreate)))
	mux.Handle("PATCH /api/v1/admin/users/{id}",
		Chain(http.HandlerFunc(userAdmin.Update), authenticate, perm(domain.ResourceUsers, domain.ActionUpdate)))
	mux.Handle("DELETE /api/v1/admin/users/{id}",
		Chain(http.HandlerFunc(userAdmin.Delete), authenticate, perm(domain.ResourceUsers, domain.ActionDelete)))

	/* Prestige passes */
	mux.Handle("GET /api/v1/admin/prestige",
		Chain(http.HandlerFunc(dashboard.ListPrestige), authenticate,
			perm(domain.ResourceUserPrestige, domain.ActionRead)))

	/* Carts */
	mux.Handle("GET /api/v1/cart", Chain(http.HandlerFunc(carts.List), authenticate))
	mux.Handle("PUT /api/v1/cart", Chain(http.HandlerFunc(carts.Sync), authenticate))

	mux.Handle("GET /api/v1/admin/orders",
		Chain(http.HandlerFunc(orders.ListAdmin), authenticate, perm(domain.ResourcePayments, domain.ActionRead)))
	mux.Handle("PATCH /api/v1/orders/{order_number}/cancel",
		Chain(http.HandlerFunc(orders.Cancel), authenticate, perm(domain.ResourcePayments, domain.ActionUpdate)))

	mux.Handle("GET /api/v1/admin/dashboard/charts",
		Chain(http.HandlerFunc(dashboard.Charts), authenticate, staff))
	mux.Handle("GET /api/v1/admin/dashboard/prestige-trend",
		Chain(http.HandlerFunc(dashboard.PrestigeTrend), authenticate, staff))
	var h http.Handler = mux
	h = middleware.Logging(h)
	h = middleware.CORS(cfg, h)
	return h

}
