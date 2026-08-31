# Step 04 — Categories Read API, Pagination, Logging & CORS

**Goal:** Add read-only category endpoints, paginate product lists, wrap the router with request-logging and CORS middleware so the future React `site/` app can call the API from the browser.

**Time:** ~45–60 minutes  
**Prerequisite:** Step 03 complete (Products CRUD works, seeded data visible via `GET /api/v1/products`)

**Module path used in all imports:** `golang-monorepo`

---

## What changes in this step

| Feature | Before (Step 03) | After (Step 04) |
|---------|------------------|-----------------|
| `GET /api/v1/products` | Returns a flat array | Returns `{ items, meta }` with pagination |
| Categories | Only via `?category_slug=` filter | Dedicated `/api/v1/categories` routes |
| Middleware | None | Logging + CORS on every request |
| Config | DB + HTTP only | `CORS_ALLOWED_ORIGINS` for React dev server |

> **Breaking change:** Product list `data` shape changes from `[...]` to `{ "items": [...], "meta": { ... } }`. Update any clients accordingly.

---

## What you will have when done

```
ws/
├── internal/
│   ├── config/
│   │   └── config.go              # + CORS_ALLOWED_ORIGINS
│   ├── domain/
│   │   ├── category.go            # new
│   │   ├── pagination.go          # new: PageParams, PageMeta, PaginatedProducts
│   │   └── product.go             # updated: ListProductsFilter + page fields
│   ├── repository/
│   │   ├── category_repository.go # new
│   │   └── product_repository.go  # updated: ListPaginated + count query
│   ├── service/
│   │   ├── category_service.go    # new
│   │   └── product_service.go     # updated: paginated List
│   ├── middleware/
│   │   ├── cors.go                # new
│   │   └── logging.go             # new
│   └── handler/
│       ├── pagination.go          # new: parse ?page= & ?per_page=
│       ├── category_handler.go    # new
│       ├── product_handler.go     # updated: paginated list response
│       └── routes.go              # updated: categories + middleware chain
└── .env.example                   # + CORS_ALLOWED_ORIGINS
```

---

## API surface (new + updated)

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/v1/categories` | List all categories (ordered by name) |
| `GET` | `/api/v1/categories/{slug}/products` | Paginated products in a category |
| `GET` | `/api/v1/products` | **Updated** — paginated (`?page=`, `?per_page=`, `?category_slug=`, `?q=`) |

### Pagination query params

| Param | Default | Max | Description |
|-------|---------|-----|-------------|
| `page` | `1` | — | 1-based page number |
| `per_page` | `15` | `100` | Items per page |

### Paginated response shape

```json
{
  "success": true,
  "message": "Products retrieved.",
  "data": {
    "items": [
      {
        "id": "…",
        "category_id": "…",
        "category_slug": "electronics",
        "name": "Wireless Mouse",
        "slug": "wireless-mouse",
        "description": "…",
        "price": "29.99",
        "created_at": "…",
        "updated_at": "…"
      }
    ],
    "meta": {
      "page": 1,
      "per_page": 15,
      "total": 3,
      "total_pages": 1
    }
  },
  "errors": null
}
```

### Categories list response

```json
{
  "success": true,
  "message": "Categories retrieved.",
  "data": [
    {
      "id": "…",
      "name": "Electronics",
      "slug": "electronics",
      "created_at": "…",
      "updated_at": "…"
    }
  ],
  "errors": null
}
```

---

## Checklist

- [ ] 1. Add pagination types to `internal/domain`
- [ ] 2. Add `category.go` domain entity
- [ ] 3. Create `category_repository.go`
- [ ] 4. Update `product_repository.go` for pagination
- [ ] 5. Create `category_service.go`, update `product_service.go`
- [ ] 6. Add `middleware/logging.go` and `middleware/cors.go`
- [ ] 7. Update `config.go` + `.env.example` (CORS origins)
- [ ] 8. Add `handler/pagination.go` + `category_handler.go`
- [ ] 9. Update `product_handler.go` and `routes.go`
- [ ] 10. Verify with `curl`

---

## 1. Pagination domain types

### `ws/internal/domain/pagination.go`

```go
package domain

type PageParams struct {
	Page    int
	PerPage int
}

type PageMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type PaginatedProducts struct {
	Items []Product `json:"items"`
	Meta  PageMeta  `json:"meta"`
}

func NormalizePageParams(page, perPage int) PageParams {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 15
	}
	if perPage > 100 {
		perPage = 100
	}
	return PageParams{Page: page, PerPage: perPage}
}

