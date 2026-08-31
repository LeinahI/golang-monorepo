# Step 03 — Domain, Repository, Service & Products CRUD API

**Goal:** Add layered architecture (`domain` → `repository` → `service` → `handler`), a standard JSON response envelope, and a full Products CRUD API at `/api/v1/products`.

**Time:** ~60–90 minutes  
**Prerequisite:** Step 02 complete (DB up, migrations applied, seed data loaded, `GET /up` returns `"database":"ok"`)

**Module path used in all imports:** `golang-monorepo`

---

## Why these layers?

| Layer | Responsibility | Knows about |
|-------|----------------|-------------|
| **domain** | Entities + sentinel errors | Nothing else |
| **repository** | SQL queries (`database/sql`) | domain, Postgres |
| **service** | Validation, business rules | domain, repository |
| **handler** | HTTP, JSON, status codes | service, response envelope |

Handlers stay thin — they parse requests, call services, and write the envelope. No SQL in handlers.

---

## What you will have when done

```
ws/
├── internal/
│   ├── domain/
│   │   ├── product.go           # Product entity + input DTOs
│   │   └── errors.go            # ErrNotFound, ErrConflict, etc.
│   ├── repository/
│   │   └── product_repository.go
│   ├── service/
│   │   └── product_service.go
│   └── handler/
│       ├── response/
│       │   └── response.go      # JSON envelope helpers
│       ├── product_handler.go
│       ├── health_handler.go
│       └── routes.go            # updated: /api/v1/products/*
├── cmd/
│   └── api/main.go              # updated: wire repo + service + handlers
└── go.mod                       # + github.com/google/uuid (optional slug helper)
```

---