func NewPageMeta(params PageParams, total int) PageMeta {
	totalPages := 0
	if total > 0 {
		totalPages = (total + params.PerPage - 1) / params.PerPage
	}
	return PageMeta{
		Page:       params.Page,
		PerPage:    params.PerPage,
		Total:      total,
		TotalPages: totalPages,
	}
}
```

### Update `ws/internal/domain/product.go`

Add page fields to the filter struct (keep everything else as-is):

```go
type ListProductsFilter struct {
	CategorySlug string
	Query        string
	Page         int
	PerPage      int
}
```

---

## 2. Category domain

### `ws/internal/domain/category.go`

```go
package domain

import "time"

type Category struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

---

## 3. Category repository

### `ws/internal/repository/category_repository.go`

Uses public `uuid` column (same pattern as products from Step 03).

```go
package repository

import (
	"context"
	"database/sql"
	"errors"

	"golang-monorepo/internal/domain"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) List(ctx context.Context) ([]domain.Category, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT uuid, name, slug, created_at, updated_at
		FROM product_categories
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []domain.Category
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (r *CategoryRepository) GetBySlug(ctx context.Context, slug string) (domain.Category, error) {
	var c domain.Category
	err := r.db.QueryRowContext(ctx, `
		SELECT uuid, name, slug, created_at, updated_at
		FROM product_categories
		WHERE slug = $1
	`, slug).Scan(&c.ID, &c.Name, &c.Slug, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Category{}, domain.ErrNotFound
	}
	return c, err
}
```

---

## 4. Update product repository (pagination)

Replace the `List` method in `ws/internal/repository/product_repository.go` with `ListPaginated`. Keep all other methods unchanged.

```go
func (r *ProductRepository) ListPaginated(ctx context.Context, filter domain.ListProductsFilter) (domain.PaginatedProducts, error) {
	params := domain.NormalizePageParams(filter.Page, filter.PerPage)

	where := "WHERE 1=1"
	args := []any{}
	argN := 1

	if filter.CategorySlug != "" {
		where += fmt.Sprintf(" AND c.slug = $%d", argN)
		args = append(args, filter.CategorySlug)
		argN++
	}
	if filter.Query != "" {
		where += fmt.Sprintf(" AND (p.name ILIKE $%d OR p.slug ILIKE $%d)", argN, argN)
		args = append(args, "%"+filter.Query+"%")
		argN++
	}

	var total int
	countQuery := `
		SELECT COUNT(*)
		FROM products p
		JOIN product_categories c ON c.id = p.category_id
	` + where
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return domain.PaginatedProducts{}, err
	}

	offset := (params.Page - 1) * params.PerPage
	listArgs := append(append([]any{}, args...), params.PerPage, offset)

	query := fmt.Sprintf(`
		SELECT p.uuid, c.uuid, c.slug, p.name, p.slug, p.description, p.price::text,
		       p.created_at, p.updated_at
		FROM products p
		JOIN product_categories c ON c.id = p.category_id
		%s
		ORDER BY p.name ASC
		LIMIT $%d OFFSET $%d
	`, where, argN, argN+1)

	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return domain.PaginatedProducts{}, err
	}
	defer rows.Close()

	items := []domain.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return domain.PaginatedProducts{}, err
		}
		items = append(items, p)
	}
	if err := rows.Err(); err != nil {
		return domain.PaginatedProducts{}, err
	}

	return domain.PaginatedProducts{
		Items: items,
		Meta:  domain.NewPageMeta(params, total),
	}, nil
}
```

Remove the old `List` method — the service will call `ListPaginated` instead.

---

## 5. Services

### `ws/internal/service/category_service.go`

```go
package service

import (
	"context"
	"fmt"
	"strings"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

type CategoryService struct {
	categories *repository.CategoryRepository
	products   *repository.ProductRepository
}

func NewCategoryService(
	categories *repository.CategoryRepository,
	products *repository.ProductRepository,
) *CategoryService {
	return &CategoryService{
		categories: categories,
		products:   products,
	}
}

func (s *CategoryService) List(ctx context.Context) ([]domain.Category, error) {
	categories, err := s.categories.List(ctx)
	if err != nil {
		return nil, err
	}
	if categories == nil {
		return []domain.Category{}, nil
	}
	return categories, nil
}

func (s *CategoryService) ProductsBySlug(
	ctx context.Context,
	slug string,
	page, perPage int,
	query string,
) (domain.PaginatedProducts, error) {
	slug = strings.TrimSpace(strings.ToLower(slug))
	if slug == "" {
		return domain.PaginatedProducts{}, fmt.Errorf("%w: slug is required", domain.ErrInvalid)
	}
	if !slugPattern.MatchString(slug) {
		return domain.PaginatedProducts{}, fmt.Errorf("%w: invalid slug format", domain.ErrInvalid)
	}

	if _, err := s.categories.GetBySlug(ctx, slug); err != nil {
		return domain.PaginatedProducts{}, err
	}

	return s.products.ListPaginated(ctx, domain.ListProductsFilter{
		CategorySlug: slug,
		Query:        query,
		Page:         page,
		PerPage:      perPage,
	})
}
```

### Update `ws/internal/service/product_service.go`

Change `List` to return paginated results:

```go
func (s *ProductService) List(ctx context.Context, filter domain.ListProductsFilter) (domain.PaginatedProducts, error) {
	return s.repo.ListPaginated(ctx, filter)
}
```

---

## 6. Middleware

Stdlib-only — no Chi/Gin. Middleware wraps `http.Handler` and chains outward.

### `ws/internal/middleware/logging.go`

```go
package middleware

import (
	"log"
	"net/http"
	"time"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(sw, r)

		log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.status, time.Since(start))
	})
}
```

Example log line:

```
GET /api/v1/products 200 3.2ms
```

### `ws/internal/middleware/cors.go`

```go
package middleware

import (
	"net/http"

	"golang-monorepo/internal/config"
)

func CORS(cfg *config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && cfg.IsAllowedOrigin(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Max-Age", "86400")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
```

> **Why reflect the Origin?** Browsers send `Origin: http://localhost:5173` on cross-origin requests. Echoing it back (when allowed) is safer than `*` once you add cookies or auth headers in later steps.

---

## 7. Config — CORS origins

### Update `ws/internal/config/config.go`

Add field and helper:

```go
type Config struct {
	// ... existing fields ...
	CORSAllowedOrigins []string
}
```

In `Load()`:

```go
CORSAllowedOrigins: parseCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")),
```

Add method:

```go
func (c *Config) IsAllowedOrigin(origin string) bool {
	for _, allowed := range c.CORSAllowedOrigins {
		if allowed == "*" || allowed == origin {
			return true
		}
	}
	return false
}
```

### Update `ws/.env.example`

```env
APP_ENV=development
APP_KEY=
APP_PREVIOUS_KEYS=

BCRYPT_ROUNDS=12

HTTP_HOST=0.0.0.0
HTTP_PORT=8080
DATABASE_URL=postgres://postgres:root@127.0.0.1:5433/golang_ecommerce?sslmode=disable

# Comma-separated. Vite React dev server default port is 5173.
CORS_ALLOWED_ORIGINS=http://localhost:5173
```

Copy the new line into your `.env`. When you scaffold `site/` in a later step, Vite will run on port `5173` by default.

---

## 8. Handlers

### `ws/internal/handler/pagination.go`

Shared query parsing for product list and category products:

```go
package handler

import (
	"net/http"
	"strconv"

	"golang-monorepo/internal/domain"
)

func parsePageParams(r *http.Request) domain.PageParams {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	return domain.NormalizePageParams(page, perPage)
}
```

### `ws/internal/handler/category_handler.go`

```go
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
```

### Update `ws/internal/handler/product_handler.go`

Replace the `List` method:

```go
func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	params := parsePageParams(r)

	filter := domain.ListProductsFilter{
		CategorySlug: r.URL.Query().Get("category_slug"),
		Query:        r.URL.Query().Get("q"),
		Page:         params.Page,
		PerPage:      params.PerPage,
	}

	result, err := h.svc.List(r.Context(), filter)
	if err != nil {
		response.FromError(w, err)
		return
	}

	if result.Items == nil {
		result.Items = []domain.Product{}
	}

	response.OK(w, "Products retrieved.", result)
}
```

---

## 9. Update router (routes + middleware)

### `ws/internal/handler/routes.go`

Replace the entire file:

```go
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

	productRepo := repository.NewProductRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)

	productSvc := service.NewProductService(productRepo)
	categorySvc := service.NewCategoryService(categoryRepo, productRepo)

	products := NewProductHandler(productSvc)
	categories := NewCategoryHandler(categorySvc)

	// Products
	mux.HandleFunc("GET /api/v1/products", products.List)
	mux.HandleFunc("GET /api/v1/products/{id}", products.Get)
	mux.HandleFunc("POST /api/v1/products", products.Create)
	mux.HandleFunc("PATCH /api/v1/products/{id}", products.Update)
	mux.HandleFunc("DELETE /api/v1/products/{id}", products.Delete)

	// Categories (read-only)
	mux.HandleFunc("GET /api/v1/categories", categories.List)
	mux.HandleFunc("GET /api/v1/categories/{slug}/products", categories.Products)

	var h http.Handler = mux
	h = middleware.CORS(cfg, h)
	h = middleware.Logging(h)

	return h
}
```