## API surface

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/v1/products` | List products (`?category_slug=`, `?q=` optional) |
| `GET` | `/api/v1/products/{id}` | Get one product by UUID |
| `POST` | `/api/v1/products` | Create product |
| `PATCH` | `/api/v1/products/{id}` | Partial update |
| `DELETE` | `/api/v1/products/{id}` | Delete product |

### Response envelope (all `/api/v1/*` routes)

**Success:**

```json
{
  "success": true,
  "message": "Products retrieved.",
  "data": [ ... ],
  "errors": null
}
```

**Error:**

```json
{
  "success": false,
  "message": "Product not found.",
  "data": null,
  "errors": {
    "id": ["invalid UUID"]
  }
}
```

| HTTP | When |
|------|------|
| `200` | GET, PATCH, DELETE success |
| `201` | POST created |
| `400` | Validation / bad JSON / invalid UUID |
| `404` | Product or category not found |
| `409` | Duplicate slug |
| `500` | Unexpected server error |

---

## Checklist

- [ ] 1. Create `internal/domain` (entity + errors)
- [ ] 2. Create `internal/repository/product_repository.go`
- [ ] 3. Create `internal/service/product_service.go`
- [ ] 4. Create `internal/handler/response/response.go`
- [ ] 5. Create `internal/handler/product_handler.go`
- [ ] 6. Update `internal/handler/routes.go`
- [ ] 7. Update `cmd/api/main.go` (wire dependencies)
- [ ] 8. Verify with `curl`

---

## 1. Domain layer

### `ws/internal/domain/errors.go`

Sentinel errors let services map to HTTP status codes without importing `net/http` in every layer.

```go
package domain

import "errors"

var (
	ErrNotFound  = errors.New("not found")
	ErrConflict  = errors.New("conflict")
	ErrInvalid   = errors.New("invalid input")
)
```

### `ws/internal/domain/product.go`

```go
package domain

import "time"

type Product struct {
	ID          string    `json:"id"`
	CategoryID  string    `json:"category_id"`
	CategorySlug string   `json:"category_slug,omitempty"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	Price       string    `json:"price"` // NUMERIC(12,2) as string — avoids float rounding
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateProductInput struct {
	CategoryID  string  `json:"category_id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`
	Price       string  `json:"price"`
}

type UpdateProductInput struct {
	CategoryID  *string `json:"category_id"`
	Name        *string `json:"name"`
	Slug        *string `json:"slug"`
	Description *string `json:"description"`
	Price       *string `json:"price"`
}

type ListProductsFilter struct {
	CategorySlug string
	Query        string // matches name or slug (ILIKE)
}
```

> **Price as string:** Postgres `NUMERIC(12,2)` maps cleanly to Go `string` via `Scan`. JSON clients send `"29.99"` — no `0.1 + 0.2` surprises.

---

## 2. Repository layer

Plain SQL — same philosophy as seeders. No ORM.

### `ws/internal/repository/product_repository.go`

```go
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"golang-monorepo/internal/domain"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) List(ctx context.Context, filter domain.ListProductsFilter) ([]domain.Product, error) {
	query := `
		SELECT p.id, p.category_id, c.slug, p.name, p.slug, p.description, p.price::text,
		       p.created_at, p.updated_at
		FROM products p
		JOIN product_categories c ON c.id = p.category_id
		WHERE 1=1
	`
	args := []any{}
	argN := 1

	if filter.CategorySlug != "" {
		query += fmt.Sprintf(" AND c.slug = $%d", argN)
		args = append(args, filter.CategorySlug)
		argN++
	}
	if filter.Query != "" {
		query += fmt.Sprintf(" AND (p.name ILIKE $%d OR p.slug ILIKE $%d)", argN, argN)
		args = append(args, "%"+filter.Query+"%")
		argN++
	}

	query += " ORDER BY p.name ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

func (r *ProductRepository) GetByID(ctx context.Context, id string) (domain.Product, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT p.id, p.category_id, c.slug, p.name, p.slug, p.description, p.price::text,
		       p.created_at, p.updated_at
		FROM products p
		JOIN product_categories c ON c.id = p.category_id
		WHERE p.id = $1
	`, id)

	p, err := scanProduct(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Product{}, domain.ErrNotFound
	}
	return p, err
}

func (r *ProductRepository) Create(ctx context.Context, in domain.CreateProductInput) (domain.Product, error) {
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO products (category_id, name, slug, description, price)
		VALUES ($1, $2, $3, $4, $5::numeric)
		RETURNING id, category_id, name, slug, description, price::text, created_at, updated_at
	`, in.CategoryID, in.Name, in.Slug, in.Description, in.Price)

	p, err := scanProductBase(row)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Product{}, domain.ErrConflict
		}
		return domain.Product{}, err
	}

	// Re-fetch with category slug for consistent response shape
	return r.GetByID(ctx, p.ID)
}

func (r *ProductRepository) Update(ctx context.Context, id string, in domain.UpdateProductInput) (domain.Product, error) {
	sets := []string{"updated_at = NOW()"}
	args := []any{}
	argN := 1

	if in.CategoryID != nil {
		sets = append(sets, fmt.Sprintf("category_id = $%d", argN))
		args = append(args, *in.CategoryID)
		argN++
	}
	if in.Name != nil {
		sets = append(sets, fmt.Sprintf("name = $%d", argN))
		args = append(args, *in.Name)
		argN++
	}
	if in.Slug != nil {
		sets = append(sets, fmt.Sprintf("slug = $%d", argN))
		args = append(args, *in.Slug)
		argN++
	}
	if in.Description != nil {
		sets = append(sets, fmt.Sprintf("description = $%d", argN))
		args = append(args, *in.Description)
		argN++
	}
	if in.Price != nil {
		sets = append(sets, fmt.Sprintf("price = $%d::numeric", argN))
		args = append(args, *in.Price)
		argN++
	}

	if len(sets) == 1 {
		return r.GetByID(ctx, id)
	}

	args = append(args, id)
	query := fmt.Sprintf(`
		UPDATE products SET %s WHERE id = $%d
		RETURNING id
	`, strings.Join(sets, ", "), argN)

	var updatedID string
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&updatedID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Product{}, domain.ErrNotFound
	}
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Product{}, domain.ErrConflict
		}
		return domain.Product{}, err
	}

	return r.GetByID(ctx, updatedID)
}

func (r *ProductRepository) Delete(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ProductRepository) CategoryExists(ctx context.Context, categoryID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM product_categories WHERE id = $1)
	`, categoryID).Scan(&exists)
	return exists, err
}

type scannable interface {
	Scan(dest ...any) error
}

func scanProduct(row scannable) (domain.Product, error) {
	var p domain.Product
	var desc sql.NullString
	err := row.Scan(
		&p.ID, &p.CategoryID, &p.CategorySlug,
		&p.Name, &p.Slug, &desc, &p.Price,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return domain.Product{}, err
	}
	if desc.Valid {
		p.Description = &desc.String
	}
	return p, nil
}

func scanProductBase(row scannable) (domain.Product, error) {
	var p domain.Product
	var desc sql.NullString
	err := row.Scan(
		&p.ID, &p.CategoryID,
		&p.Name, &p.Slug, &desc, &p.Price,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return domain.Product{}, err
	}
	if desc.Valid {
		p.Description = &desc.String
	}
	return p, nil
}

func isUniqueViolation(err error) bool {
	// pgx/stdlib wraps postgres errors; string match is enough for this step
	return err != nil && strings.Contains(err.Error(), "duplicate key")
}
```

---

## 3. Service layer

Validation and business rules live here — not in handlers or SQL.

### `ws/internal/service/product_service.go`

```go
package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var pricePattern = regexp.MustCompile(`^\d+(?:\.\d{1,2})?$`)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) List(ctx context.Context, filter domain.ListProductsFilter) ([]domain.Product, error) {
	return s.repo.List(ctx, filter)
}

func (s *ProductService) GetByID(ctx context.Context, id string) (domain.Product, error) {
	if err := validateUUID(id); err != nil {
		return domain.Product{}, fmt.Errorf("%w: %v", domain.ErrInvalid, err)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *ProductService) Create(ctx context.Context, in domain.CreateProductInput) (domain.Product, error) {
	if err := s.validateCreate(in); err != nil {
		return domain.Product{}, err
	}

	exists, err := s.repo.CategoryExists(ctx, in.CategoryID)
	if err != nil {
		return domain.Product{}, err
	}
	if !exists {
		return domain.Product{}, fmt.Errorf("%w: category not found", domain.ErrNotFound)
	}

	return s.repo.Create(ctx, in)
}

func (s *ProductService) Update(ctx context.Context, id string, in domain.UpdateProductInput) (domain.Product, error) {
	if err := validateUUID(id); err != nil {
		return domain.Product{}, fmt.Errorf("%w: %v", domain.ErrInvalid, err)
	}
	if err := s.validateUpdate(in); err != nil {
		return domain.Product{}, err
	}

	if in.CategoryID != nil {
		exists, err := s.repo.CategoryExists(ctx, *in.CategoryID)
		if err != nil {
			return domain.Product{}, err
		}
		if !exists {
			return domain.Product{}, fmt.Errorf("%w: category not found", domain.ErrNotFound)
		}
	}

	return s.repo.Update(ctx, id, in)
}

func (s *ProductService) Delete(ctx context.Context, id string) error {
	if err := validateUUID(id); err != nil {
		return fmt.Errorf("%w: %v", domain.ErrInvalid, err)
	}
	return s.repo.Delete(ctx, id)
}

func (s *ProductService) validateCreate(in domain.CreateProductInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Slug = strings.TrimSpace(strings.ToLower(in.Slug))
	in.Price = strings.TrimSpace(in.Price)

	var fieldErrors []string

	if in.CategoryID == "" {
		fieldErrors = append(fieldErrors, "category_id is required")
	} else if err := validateUUID(in.CategoryID); err != nil {
		fieldErrors = append(fieldErrors, "category_id must be a valid UUID")
	}
	if in.Name == "" {
		fieldErrors = append(fieldErrors, "name is required")
	}
	if in.Slug == "" {
		fieldErrors = append(fieldErrors, "slug is required")
	} else if !slugPattern.MatchString(in.Slug) {
		fieldErrors = append(fieldErrors, "slug must be lowercase alphanumeric with hyphens")
	}
	if in.Price == "" {
		fieldErrors = append(fieldErrors, "price is required")
	} else if !pricePattern.MatchString(in.Price) {
		fieldErrors = append(fieldErrors, "price must be a positive number with up to 2 decimal places")
	}

	if len(fieldErrors) > 0 {
		return fmt.Errorf("%w: %s", domain.ErrInvalid, strings.Join(fieldErrors, "; "))
	}
	return nil
}

func (s *ProductService) validateUpdate(in domain.UpdateProductInput) error {
	var fieldErrors []string

	if in.CategoryID != nil {
		if err := validateUUID(*in.CategoryID); err != nil {
			fieldErrors = append(fieldErrors, "category_id must be a valid UUID")
		}
	}
	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		fieldErrors = append(fieldErrors, "name cannot be empty")
	}
	if in.Slug != nil {
		slug := strings.TrimSpace(strings.ToLower(*in.Slug))
		if slug == "" {
			fieldErrors = append(fieldErrors, "slug cannot be empty")
		} else if !slugPattern.MatchString(slug) {
			fieldErrors = append(fieldErrors, "slug must be lowercase alphanumeric with hyphens")
		}
	}
	if in.Price != nil {
		price := strings.TrimSpace(*in.Price)
		if !pricePattern.MatchString(price) {
			fieldErrors = append(fieldErrors, "price must be a positive number with up to 2 decimal places")
		}
	}

	if len(fieldErrors) > 0 {
		return fmt.Errorf("%w: %s", domain.ErrInvalid, strings.Join(fieldErrors, "; "))
	}
	return nil
}

func validateUUID(value string) error {
	// Lightweight check — good enough before hitting Postgres
	if len(value) != 36 {
		return fmt.Errorf("invalid UUID %q", value)
	}
	return nil
}
```

> **Optional upgrade:** swap `validateUUID` for `github.com/google/uuid` (`uuid.Parse`) if you want strict RFC-4122 validation.

---

## 4. Response envelope

### `ws/internal/handler/response/response.go`

```go
package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"golang-monorepo/internal/domain"
)

type Envelope struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Data    any               `json:"data"`
	Errors  map[string][]string `json:"errors"`
}

func JSON(w http.ResponseWriter, status int, env Envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(env)
}

func OK(w http.ResponseWriter, message string, data any) {
	JSON(w, http.StatusOK, Envelope{
		Success: true,
		Message: message,
		Data:    data,
		Errors:  nil,
	})
}

func Created(w http.ResponseWriter, message string, data any) {
	JSON(w, http.StatusCreated, Envelope{
		Success: true,
		Message: message,
		Data:    data,
		Errors:  nil,
	})
}

func Fail(w http.ResponseWriter, status int, message string, fieldErrors map[string][]string) {
	JSON(w, status, Envelope{
		Success: false,
		Message: message,
		Data:    nil,
		Errors:  fieldErrors,
	})
}

// FromError maps domain/service errors to HTTP responses.
func FromError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		Fail(w, http.StatusNotFound, err.Error(), nil)
	case errors.Is(err, domain.ErrConflict):
		Fail(w, http.StatusConflict, "A product with this slug already exists.", map[string][]string{
			"slug": {"must be unique"},
		})
	case errors.Is(err, domain.ErrInvalid):
		Fail(w, http.StatusBadRequest, err.Error(), nil)
	default:
		Fail(w, http.StatusInternalServerError, "Internal server error.", nil)
	}
}
```

---

## 5. Product handler (thin)

### `ws/internal/handler/product_handler.go`

```go
package handler

import (
	"encoding/json"
	"errors"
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
```

---

## 6. Update router

### `ws/internal/handler/routes.go`

Replace the entire file:

```go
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

	// Health (unchanged)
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
```

> **Note:** Wiring inside `NewRouter` is fine for now. Step 05+ may move DI to `main.go` when more handlers appear.

---

## 7. Entry point (unchanged logic)

`cmd/api/main.go` does not need changes — it already passes `db` into `NewRouter`, which now builds the product stack.

Confirm it still looks like:

```go
router := handler.NewRouter(cfg, db)
```

---

## 8. Verify with curl

**Terminal 1 — start API**

```bash
cd ws
go run ./cmd/api
```

**Terminal 2 — tests**

List seeded products:

```bash
curl -s http://localhost:8080/api/v1/products | jq
```

Filter by category:

```bash
curl -s "http://localhost:8080/api/v1/products?category_slug=electronics" | jq
```

Search by name:

```bash
curl -s "http://localhost:8080/api/v1/products?q=mouse" | jq
```

Get one product (replace `{id}` with a UUID from the list):

```bash
curl -s http://localhost:8080/api/v1/products/{id} | jq
```

Create a product (get a `category_id` from seeded categories first):

```bash
docker exec -it golang_ecommerce_db psql -U postgres -d golang_ecommerce \
  -c "SELECT id, slug FROM product_categories;"

curl -s -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "category_id": "PASTE_ELECTRONICS_UUID",
    "name": "USB-C Hub",
    "slug": "usb-c-hub",
    "description": "7-in-1 USB-C hub",
    "price": "49.99"
  }' | jq
```

Partial update:

```bash
curl -s -X PATCH http://localhost:8080/api/v1/products/{id} \
  -H "Content-Type: application/json" \
  -d '{"price": "44.99"}' | jq
```

Delete:

```bash
curl -s -X DELETE http://localhost:8080/api/v1/products/{id} | jq
```

Duplicate slug (expect `409`):

```bash
curl -s -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "category_id": "PASTE_ELECTRONICS_UUID",
    "name": "Duplicate",
    "slug": "wireless-mouse",
    "price": "10.00"
  }' | jq
```

Invalid UUID (expect `400`):

```bash
curl -s http://localhost:8080/api/v1/products/not-a-uuid | jq
```

Compile check:

```bash
go build -o bin/api ./cmd/api
```

---

## Common mistakes

| Problem | Fix |
|---------|-----|
| `404` on `/api/v1/products` | Register `"GET /api/v1/products"` — method prefix required (Go 1.22+) |
| `404` on `GET .../products/{id}` | Use `r.PathValue("id")`, not manual path splitting |
| Empty list returns `null` | Initialize slice: `products = []domain.Product{}` when nil |
| Price stored wrong | Send `"29.99"` string; cast with `$5::numeric` in SQL |
| `DELETE` fails on seeded product | Product referenced by `order_items` — delete a product you created, not one tied to orders |
| Import cycle | `domain` must not import `repository`, `service`, or `handler` |
| `500` on create with valid data | Check `category_id` UUID matches a row in `product_categories` |

---

## Architecture diagram

```
HTTP Request
    │
    ▼
product_handler.go     ← decode JSON, call service, write envelope
    │
    ▼
product_service.go     ← validate UUID, slug, price; check category exists
    │
    ▼
product_repository.go  ← parameterized SQL
    │
    ▼
PostgreSQL (products, product_categories)
```

---

## File map (quick copy checklist)

| File | Action |
|------|--------|
| `internal/domain/errors.go` | Create — section 1 |
| `internal/domain/product.go` | Create — section 1 |
| `internal/repository/product_repository.go` | Create — section 2 |
| `internal/service/product_service.go` | Create — section 3 |
| `internal/handler/response/response.go` | Create — section 4 |
| `internal/handler/product_handler.go` | Create — section 5 |
| `internal/handler/routes.go` | Replace — section 6 |

Then run: `go mod tidy` → `go run ./cmd/api` → curl tests from section 8

---

## Done? What's next

When all checklist items pass, you are ready for **Step 04**:

- Product categories read API (`GET /api/v1/categories`, `GET /api/v1/categories/{slug}/products`)
- Pagination (`?page=` & `?per_page=`) on product list
- Request logging middleware
- CORS for the React `site/` app

Continue with [04-categories-and-pagination.md](./04-categories-and-pagination.md).