Middleware order: **CORS inner, Logging outer** — every request (including `OPTIONS` preflight) gets logged; CORS handles preflight before it hits route handlers.

`cmd/api/main.go` stays unchanged.

---

## 10. Verify with curl

**Terminal 1 — API**

```bash
cd ws
go run ./cmd/api
```

Watch the terminal — you should see log lines for each request.

**Terminal 2 — tests**

List categories:

```bash
curl -s http://localhost:8080/api/v1/categories | jq
```

Products by category slug (paginated):

```bash
curl -s "http://localhost:8080/api/v1/categories/electronics/products?page=1&per_page=2" | jq
```

Paginated product list:

```bash
curl -s "http://localhost:8080/api/v1/products?page=1&per_page=2" | jq
```

Search within category:

```bash
curl -s "http://localhost:8080/api/v1/categories/electronics/products?q=mouse" | jq
```

Empty page (expect `items: []`, `total` unchanged):

```bash
curl -s "http://localhost:8080/api/v1/products?page=99&per_page=15" | jq
```

Unknown category slug (expect `404`):

```bash
curl -s http://localhost:8080/api/v1/categories/does-not-exist/products | jq
```

CORS preflight (simulates browser):

```bash
curl -i -X OPTIONS http://localhost:8080/api/v1/products \
  -H "Origin: http://localhost:5173" \
  -H "Access-Control-Request-Method: GET"
```

Expected headers include:

```http
Access-Control-Allow-Origin: http://localhost:5173
```

Blocked origin (no CORS header):

```bash
curl -i -X OPTIONS http://localhost:8080/api/v1/products \
  -H "Origin: http://evil.example" \
  -H "Access-Control-Request-Method: GET"
```

Compile check:

```bash
go build -o bin/api ./cmd/api
```

---

## Request flow (with middleware)

```
Browser (site/ on :5173)
    │  Origin: http://localhost:5173
    ▼
Logging middleware          ← logs method, path, status, duration
    ▼
CORS middleware             ← sets Allow-Origin; handles OPTIONS
    ▼
ServeMux routes
    ├── GET /api/v1/categories
    ├── GET /api/v1/categories/{slug}/products
    └── GET /api/v1/products (?page=&per_page=)
```

---

## Common mistakes

| Problem | Fix |
|---------|-----|
| `List` compile error after repo change | Service must call `ListPaginated`, not removed `List` |
| CORS works in curl but not browser | Browser sends `Origin` header — test with `-H Origin:...` |
| `OPTIONS` returns `404` | CORS middleware must sit **before** mux and handle `OPTIONS` |
| Pagination returns all rows | Check `LIMIT`/`OFFSET` args — offset is `(page-1)*per_page` |
| `total_pages: 0` with items | `NewPageMeta` handles `total=0`; if items exist, count query is wrong |
| Category products 404 for valid slug | Slug is case-sensitive in DB — service lowercases input; seeded slugs are lowercase |
| No log lines | Ensure `middleware.Logging` wraps the handler returned from `NewRouter` |
| React fetch blocked | Add your dev URL to `CORS_ALLOWED_ORIGINS` in `.env` |

---

## File map (quick copy checklist)

| File | Action |
|------|--------|
| `internal/domain/pagination.go` | Create — section 1 |
| `internal/domain/category.go` | Create — section 2 |
| `internal/domain/product.go` | Update filter — section 1 |
| `internal/repository/category_repository.go` | Create — section 3 |
| `internal/repository/product_repository.go` | Replace `List` with `ListPaginated` — section 4 |
| `internal/service/category_service.go` | Create — section 5 |
| `internal/service/product_service.go` | Update `List` return type — section 5 |
| `internal/middleware/logging.go` | Create — section 6 |
| `internal/middleware/cors.go` | Create — section 6 |
| `internal/config/config.go` | Add CORS — section 7 |
| `internal/handler/pagination.go` | Create — section 8 |
| `internal/handler/category_handler.go` | Create — section 8 |
| `internal/handler/product_handler.go` | Update `List` — section 8 |
| `internal/handler/routes.go` | Replace — section 9 |
| `.env.example` | Update — section 7 |

Then run: `go mod tidy` → update `.env` → `go run ./cmd/api` → curl tests from section 10

---

## Done? What's next

When all checklist items pass, you are ready for **Step 05**:

- Scaffold React `site/` (Vite + TypeScript)
- Fetch categories and paginated products from the API
- Simple product listing page wired to `/api/v1/categories` and `/api/v1/products`

Continue with `05-react-site.md` when Step 04 is complete.
