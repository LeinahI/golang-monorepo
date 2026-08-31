# Step 09 — Counter Payments, Admin Ops & Server Cart

**Goal:** Wire the **counter-facing cashier UI** (QR scan + manual order number), server-persisted **per-user cart**, admin dashboard **charts (recharts)**, **role permission management** and **user CRUD** for super_admin, prestige admin table, **block staff from the shop/cart**, and **bottom-right shadcn toasts** for auth, cart, wishlist, and admin CRUD feedback.

**Time:** ~5–6 hours  
**Prerequisite:** Step 08 complete (checkout QR, `PATCH …/pay`, prestige on pay)

**Module path:** `golang-monorepo`

---

## Role split (important)


| Who | Can access | Cannot access | How the frontend decides |
| --- | ---------- | ------------- | ------------------------ |
| **Customer** (default `user` role, no admin permissions) | `/`, `/cart`, `/checkout` | `/admin/*` | `isStaff()` → `false` |
| **Staff** (any role with an admin-panel read permission — including custom roles) | `/admin/*` | `/`, `/cart`, `/checkout` (redirect → `/admin/dashboard`) | `isStaff()` → `hasAdminAccess()` |

Staff **never** act as customers. The shop kiosk is for shoppers only. **Do not hardcode role slugs** (`cashier`, `super_admin`, etc.) in the frontend — use `user.permissions` via `can()` / `hasAdminAccess()` / `isStaff()`.

---



## What you will build

```
Counter (cashier_two)
  /admin/payments  → scan QR or type order number → Confirm pay / Cancel

Admin dashboard (cashier + super_admin)
  /admin/dashboard → stat cards + recharts (sales trend, order status pie)

Server cart (customers only)
  GET/PUT /api/v1/cart  → each user sees ONLY their own rows in cart_items

Super admin only
  /admin/roles     → edit cashier / cashier_two permissions
  /admin/users     → CRUD staff & customers, assign roles

Prestige (cashier_two + super_admin)
  /admin/prestige  → table of active passes

Toast (shop + admin)
  Bottom-right shadcn toast — login/logout, cart, wishlist, admin CRUD feedback
```

---



## Checklist



### Backend (`ws/`)

- [ ] 1. Migration — `cart_items`, `users`/`roles` permissions
- [ ] 2. Cart API (per-user)
- [ ] 3. Order list + cancel + chart stats endpoints
- [ ] 4. Role & user admin APIs (super_admin)
- [ ] 5. Prestige list API
- [ ] 6. Wire routes



### Frontend (`site/`)

- [ ] 7. `RequireCustomer` / `RequireStaff` guards + fix router
- [ ] 8. Server-synced cart page with **Table** (`/cart`)
- [ ] 9. Payments page — QR scanner + manual entry
- [ ] 10. Dashboard charts (shadcn `chart` + recharts)
- [ ] 11. Prestige admin table
- [ ] 12. Role management page (super_admin)
- [ ] 13. User management page (super_admin)
- [ ] 14. Hide shop/cart nav for staff
- [ ] 15. shadcn **Toast** (bottom-right) + `notify` helper
- [ ] 16. Wire toasts — auth, cart, wishlist, admin mutations

---



## Part A — Backend



### 1. Migration

Create `ws/internal/database/migrations/20260901100000_step09_cart_admin.sql`:

```sql
-- +goose Up

-- Server-side cart (one row per user + product)
CREATE TABLE cart_items (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    product_id BIGINT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    quantity   INTEGER NOT NULL CHECK (quantity > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, product_id)
);

CREATE INDEX idx_cart_items_user_id ON cart_items (user_id);

-- Admin permissions (users + roles management)
INSERT INTO permissions (resource, action) VALUES
    ('users', 'create'), ('users', 'read'), ('users', 'update'), ('users', 'delete'),
    ('roles', 'read'), ('roles', 'update')
ON CONFLICT DO NOTHING;

-- super_admin → all new permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.slug = 'super_admin'
  AND p.resource IN ('users', 'roles')
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions WHERE resource IN ('users', 'roles')
);

DELETE FROM permissions WHERE resource IN ('users', 'roles');

DROP TABLE IF EXISTS cart_items;
```

```bash
cd ws && make migrate
```

---



### 2. Domain updates



#### Append to `ws/internal/domain/permission.go`

```go
const (
	ResourceRoles Resource = "roles"
	// ResourceUsers already declared in Step 07
)
```



#### Create `ws/internal/domain/cart.go`

```go
package domain

type CartItem struct {
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	ProductSlug string `json:"product_slug"`
	Price       string `json:"price"`
	Quantity    int    `json:"quantity"`
}

type SyncCartInput struct {
	Items []SyncCartItemInput `json:"items"`
}

type SyncCartItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}
```



#### Append to `ws/internal/domain/order.go`

```go
type OrderSummary struct {
	OrderNumber    string      `json:"order_number"`
	Status         OrderStatus `json:"status"`
	Subtotal       string      `json:"subtotal"`
	DiscountAmount string      `json:"discount_amount"`
	Total          string      `json:"total"`
	CustomerEmail  string      `json:"customer_email,omitempty"`
	CreatedAt      time.Time   `json:"created_at"`
}

type DashboardCharts struct {
	SalesByDay     []SalesDayPoint   `json:"sales_by_day"`
	OrdersByStatus []StatusCount     `json:"orders_by_status"`
	RecentOrders   []OrderSummary    `json:"recent_orders"`
}

type SalesDayPoint struct {
	Date  string `json:"date"`
	Total string `json:"total"`
}

type StatusCount struct {
	Status OrderStatus `json:"status"`
	Count  int         `json:"count"`
}
```



#### Create `ws/internal/domain/role_admin.go`

```go
package domain

type RoleWithPermissions struct {
	Slug        string       `json:"slug"`
	Name        string       `json:"name"`
	Permissions []Permission `json:"permissions"`
}

type UpdateRolePermissionsInput struct {
	PermissionKeys []string `json:"permission_keys"` // e.g. ["products:read","products:create"]
}
```



#### Create `ws/internal/domain/user_admin.go`

```go
package domain

type AdminUser struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Email     string   `json:"email"`
	Roles     []string `json:"roles"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateAdminUserInput struct {
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Password string   `json:"password"`
	Roles    []string `json:"roles"` // slugs — never include super_admin from UI
}

type UpdateAdminUserInput struct {
	Name     *string  `json:"name"`
	Email    *string  `json:"email"`
	Password *string  `json:"password"`
	Roles    []string `json:"roles"`
}
```



#### Prestige list DTO — append to `ws/internal/domain/prestige.go`

```go
type PrestigePassRow struct {
	ID            int64     `json:"id"`
	UserID        string    `json:"user_id"`
	UserEmail     string    `json:"user_email"`
	UserName      string    `json:"user_name"`
	GrantedAt     time.Time `json:"granted_at"`
	ExpiresAt     time.Time `json:"expires_at"`
	SourceOrderID *int64    `json:"source_order_id,omitempty"`
	Active        bool      `json:"active"`
}
```

---



### 3. Cart repository

Create `ws/internal/repository/cart_repository.go`:

```go
package repository

import (
	"context"
	"database/sql"

	"golang-monorepo/internal/domain"
)

type CartRepository struct {
	db *sql.DB
}

func NewCartRepository(db *sql.DB) *CartRepository {
	return &CartRepository{db: db}
}

func (r *CartRepository) ListForUser(ctx context.Context, userID int64) ([]domain.CartItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.uuid, p.name, p.slug, p.price::text, ci.quantity
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.user_id = $1
		ORDER BY ci.updated_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.CartItem{}
	for rows.Next() {
		var item domain.CartItem
		if err := rows.Scan(&item.ProductID, &item.ProductName, &item.ProductSlug, &item.Price, &item.Quantity); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *CartRepository) ReplaceForUser(ctx context.Context, userID int64, items []domain.SyncCartItemInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM cart_items WHERE user_id = $1`, userID); err != nil {
		return err
	}

	for _, line := range items {
		if line.Quantity <= 0 {
			continue
		}
		var productID int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM products WHERE uuid = $1`, line.ProductID).Scan(&productID)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO cart_items (user_id, product_id, quantity)
			VALUES ($1, $2, $3)
		`, userID, productID, line.Quantity)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *CartRepository) ClearForUser(ctx context.Context, userID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM cart_items WHERE user_id = $1`, userID)
	return err
}
```

---



### 4. Cart service + handler



#### `ws/internal/service/cart_service.go`

```go
package service

import (
	"context"
	"fmt"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

type CartService struct {
	carts *repository.CartRepository
	users *repository.UserRepository
}

func NewCartService(carts *repository.CartRepository, users *repository.UserRepository) *CartService {
	return &CartService{carts: carts, users: users}
}

func (s *CartService) List(ctx context.Context, userUUID string) ([]domain.CartItem, error) {
	userID, err := s.users.GetInternalIDByUUID(ctx, userUUID)
	if err != nil {
		return nil, err
	}
	items, err := s.carts.ListForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []domain.CartItem{}, nil
	}
	return items, nil
}

func (s *CartService) Sync(ctx context.Context, userUUID string, in domain.SyncCartInput) ([]domain.CartItem, error) {
	userID, err := s.users.GetInternalIDByUUID(ctx, userUUID)
	if err != nil {
		return nil, err
	}
	for _, line := range in.Items {
		if line.Quantity <= 0 {
			return nil, fmt.Errorf("%w: quantity must be positive", domain.ErrInvalid)
		}
	}
	if err := s.carts.ReplaceForUser(ctx, userID, in.Items); err != nil {
		return nil, err
	}
	return s.List(ctx, userUUID)
}
```



#### `ws/internal/handler/cart_handler.go`

```go
package handler

import (
	"encoding/json"
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type CartHandler struct {
	svc *service.CartService
}

func NewCartHandler(svc *service.CartService) *CartHandler {
	return &CartHandler{svc: svc}
}

func (h *CartHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := domain.UserFromContext(r.Context())
	if !ok {
		response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
		return
	}
	items, err := h.svc.List(r.Context(), claims.UserID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Cart retrieved.", items)
}

func (h *CartHandler) Sync(w http.ResponseWriter, r *http.Request) {
	claims, ok := domain.UserFromContext(r.Context())
	if !ok {
		response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
		return
	}
	var in domain.SyncCartInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}
	items, err := h.svc.Sync(r.Context(), claims.UserID, in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Cart updated.", items)
}
```

---



### 5. Order extensions — list, cancel, charts



#### Append to `ws/internal/repository/order_repository.go`

```go
func (r *OrderRepository) ListSummaries(ctx context.Context, status domain.OrderStatus, limit int) ([]domain.OrderSummary, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `
		SELECT o.order_number, o.status, o.subtotal::text, o.discount_amount::text, o.total::text,
		       u.email, o.created_at
		FROM orders o
		JOIN users u ON u.id = o.user_id
		WHERE ($1 = '' OR o.status = $1)
		ORDER BY o.created_at DESC
		LIMIT $2
	`
	rows, err := r.db.QueryContext(ctx, query, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.OrderSummary{}
	for rows.Next() {
		var s domain.OrderSummary
		if err := rows.Scan(&s.OrderNumber, &s.Status, &s.Subtotal, &s.DiscountAmount, &s.Total, &s.CustomerEmail, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *OrderRepository) MarkCancelled(ctx context.Context, orderID int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE orders SET status = 'cancelled', updated_at = NOW()
		WHERE id = $1 AND status = 'pending'
	`, orderID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("%w: order not pending", domain.ErrInvalid)
	}
	return nil
}

func (r *OrderRepository) SalesByDay(ctx context.Context, days int) ([]domain.SalesDayPoint, error) {
	if days <= 0 {
		days = 7
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT to_char(created_at::date, 'YYYY-MM-DD') AS d,
		       COALESCE(SUM(total), 0)::text
		FROM orders
		WHERE status = 'paid'
		  AND created_at >= NOW() - ($1 || ' days')::interval
		GROUP BY d
		ORDER BY d ASC
	`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.SalesDayPoint{}
	for rows.Next() {
		var p domain.SalesDayPoint
		if err := rows.Scan(&p.Date, &p.Total); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *OrderRepository) CountGroupedByStatus(ctx context.Context) ([]domain.StatusCount, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT status, COUNT(*)::int FROM orders GROUP BY status ORDER BY status
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.StatusCount{}
	for rows.Next() {
		var s domain.StatusCount
		if err := rows.Scan(&s.Status, &s.Count); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
```



#### Append to `ws/internal/service/order_service.go`

```go
func (s *OrderService) Cancel(ctx context.Context, orderNumber string) (domain.Order, error) {
	order, orderID, _, err := s.orders.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		return domain.Order{}, err
	}
	if err := s.orders.MarkCancelled(ctx, orderID); err != nil {
		return domain.Order{}, err
	}
	order.Status = domain.OrderStatusCancelled
	return order, nil
}

func (s *OrderService) ListAdmin(ctx context.Context, status domain.OrderStatus) ([]domain.OrderSummary, error) {
	return s.orders.ListSummaries(ctx, status, 100)
}
```



#### Append to `ws/internal/service/dashboard_service.go`

```go
func (s *DashboardService) Charts(ctx context.Context) (domain.DashboardCharts, error) {
	sales, err := s.orders.SalesByDay(ctx, 7)
	if err != nil {
		return domain.DashboardCharts{}, err
	}
	byStatus, err := s.orders.CountGroupedByStatus(ctx)
	if err != nil {
		return domain.DashboardCharts{}, err
	}
	recent, err := s.orders.ListSummaries(ctx, "", 10)
	if err != nil {
		return domain.DashboardCharts{}, err
	}
	return domain.DashboardCharts{
		SalesByDay:     sales,
		OrdersByStatus: byStatus,
		RecentOrders:   recent,
	}, nil
}
```



#### Append to handlers

`order_handler.go`:

```go
func (h *OrderHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	orderNumber := r.PathValue("order_number")
	order, err := h.svc.Cancel(r.Context(), orderNumber)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Order cancelled.", order)
}

func (h *OrderHandler) ListAdmin(w http.ResponseWriter, r *http.Request) {
	status := domain.OrderStatus(r.URL.Query().Get("status"))
	summaries, err := h.svc.ListAdmin(r.Context(), status)
	if err != nil {
		response.FromError(w, err)
		return
	}
	if summaries == nil {
		summaries = []domain.OrderSummary{}
	}
	response.OK(w, "Orders retrieved.", summaries)
}
```

`dashboard_handler.go`:

```go
func (h *DashboardHandler) Charts(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.Charts(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Dashboard charts retrieved.", data)
}
```

Clear server cart after successful checkout — in `OrderService.Create`, after order insert:

```go
_ = s.carts.ClearForUser(ctx, userID) // inject CartRepository into OrderService
```

---



### 6. Role admin (super_admin)

**Purpose:** Let `super_admin` view every role's permissions and edit **only** `cashier` / `cashier_two`. The `super_admin` role itself is never editable via API (seed / DB only).

**Work order:**

1. Create `role_repository.go` (DB queries)
2. Create `role_admin_service.go` (business rules)
3. Create `role_admin_handler.go` (HTTP)
4. Wire routes in section 9

**Rules (service layer):**

| Rule | Where enforced |
| ---- | -------------- |
| `PUT …/roles/super_admin/permissions` → **403** | `RoleAdminService.UpdatePermissions` |
| Only `cashier` and `cashier_two` slugs are editable | same |
| `permission_keys` must be valid `"resource:action"` strings | service parses with `domain.ParsePermission` |
| `SetRolePermissions` **replaces** all rows in `role_permissions` for that role | repository transaction |

---

#### 6a. Create `ws/internal/repository/role_repository.go`

```go
package repository

import (
	"context"
	"database/sql"
	"errors"

	"golang-monorepo/internal/domain"
)

type RoleRepository struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

// ListRolesWithPermissions returns every role with its current permissions.
// The frontend hides super_admin from the edit UI; the API still lists it for completeness.
func (r *RoleRepository) ListRolesWithPermissions(ctx context.Context) ([]domain.RoleWithPermissions, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT ro.slug, ro.name, p.resource, p.action
		FROM roles ro
		LEFT JOIN role_permissions rp ON rp.role_id = ro.id
		LEFT JOIN permissions p ON p.id = rp.permission_id
		ORDER BY ro.slug, p.resource, p.action
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bySlug := map[string]*domain.RoleWithPermissions{}
	order := []string{}

	for rows.Next() {
		var slug, name string
		var resource, action sql.NullString
		if err := rows.Scan(&slug, &name, &resource, &action); err != nil {
			return nil, err
		}
		role, ok := bySlug[slug]
		if !ok {
			role = &domain.RoleWithPermissions{Slug: slug, Name: name, Permissions: []domain.Permission{}}
			bySlug[slug] = role
			order = append(order, slug)
		}
		if resource.Valid && action.Valid {
			role.Permissions = append(role.Permissions, domain.Permission{
				Resource: domain.Resource(resource.String),
				Action:   domain.Action(action.String),
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]domain.RoleWithPermissions, 0, len(order))
	for _, slug := range order {
		out = append(out, *bySlug[slug])
	}
	return out, nil
}

// SetRolePermissions replaces all permissions for roleSlug with the given keys.
func (r *RoleRepository) SetRolePermissions(
	ctx context.Context,
	roleSlug string,
	permissionKeys []string,
) (domain.RoleWithPermissions, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.RoleWithPermissions{}, err
	}
	defer tx.Rollback()

	var roleID int64
	var roleName string
	err = tx.QueryRowContext(ctx, `
		SELECT id, name FROM roles WHERE slug = $1
	`, roleSlug).Scan(&roleID, &roleName)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RoleWithPermissions{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.RoleWithPermissions{}, err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, roleID); err != nil {
		return domain.RoleWithPermissions{}, err
	}

	perms := make([]domain.Permission, 0, len(permissionKeys))
	for _, key := range permissionKeys {
		p, err := domain.ParsePermission(key)
		if err != nil {
			return domain.RoleWithPermissions{}, err
		}
		perms = append(perms, p)

		_, err = tx.ExecContext(ctx, `
			INSERT INTO role_permissions (role_id, permission_id)
			SELECT $1, id FROM permissions WHERE resource = $2 AND action = $3
		`, roleID, string(p.Resource), string(p.Action))
		if err != nil {
			return domain.RoleWithPermissions{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return domain.RoleWithPermissions{}, err
	}

	return domain.RoleWithPermissions{
		Slug:        roleSlug,
		Name:        roleName,
		Permissions: perms,
	}, nil
}
```

---

#### 6b. Create `ws/internal/service/role_admin_service.go`

```go
package service

import (
	"context"
	"fmt"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

var editableRoleSlugs = map[string]struct{}{
	"cashier":     {},
	"cashier_two": {},
}

type RoleAdminService struct {
	roles *repository.RoleRepository
}

func NewRoleAdminService(roles *repository.RoleRepository) *RoleAdminService {
	return &RoleAdminService{roles: roles}
}

func (s *RoleAdminService) List(ctx context.Context) ([]domain.RoleWithPermissions, error) {
	roles, err := s.roles.ListRolesWithPermissions(ctx)
	if err != nil {
		return nil, err
	}
	if roles == nil {
		return []domain.RoleWithPermissions{}, nil
	}
	return roles, nil
}

func (s *RoleAdminService) UpdatePermissions(
	ctx context.Context,
	roleSlug string,
	in domain.UpdateRolePermissionsInput,
) (domain.RoleWithPermissions, error) {
	if roleSlug == "super_admin" {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: super_admin permissions cannot be changed via API", domain.ErrForbidden)
	}
	if _, ok := editableRoleSlugs[roleSlug]; !ok {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: role %q is not editable", domain.ErrForbidden, roleSlug)
	}
	return s.roles.SetRolePermissions(ctx, roleSlug, in.PermissionKeys)
}
```

---

#### 6c. Create `ws/internal/handler/role_admin_handler.go`

```go
package handler

import (
	"encoding/json"
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type RoleAdminHandler struct {
	svc *service.RoleAdminService
}

func NewRoleAdminHandler(svc *service.RoleAdminService) *RoleAdminHandler {
	return &RoleAdminHandler{svc: svc}
}

func (h *RoleAdminHandler) List(w http.ResponseWriter, r *http.Request) {
	roles, err := h.svc.List(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Roles retrieved.", roles)
}

func (h *RoleAdminHandler) UpdatePermissions(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	var in domain.UpdateRolePermissionsInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	role, err := h.svc.UpdatePermissions(r.Context(), slug, in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Role permissions updated.", role)
}
```

---

#### 6d. Routes (wire in section 9)

| Route                                        | Handler method        | Permission     |
| -------------------------------------------- | --------------------- | -------------- |
| `GET /api/v1/admin/roles`                    | `roleAdmin.List`      | `roles:read`   |
| `PUT /api/v1/admin/roles/{slug}/permissions` | `roleAdmin.UpdatePermissions` | `roles:update` |

```go
roleRepo := repository.NewRoleRepository(db)
roleAdminSvc := service.NewRoleAdminService(roleRepo)
roleAdmin := NewRoleAdminHandler(roleAdminSvc)

mux.Handle("GET /api/v1/admin/roles",
	Chain(http.HandlerFunc(roleAdmin.List), authenticate, perm(domain.ResourceRoles, domain.ActionRead)))
mux.Handle("PUT /api/v1/admin/roles/{slug}/permissions",
	Chain(http.HandlerFunc(roleAdmin.UpdatePermissions), authenticate, perm(domain.ResourceRoles, domain.ActionUpdate)))
```

**Smoke test (after routes wired):**

```bash
# Login as super_admin, copy TOKEN
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/admin/roles | jq .

# Update cashier permissions
curl -s -X PUT -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"permission_keys":["products:read","products:create","products:update","products:delete","categories:read"]}' \
  http://localhost:8080/api/v1/admin/roles/cashier/permissions | jq .

# Must return 403
curl -s -X PUT -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"permission_keys":["products:read"]}' \
  http://localhost:8080/api/v1/admin/roles/super_admin/permissions | jq .
```

---



### 7. User admin (super_admin)

**Purpose:** CRUD for staff and customers. `super_admin` can create/edit/delete users and assign roles — but **never** assign or grant `super_admin` through the API, and **never** delete their own account.

**Work order:**

1. Extend `user_repository.go` (DB queries)
2. Create `user_admin_service.go` (validation + forbidden rules)
3. Create `user_admin_handler.go` (HTTP)
4. Wire routes in section 9

**Rules (service layer — not repository):**

| Rule | Where enforced |
| ---- | -------------- |
| `roles` must not contain `"super_admin"` on create/update | `UserAdminService.Create` / `Update` |
| `DELETE …/users/{id}` where `{id}` == JWT user → **403** | `UserAdminService.Delete` |
| At least one role on create; roles array required on update | service |
| Password min 8 chars when provided | service (same as register) |
| `UpdateAdmin` replaces **all** `user_roles` rows (delete + re-insert) | repository transaction |
| Public `Register` still uses old `Create(…, "user")` — untouched | — |

**Note:** Existing `UserRepository.Create` assigns **one** role (used by public register). Admin create needs **multiple** roles → add `CreateWithRoles` below.

---

#### 7a. Append to `ws/internal/repository/user_repository.go`

```go
func (r *UserRepository) ListAll(ctx context.Context) ([]domain.AdminUser, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT u.uuid, u.name, u.email, u.created_at,
		       COALESCE(string_agg(r.slug, ',' ORDER BY r.slug), '') AS roles_csv
		FROM users u
		LEFT JOIN user_roles ur ON ur.user_id = u.id
		LEFT JOIN roles r ON r.id = ur.role_id
		GROUP BY u.id
		ORDER BY u.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.AdminUser{}
	for rows.Next() {
		var u domain.AdminUser
		var rolesCSV string
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt, &rolesCSV); err != nil {
			return nil, err
		}
		if rolesCSV != "" {
			u.Roles = strings.Split(rolesCSV, ",")
		} else {
			u.Roles = []string{}
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
```

Add `"strings"` to the repository imports.

```go
// CreateWithRoles inserts a user and assigns multiple roles by slug.
func (r *UserRepository) CreateWithRoles(
	ctx context.Context,
	name, email, passwordHash string,
	roleSlugs []string,
) (domain.AdminUser, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.AdminUser{}, err
	}
	defer tx.Rollback()

	var userID int64
	var userUUID string
	err = tx.QueryRowContext(ctx, `
		INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, uuid
	`, name, email, passwordHash).Scan(&userID, &userUUID)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.AdminUser{}, domain.ErrConflict
		}
		return domain.AdminUser{}, err
	}

	for _, slug := range roleSlugs {
		res, err := tx.ExecContext(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1, id FROM roles WHERE slug = $2
		`, userID, slug)
		if err != nil {
			return domain.AdminUser{}, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return domain.AdminUser{}, fmt.Errorf("%w: unknown role %q", domain.ErrInvalid, slug)
		}
	}

	if err := tx.Commit(); err != nil {
		return domain.AdminUser{}, err
	}

	u, err := r.GetByUUID(ctx, userUUID)
	if err != nil {
		return domain.AdminUser{}, err
	}
	return domain.AdminUser{
		ID: u.ID, Name: u.Name, Email: u.Email, Roles: roleSlugs, CreatedAt: u.CreatedAt,
	}, nil
}

func (r *UserRepository) UpdateAdmin(
	ctx context.Context,
	userUUID string,
	name, email, passwordHash *string,
	roleSlugs []string,
) (domain.AdminUser, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.AdminUser{}, err
	}
	defer tx.Rollback()

	var userID int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM users WHERE uuid = $1`, userUUID).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.AdminUser{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.AdminUser{}, err
	}

	if name != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE users SET name = $1, updated_at = NOW() WHERE id = $2`, *name, userID); err != nil {
			return domain.AdminUser{}, err
		}
	}
	if email != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE users SET email = $1, updated_at = NOW() WHERE id = $2`, *email, userID); err != nil {
			if isUniqueViolation(err) {
				return domain.AdminUser{}, domain.ErrConflict
			}
			return domain.AdminUser{}, err
		}
	}
	if passwordHash != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2`, *passwordHash, userID); err != nil {
			return domain.AdminUser{}, err
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM user_roles WHERE user_id = $1`, userID); err != nil {
		return domain.AdminUser{}, err
	}
	for _, slug := range roleSlugs {
		res, err := tx.ExecContext(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1, id FROM roles WHERE slug = $2
		`, userID, slug)
		if err != nil {
			return domain.AdminUser{}, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return domain.AdminUser{}, fmt.Errorf("%w: unknown role %q", domain.ErrInvalid, slug)
		}
	}

	if err := tx.Commit(); err != nil {
		return domain.AdminUser{}, err
	}

	users, err := r.ListAll(ctx)
	if err != nil {
		return domain.AdminUser{}, err
	}
	for _, u := range users {
		if u.ID == userUUID {
			return u, nil
		}
	}
	return domain.AdminUser{}, domain.ErrNotFound
}

func (r *UserRepository) DeleteByUUID(ctx context.Context, userUUID string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE uuid = $1`, userUUID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
```

Add `"fmt"` to imports if not already present.

---

#### 7b. Create `ws/internal/service/user_admin_service.go`

```go
package service

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"golang-monorepo/internal/config"
	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

var assignableRoleSlugs = map[string]struct{}{
	"user":        {},
	"cashier":     {},
	"cashier_two": {},
}

type UserAdminService struct {
	users *repository.UserRepository
	cfg   *config.Config
}

func NewUserAdminService(users *repository.UserRepository, cfg *config.Config) *UserAdminService {
	return &UserAdminService{users: users, cfg: cfg}
}

func (s *UserAdminService) List(ctx context.Context) ([]domain.AdminUser, error) {
	users, err := s.users.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	if users == nil {
		return []domain.AdminUser{}, nil
	}
	return users, nil
}

func (s *UserAdminService) Create(ctx context.Context, in domain.CreateAdminUserInput) (domain.AdminUser, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))
	in.Password = strings.TrimSpace(in.Password)

	if in.Name == "" || in.Email == "" || in.Password == "" {
		return domain.AdminUser{}, fmt.Errorf("%w: name, email, and password are required", domain.ErrInvalid)
	}
	if len(in.Password) < 8 {
		return domain.AdminUser{}, fmt.Errorf("%w: password must be at least 8 characters", domain.ErrInvalid)
	}
	if len(in.Roles) == 0 {
		return domain.AdminUser{}, fmt.Errorf("%w: at least one role is required", domain.ErrInvalid)
	}
	if err := validateAssignableRoles(in.Roles); err != nil {
		return domain.AdminUser{}, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.cfg.BcryptRounds)
	if err != nil {
		return domain.AdminUser{}, err
	}
	return s.users.CreateWithRoles(ctx, in.Name, in.Email, string(hash), in.Roles)
}

func (s *UserAdminService) Update(
	ctx context.Context,
	targetUUID string,
	in domain.UpdateAdminUserInput,
) (domain.AdminUser, error) {
	if len(in.Roles) == 0 {
		return domain.AdminUser{}, fmt.Errorf("%w: roles are required", domain.ErrInvalid)
	}
	if err := validateAssignableRoles(in.Roles); err != nil {
		return domain.AdminUser{}, err
	}

	var name, email, passwordHash *string
	if in.Name != nil {
		trimmed := strings.TrimSpace(*in.Name)
		if trimmed == "" {
			return domain.AdminUser{}, fmt.Errorf("%w: name cannot be empty", domain.ErrInvalid)
		}
		name = &trimmed
	}
	if in.Email != nil {
		trimmed := strings.TrimSpace(strings.ToLower(*in.Email))
		if trimmed == "" {
			return domain.AdminUser{}, fmt.Errorf("%w: email cannot be empty", domain.ErrInvalid)
		}
		email = &trimmed
	}
	if in.Password != nil {
		trimmed := strings.TrimSpace(*in.Password)
		if trimmed != "" {
			if len(trimmed) < 8 {
				return domain.AdminUser{}, fmt.Errorf("%w: password must be at least 8 characters", domain.ErrInvalid)
			}
			hash, err := bcrypt.GenerateFromPassword([]byte(trimmed), s.cfg.BcryptRounds)
			if err != nil {
				return domain.AdminUser{}, err
			}
			h := string(hash)
			passwordHash = &h
		}
	}

	return s.users.UpdateAdmin(ctx, targetUUID, name, email, passwordHash, in.Roles)
}

func (s *UserAdminService) Delete(ctx context.Context, actorUUID, targetUUID string) error {
	if actorUUID == targetUUID {
		return fmt.Errorf("%w: you cannot delete your own account", domain.ErrForbidden)
	}
	return s.users.DeleteByUUID(ctx, targetUUID)
}

func validateAssignableRoles(slugs []string) error {
	for _, slug := range slugs {
		if slug == "super_admin" {
			return fmt.Errorf("%w: super_admin cannot be assigned via API", domain.ErrForbidden)
		}
		if _, ok := assignableRoleSlugs[slug]; !ok {
			return fmt.Errorf("%w: unknown or forbidden role %q", domain.ErrInvalid, slug)
		}
	}
	return nil
}
```

---

#### 7c. Create `ws/internal/handler/user_admin_handler.go`

```go
package handler

import (
	"encoding/json"
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type UserAdminHandler struct {
	svc *service.UserAdminService
}

func NewUserAdminHandler(svc *service.UserAdminService) *UserAdminHandler {
	return &UserAdminHandler{svc: svc}
}

func (h *UserAdminHandler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.List(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Users retrieved.", users)
}

func (h *UserAdminHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in domain.CreateAdminUserInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}
	user, err := h.svc.Create(r.Context(), in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.Created(w, "User created.", user)
}

func (h *UserAdminHandler) Update(w http.ResponseWriter, r *http.Request) {
	targetUUID := r.PathValue("id")

	var in domain.UpdateAdminUserInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}
	user, err := h.svc.Update(r.Context(), targetUUID, in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "User updated.", user)
}

func (h *UserAdminHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, ok := domain.UserFromContext(r.Context())
	if !ok {
		response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
		return
	}
	targetUUID := r.PathValue("id")

	if err := h.svc.Delete(r.Context(), claims.UserID, targetUUID); err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "User deleted.", nil)
}
```

---

#### 7d. Routes (wire in section 9)

| Route                             | Handler method       | Permission     |
| --------------------------------- | -------------------- | -------------- |
| `GET /api/v1/admin/users`         | `userAdmin.List`     | `users:read`   |
| `POST /api/v1/admin/users`        | `userAdmin.Create`   | `users:create` |
| `PATCH /api/v1/admin/users/{id}`  | `userAdmin.Update`   | `users:update` |
| `DELETE /api/v1/admin/users/{id}` | `userAdmin.Delete`   | `users:delete` |

```go
userAdminSvc := service.NewUserAdminService(userRepo, cfg)
userAdmin := NewUserAdminHandler(userAdminSvc)

mux.Handle("GET /api/v1/admin/users",
	Chain(http.HandlerFunc(userAdmin.List), authenticate, perm(domain.ResourceUsers, domain.ActionRead)))
mux.Handle("POST /api/v1/admin/users",
	Chain(http.HandlerFunc(userAdmin.Create), authenticate, perm(domain.ResourceUsers, domain.ActionCreate)))
mux.Handle("PATCH /api/v1/admin/users/{id}",
	Chain(http.HandlerFunc(userAdmin.Update), authenticate, perm(domain.ResourceUsers, domain.ActionUpdate)))
mux.Handle("DELETE /api/v1/admin/users/{id}",
	Chain(http.HandlerFunc(userAdmin.Delete), authenticate, perm(domain.ResourceUsers, domain.ActionDelete)))
```

**Smoke test:**

```bash
# List users
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/admin/users | jq .

# Create cashier
curl -s -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"New Cashier","email":"cashier2@example.com","password":"password123","roles":["cashier"]}' \
  http://localhost:8080/api/v1/admin/users | jq .

# Must return 403 — cannot assign super_admin
curl -s -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"Bad","email":"bad@example.com","password":"password123","roles":["super_admin"]}' \
  http://localhost:8080/api/v1/admin/users | jq .

# Must return 403 — cannot delete yourself (use your own UUID from /auth/me)
curl -s -X DELETE -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/admin/users/YOUR_UUID_HERE | jq .
```

---



### 8. Prestige list

**Purpose:** Read-only admin table of all prestige passes (active and expired). Used by `/admin/prestige` in the frontend.

**Work order:**

1. Append `ListAll` to `prestige_repository.go`
2. Append `ListPrestige` to `dashboard_service.go` (reuses existing `prestige` repo)
3. Append `ListPrestige` to `dashboard_handler.go`
4. Wire route in section 9

---

#### 8a. Append to `ws/internal/repository/prestige_repository.go`

Add `"golang-monorepo/internal/domain"` to imports.

```go
func (r *PrestigeRepository) ListAll(ctx context.Context) ([]domain.PrestigePassRow, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT up.id, u.uuid, u.email, u.name, up.granted_at, up.expires_at, up.source_order_id,
		       (up.expires_at > NOW()) AS active
		FROM user_prestige up
		JOIN users u ON u.id = up.user_id
		ORDER BY up.expires_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.PrestigePassRow{}
	for rows.Next() {
		var row domain.PrestigePassRow
		var sourceOrderID sql.NullInt64
		if err := rows.Scan(
			&row.ID,
			&row.UserID,
			&row.UserEmail,
			&row.UserName,
			&row.GrantedAt,
			&row.ExpiresAt,
			&sourceOrderID,
			&row.Active,
		); err != nil {
			return nil, err
		}
		if sourceOrderID.Valid {
			row.SourceOrderID = &sourceOrderID.Int64
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
```

> `source_order_id` is nullable — scan into `sql.NullInt64`, then set `row.SourceOrderID` only when valid.

---

#### 8b. Append to `ws/internal/service/dashboard_service.go`

```go
func (s *DashboardService) ListPrestige(ctx context.Context) ([]domain.PrestigePassRow, error) {
	rows, err := s.prestige.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return []domain.PrestigePassRow{}, nil
	}
	return rows, nil
}
```

---

#### 8c. Append to `ws/internal/handler/dashboard_handler.go`

```go
func (h *DashboardHandler) ListPrestige(w http.ResponseWriter, r *http.Request) {
	rows, err := h.svc.ListPrestige(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, "Prestige passes retrieved.", rows)
}
```

---

#### 8d. Route (wire in section 9)

| Route                        | Handler method          | Permission           |
| ---------------------------- | ----------------------- | -------------------- |
| `GET /api/v1/admin/prestige` | `dashboard.ListPrestige` | `user_prestige:read` |

```go
mux.Handle("GET /api/v1/admin/prestige",
	Chain(http.HandlerFunc(dashboard.ListPrestige), authenticate,
		perm(domain.ResourceUserPrestige, domain.ActionRead)))
```

**Smoke test:**

```bash
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/admin/prestige | jq .
# Expect array of { id, user_id, user_email, user_name, granted_at, expires_at, source_order_id, active }
```

---



### 9. Routes summary

Add to `routes.go`:

```go
	cartRepo := repository.NewCartRepository(db)
	cartSvc := service.NewCartService(cartRepo, userRepo)
	carts := NewCartHandler(cartSvc)

	mux.Handle("GET /api/v1/cart", Chain(http.HandlerFunc(carts.List), authenticate))
	mux.Handle("PUT /api/v1/cart", Chain(http.HandlerFunc(carts.Sync), authenticate))

	mux.Handle("GET /api/v1/admin/orders",
		Chain(http.HandlerFunc(orders.ListAdmin), authenticate, perm(domain.ResourcePayments, domain.ActionRead)))
	mux.Handle("PATCH /api/v1/orders/{order_number}/cancel",
		Chain(http.HandlerFunc(orders.Cancel), authenticate, perm(domain.ResourcePayments, domain.ActionUpdate)))

	mux.Handle("GET /api/v1/admin/dashboard/charts",
		Chain(http.HandlerFunc(dashboard.Charts), authenticate, perm(domain.ResourceProducts, domain.ActionRead)))

	mux.Handle("GET /api/v1/admin/prestige",
		Chain(http.HandlerFunc(dashboard.ListPrestige), authenticate,
			perm(domain.ResourceUserPrestige, domain.ActionRead)))

	// roleAdmin, userAdmin — see sections 6–7
```

---



## Part B — Staff vs customer routing



### 10. Auth helpers

#### Extend `site/apps/web/src/types/api.ts`

```ts
export type AdminResource =
  | "categories"
  | "products"
  | "user_prestige"
  | "payments"
  | "roles"
  | "users"
```

#### Update `site/apps/web/src/stores/auth-store.ts`

```ts
/** Any admin-panel read permission → staff (not a shop customer). Custom roles work automatically. */
const STAFF_RESOURCES: AdminResource[] = [
  "products",
  "categories",
  "user_prestige",
  "payments",
  "roles",
  "users",
]

can: (resource, action) => {
  const user = get().user
  if (!user) return false
  return user.permissions.some(
    (p) => p.resource === resource && p.action === action
  )
},

hasAdminAccess: () => {
  const { can } = get()
  return STAFF_RESOURCES.some((resource) => can(resource, "read"))
},

isStaff: () => get().hasAdminAccess(),
```

**Rules:**

- `can()` checks `user.permissions` only — **no hardcoded role slugs** and no `super_admin` shortcut (the API loads all permissions for super_admin).
- Default customer role (`user`) has **no** admin permissions → `isStaff()` is `false` → full shop/cart/checkout access.
- Custom staff roles work automatically once they have any `*:read` permission in `STAFF_RESOURCES`.



#### Create `site/apps/web/src/components/auth/require-customer.tsx`

```tsx
import { Navigate, Outlet } from "react-router-dom"

import { useAuthStore } from "@/stores/auth-store"

/** Blocks staff from shop/cart/checkout — they belong in /admin. */
export function RequireCustomer() {
  const isStaff = useAuthStore((s) => s.isStaff)

  if (isStaff()) {
    return <Navigate to="/admin/dashboard" replace />
  }

  return <Outlet />
}
```



#### Create `site/apps/web/src/components/auth/require-staff.tsx`

```tsx
import { Navigate, Outlet } from "react-router-dom"

import { useAuthStore } from "@/stores/auth-store"

export function RequireStaff() {
  const hasAdminAccess = useAuthStore((s) => s.hasAdminAccess)

  if (!hasAdminAccess()) {
    return <Navigate to="/" replace />
  }

  return <Outlet />
}
```

---



### 11. Fix `router.tsx`

**Remove** `cart` and `checkout` from `/admin`. Put them under shop with guards:

```tsx
import { RequireCustomer } from "@/components/auth/require-customer"
import { RequireStaff } from "@/components/auth/require-staff"
import { PaymentsAdminPage } from "@/features/admin/payments-admin-page"
import { PrestigeAdminPage } from "@/features/admin/prestige-admin-page"
import { RolesAdminPage } from "@/features/admin/roles-admin-page"
import { UsersAdminPage } from "@/features/admin/users-admin-page"

export const router = createBrowserRouter([
  {
    path: "/",
    element: <AppShell />,
    children: [
      {
        element: <RequireCustomer />,
        children: [
          { index: true, element: <CatalogPage /> },
          {
            element: <RequireAuth />,
            children: [
              { path: "cart", element: <CartPage /> },
              { path: "checkout", element: <CheckoutPage /> },
            ],
          },
        ],
      },
      { path: "login", element: <LoginPage /> },
      { path: "register", element: <RegisterPage /> },
    ],
  },
  {
    path: "/admin",
    element: <RequireAuth />,
    children: [
      {
        element: <RequireStaff />,
        children: [
          {
            element: <AdminLayout />,
            children: [
              { index: true, element: <AdminIndexRedirect /> },
              {
                element: <RequirePermission resource="products" />,
                children: [
                  { path: "dashboard", element: <DashboardPage /> },
                  { path: "products", element: <ProductsAdminPage /> },
                ],
              },
              {
                element: <RequirePermission resource="categories" />,
                children: [{ path: "categories", element: <CategoriesAdminPage /> }],
              },
              {
                element: <RequirePermission resource="payments" />,
                children: [{ path: "payments", element: <PaymentsAdminPage /> }],
              },
              {
                element: <RequirePermission resource="user_prestige" />,
                children: [{ path: "prestige", element: <PrestigeAdminPage /> }],
              },
              {
                element: <RequirePermission resource="roles" action="read" />,
                children: [{ path: "roles", element: <RolesAdminPage /> }],
              },
              {
                element: <RequirePermission resource="users" action="read" />,
                children: [{ path: "users", element: <UsersAdminPage /> }],
              },
            ],
          },
        ],
      },
    ],
  },
])
```

Update `RequirePermission` to accept `resource: AdminResource` including `"roles" | "users"`.

(The `AdminResource` type is defined in section 10 — no duplicate block needed here.)

---



### 12. Admin layout — remove Shop link



#### Replace `site/apps/web/src/features/admin/admin-layout.tsx`

Remove the **Shop** button entirely. Staff stay in admin. Update empty-state link to `/login` instead of `/`.

Add nav items:

```tsx
{ to: "/admin/roles", label: "Roles", resource: "roles" as const },
{ to: "/admin/users", label: "Users", resource: "users" as const },
```

Filter with `can(item.resource, "read")` — any role with the matching permission sees that nav item (including custom roles).

---



### 13. App shell — customers only

Update `site/apps/web/src/components/layout/app-shell.tsx`:

```tsx
import { Link, Navigate, Outlet, useNavigate } from "react-router-dom"
// ...

export function AppShell() {
  const cartCount = useCartStore((s) => s.totalItems())
  const user = useAuthStore((s) => s.user)
  const hasAdminAccess = useAuthStore((s) => s.hasAdminAccess)
  const isStaff = useAuthStore((s) => s.isStaff)
  const clearSession = useAuthStore((s) => s.clearSession)

  // Staff belong in /admin — guard even if they reach AppShell directly
  if (user && isStaff()) {
    return <Navigate to="/admin/dashboard" replace />
  }

  return (
    // ...
    {user ? (
      <>
        {hasAdminAccess() && (
          <Button render={<Link to="/admin" />}>Admin</Button>
        )}
        {user && !isStaff() && (
          <Button render={<Link to="/cart" />}>
            <ShoppingCart />
            {cartCount > 0 && <Badge>{cartCount}</Badge>}
          </Button>
        )}
        {/* name + logout */}
      </>
    ) : (
      /* login button */
    )}
  )
}
```

| Guard | Purpose |
| ----- | ------- |
| Early `Navigate` | Staff who land on `/` go straight to admin |
| `{user && !isStaff() && …}` cart button | Hide cart UI for staff (belt-and-suspenders) |
| `RequireCustomer` in router | Blocks staff from `/cart` / `/checkout` routes |

---



## Part C — Server-synced cart UI (`/cart`)



### 14. API + hooks



#### `site/apps/web/src/api/cart.ts`

```ts
import { apiClient, unwrap } from "@/api/client"
import type { ApiEnvelope } from "@/types/api"

export type ServerCartItem = {
  product_id: string
  product_name: string
  product_slug: string
  price: string
  quantity: number
}

export function fetchCart() {
  return unwrap(
    apiClient.get<ApiEnvelope<ServerCartItem[]>>("/api/v1/cart"),
  )
}

export function syncCart(items: { product_id: string; quantity: number }[]) {
  return unwrap(
    apiClient.put<ApiEnvelope<ServerCartItem[]>>("/api/v1/cart", { items }),
  )
}
```



#### `site/apps/web/src/hooks/use-server-cart.ts`

```ts
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import { fetchCart, syncCart } from "@/api/cart"

export function useServerCart() {
  return useQuery({
    queryKey: ["cart"],
    queryFn: fetchCart,
  })
}

export function useSyncCart() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: syncCart,
    onSuccess: () => qc.invalidateQueries({ queryKey: ["cart"] }),
  })
}
```

#### Cart sync — login + add to cart

**Zustand** (`cart-store`) is the guest buffer and local badge counter. **Server** (`PUT /api/v1/cart`) is the source of truth for logged-in customers.

| Event | Who | Action |
| ----- | --- | ------ |
| Add to cart | Guest | Local Zustand only → optional redirect to login |
| Add to cart | Logged-in customer | `addItem` → `syncCart.mutate(full snapshot)` |
| Login success | Customer (not staff) | `await syncCart(local)` → `clearCart()` |
| Login success | Staff | Skip cart merge → `/admin/dashboard` |
| Cart page | Logged-in customer | `useServerCart()` reads server; mutations via `useSyncCart()` |

> **Common mistake:** Do **not** put cart merge code in the component body — it runs every render. It belongs **inside `onSubmit`** after `setSession`.

##### `site/apps/web/src/features/auth/login-page.tsx`

Imports: `useCartStore`, `syncCart` from `@/api/cart`.

```tsx
async function onSubmit(e: React.FormEvent) {
  e.preventDefault()
  // ...
  try {
    const data = await login({ email, password })
    setSession(data.user, data.token)

    const staff = useAuthStore.getState().hasAdminAccess()

    // Merge guest Zustand cart → server (customers only)
    if (!staff) {
      const localItems = useCartStore.getState().items
      if (localItems.length > 0) {
        await syncCart(
          localItems.map((i) => ({
            product_id: i.product.id,
            quantity: i.quantity,
          })),
        )
        useCartStore.getState().clearCart()
      }
    }

    if (staff) {
      navigate("/admin/dashboard", { replace: true })
    } else {
      navigate(from, { replace: true })
    }
  } catch (err) {
    // ...
  }
}
```

##### `site/apps/web/src/features/catalog/product-card.tsx`

Imports: `useSyncCart` from `@/hooks/use-server-cart`.

```tsx
const user = useAuthStore((s) => s.user)
const isStaff = useAuthStore((s) => s.isStaff)
const addItem = useCartStore((s) => s.addItem)
const syncCart = useSyncCart()

function handleAddToCart() {
  addItem(product, 1)

  if (!user) {
    navigate("/login", { state: { from: "/" } })
    return
  }

  if (isStaff()) return

  const items = useCartStore.getState().items
  syncCart.mutate(
    items.map((i) => ({
      product_id: i.product.id,
      quantity: i.quantity,
    })),
  )
}
```

---



### 15. Cart page with Table

Install if needed:

```bash
cd site
npx shadcn@latest add table -c apps/web
```



#### Replace `site/apps/web/src/features/cart/cart-page.tsx`

```tsx
import { Link, useNavigate } from "react-router-dom"
import { Minus, Plus, Trash2 } from "lucide-react"

import { Button } from "@workspace/ui/components/button"
import { Card, CardContent } from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import { useSyncCart, useServerCart } from "@/hooks/use-server-cart"
import { useAuthStore } from "@/stores/auth-store"

export function CartPage() {
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const { data: items = [], isLoading, error } = useServerCart()
  const syncCart = useSyncCart()

  const subtotal = items.reduce(
    (sum, i) => sum + parseFloat(i.price) * i.quantity,
    0,
  )
  const hasPrestige = user?.prestige.active ?? false
  const discountEligible = hasPrestige && subtotal >= 800
  const estimatedDiscount = discountEligible ? subtotal * 0.3 : 0
  const estimatedTotal = subtotal - estimatedDiscount

  function updateQty(productId: string, quantity: number) {
    const next = items
      .map((i) =>
        i.product_id === productId ? { ...i, quantity } : i,
      )
      .filter((i) => i.quantity > 0)
      .map((i) => ({ product_id: i.product_id, quantity: i.quantity }))
    syncCart.mutate(next)
  }

  if (isLoading) {
    return <Skeleton className="h-48 w-full" />
  }

  if (error) {
    return (
      <p className="text-destructive text-sm">
        {error instanceof Error ? error.message : "Failed to load cart"}
      </p>
    )
  }

  if (items.length === 0) {
    return (
      <div className="space-y-4 text-center">
        <h1 className="text-2xl font-semibold">Your cart</h1>
        <p className="text-muted-foreground text-sm">Your cart is empty.</p>
        <Button render={<Link to="/" />} nativeButton={false}>
          Continue shopping
        </Button>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">Your cart</h1>

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Product</TableHead>
            <TableHead>Price</TableHead>
            <TableHead className="w-[140px]">Qty</TableHead>
            <TableHead className="text-right">Line total</TableHead>
            <TableHead className="w-[60px]" />
          </TableRow>
        </TableHeader>
        <TableBody>
          {items.map((item) => (
            <TableRow key={item.product_id}>
              <TableCell className="font-medium">{item.product_name}</TableCell>
              <TableCell>₱{item.price}</TableCell>
              <TableCell>
                <div className="flex items-center gap-1">
                  <Button
                    variant="outline"
                    size="icon-sm"
                    onClick={() => updateQty(item.product_id, item.quantity - 1)}
                  >
                    <Minus className="size-4" />
                  </Button>
                  <span className="w-6 text-center">{item.quantity}</span>
                  <Button
                    variant="outline"
                    size="icon-sm"
                    onClick={() => updateQty(item.product_id, item.quantity + 1)}
                  >
                    <Plus className="size-4" />
                  </Button>
                </div>
              </TableCell>
              <TableCell className="text-right">
                ₱{(parseFloat(item.price) * item.quantity).toFixed(2)}
              </TableCell>
              <TableCell>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  onClick={() => updateQty(item.product_id, 0)}
                >
                  <Trash2 className="size-4" />
                </Button>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>

      <Card>
        <CardContent className="space-y-2 pt-6">
          <div className="flex justify-between text-sm">
            <span>Subtotal</span>
            <span>₱{subtotal.toFixed(2)}</span>
          </div>
          {discountEligible && (
            <div className="flex justify-between text-sm text-green-600">
              <span>Est. prestige discount (30%)</span>
              <span>-₱{estimatedDiscount.toFixed(2)}</span>
            </div>
          )}
          <div className="flex justify-between font-semibold">
            <span>Est. total</span>
            <span>₱{estimatedTotal.toFixed(2)}</span>
          </div>
          <Button className="w-full" onClick={() => navigate("/checkout")}>
            Proceed to checkout
          </Button>
        </CardContent>
      </Card>
    </div>
  )
}
```

> Each user only sees their own cart — enforced by `user_id` in `cart_items` + JWT on every request.

---



## Part D — Counter payment UI



### 16. Install QR scanner

```bash
cd site
npm install html5-qrcode
```

---



### 17. Payments admin page

Create `site/apps/web/src/features/admin/payments-admin-page.tsx`:

```tsx
import { useCallback, useEffect, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Html5QrcodeScanner } from "html5-qrcode"

import { Button } from "@workspace/ui/components/button"
import { Card, CardContent, CardHeader, CardTitle } from "@workspace/ui/components/card"
import { Input } from "@workspace/ui/components/input"
import { Label } from "@workspace/ui/components/label"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import { confirmOrderPayment, cancelOrder, fetchAdminOrders } from "@/api/orders"
import { usePermissions } from "@/hooks/use-permissions"

export function PaymentsAdminPage() {
  const { can } = usePermissions()
  const qc = useQueryClient()
  const [manualNumber, setManualNumber] = useState("")
  const [scanResult, setScanResult] = useState<string | null>(null)

  const { data: pending = [] } = useQuery({
    queryKey: ["admin", "orders", "pending"],
    queryFn: () => fetchAdminOrders("pending"),
  })

  const payMutation = useMutation({
    mutationFn: confirmOrderPayment,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["admin", "orders"] })
      qc.invalidateQueries({ queryKey: ["admin", "dashboard"] })
      setManualNumber("")
      setScanResult(null)
    },
  })

  const cancelMutation = useMutation({
    mutationFn: cancelOrder,
    onSuccess: () => qc.invalidateQueries({ queryKey: ["admin", "orders"] }),
  })

  function resolveOrderNumber(raw: string): string {
    try {
      const parsed = JSON.parse(raw) as { order_number?: string }
      if (parsed.order_number) return parsed.order_number
    } catch {
      /* plain order number */
    }
    return raw.trim()
  }

  const handleScan = useCallback((decoded: string) => {
    setScanResult(decoded)
    setManualNumber(resolveOrderNumber(decoded))
  }, [])

  useEffect(() => {
    const scanner = new Html5QrcodeScanner(
      "qr-reader",
      { fps: 10, qrbox: { width: 250, height: 250 } },
      false,
    )
    scanner.render(handleScan, () => {})
    return () => {
      scanner.clear().catch(() => {})
    }
  }, [handleScan])

  const activeOrderNumber = manualNumber.trim()

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">Counter — Confirm payment</h1>
      <p className="text-muted-foreground text-sm">
        Scan the customer's QR (from their phone screenshot) or type the
        order number if scanning fails.
      </p>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Scan QR</CardTitle>
          </CardHeader>
          <CardContent>
            <div id="qr-reader" className="w-full" />
            {scanResult && (
              <p className="mt-2 text-xs text-muted-foreground break-all">
                Scanned: {scanResult}
              </p>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Manual entry</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="order-number">Order number</Label>
              <Input
                id="order-number"
                placeholder="ORD-20260831-AB12CD34"
                value={manualNumber}
                onChange={(e) => setManualNumber(e.target.value)}
              />
            </div>
            {can("payments", "update") && (
              <div className="flex gap-2">
                <Button
                  disabled={!activeOrderNumber || payMutation.isPending}
                  onClick={() => payMutation.mutate(activeOrderNumber)}
                >
                  Confirm payment
                </Button>
                <Button
                  variant="destructive"
                  disabled={!activeOrderNumber || cancelMutation.isPending}
                  onClick={() => cancelMutation.mutate(activeOrderNumber)}
                >
                  Cancel order
                </Button>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <div>
        <h2 className="mb-2 text-lg font-medium">Pending orders</h2>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Order #</TableHead>
              <TableHead>Customer</TableHead>
              <TableHead>Total</TableHead>
              <TableHead>Created</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {pending.map((o) => (
              <TableRow key={o.order_number}>
                <TableCell className="font-mono text-sm">{o.order_number}</TableCell>
                <TableCell>{o.customer_email}</TableCell>
                <TableCell>₱{o.total}</TableCell>
                <TableCell>{new Date(o.created_at).toLocaleString()}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
    </div>
  )
}
```



#### Extend `site/apps/web/src/api/orders.ts`

Add imports: `Order`, `OrderSummary` from `@/types/api`.

```ts
export function confirmOrderPayment(orderNumber: string) {
  return unwrap(
    apiClient.patch<ApiEnvelope<Order>>(`/api/v1/orders/${orderNumber}/pay`),
  )
}

export function cancelOrder(orderNumber: string) {
  return unwrap(
    apiClient.patch<ApiEnvelope<Order>>(`/api/v1/orders/${orderNumber}/cancel`),
  )
}

export function fetchAdminOrders(status?: "pending" | "paid" | "cancelled") {
  return unwrap(
    apiClient.get<ApiEnvelope<OrderSummary[]>>("/api/v1/admin/orders", {
      params: status ? { status } : undefined,
    }),
  )
}
```

#### `payments-admin-page.tsx` — mount QR scanner in `useEffect`

The scanner must be mounted once; do **not** leave `handleScan` unused.

```tsx
import { useCallback, useEffect, useState } from "react"
// ...

function resolveOrderNumber(raw: string): string {
  try {
    const parsed = JSON.parse(raw) as { order_number?: string }
    if (parsed.order_number) return parsed.order_number
  } catch {
    /* plain order number */
  }
  return raw.trim()
}

export function PaymentsAdminPage() {
  // ... queries + mutations ...

  const handleScan = useCallback((decoded: string) => {
    setScanResult(decoded)
    setManualNumber(resolveOrderNumber(decoded))
  }, [])

  useEffect(() => {
    const scanner = new Html5QrcodeScanner(
      "qr-reader",
      { fps: 10, qrbox: { width: 250, height: 250 } },
      false,
    )
    scanner.render(handleScan, () => {})
    return () => {
      scanner.clear().catch(() => {})
    }
  }, [handleScan])

  // ... rest of JSX (manual entry + pending table) ...
}
```

---



## Part E — Dashboard charts (recharts)



### 18. Install chart components

```bash
cd site
npm install recharts
npx shadcn@latest add chart -c apps/web
```

---



### 19. Dashboard page with charts



#### Extend `site/apps/web/src/api/dashboard.ts`

```ts
import { apiClient, unwrap } from "@/api/client"
import type { ApiEnvelope, DashboardCharts, DashboardStats } from "@/types/api"

export function fetchDashboardStats() {
  return unwrap(
    apiClient.get<ApiEnvelope<DashboardStats>>("/api/v1/admin/dashboard"),
  )
}

export function fetchDashboardCharts() {
  return unwrap(
    apiClient.get<ApiEnvelope<DashboardCharts>>("/api/v1/admin/dashboard/charts"),
  )
}
```

#### Append to `site/apps/web/src/types/api.ts`

```ts
export type OrderStatus = "pending" | "paid" | "cancelled"

export type OrderSummary = {
  order_number: string
  status: OrderStatus
  subtotal: string
  discount_amount: string
  total: string
  customer_email?: string
  created_at: string
}

export type SalesDayPoint = {
  date: string
  total: string
}

export type StatusCount = {
  status: OrderStatus
  count: number
}

export type DashboardCharts = {
  sales_by_day: SalesDayPoint[]
  orders_by_status: StatusCount[]
  recent_orders: OrderSummary[]
}
```

> Update existing `Order.status` fields to use `OrderStatus` instead of inline unions.



#### Replace `site/apps/web/src/features/admin/dashboard-page.tsx`

```tsx
import { useQuery } from "@tanstack/react-query"
import { Bar, BarChart, CartesianGrid, XAxis, Pie, PieChart, Cell } from "recharts"

import { Card, CardContent, CardHeader, CardTitle } from "@workspace/ui/components/card"
import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
} from "@workspace/ui/components/chart"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import { fetchDashboardStats, fetchDashboardCharts } from "@/api/dashboard"

const STATUS_COLORS: Record<string, string> = {
  pending: "hsl(var(--chart-1))",
  paid: "hsl(var(--chart-2))",
  cancelled: "hsl(var(--chart-3))",
}

export function DashboardPage() {
  const statsQuery = useQuery({
    queryKey: ["admin", "dashboard", "stats"],
    queryFn: fetchDashboardStats,
  })
  const chartsQuery = useQuery({
    queryKey: ["admin", "dashboard", "charts"],
    queryFn: fetchDashboardCharts,
  })

  if (statsQuery.isLoading || chartsQuery.isLoading) {
    return <Skeleton className="h-96 w-full" />
  }

  const stats = statsQuery.data
  const charts = chartsQuery.data
  if (!stats || !charts) return null

  const cards = [
    { label: "Total sales (paid)", value: `₱${stats.total_sales}` },
    { label: "Pending orders", value: stats.pending_orders },
    { label: "Total users", value: stats.total_users },
    { label: "Active prestige", value: stats.active_prestige },
  ]

  return (
    <div className="space-y-8">
      <h1 className="text-2xl font-semibold">Dashboard</h1>

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {cards.map((c) => (
          <Card key={c.label}>
            <CardHeader className="pb-2">
              <CardTitle className="text-sm font-medium text-muted-foreground">
                {c.label}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-2xl font-semibold">{c.value}</p>
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Sales (last 7 days, paid)</CardTitle>
          </CardHeader>
          <CardContent>
            <ChartContainer config={{ total: { label: "Sales", color: "hsl(var(--chart-1))" } }} className="h-[240px] w-full">
              <BarChart data={charts.sales_by_day}>
                <CartesianGrid vertical={false} />
                <XAxis dataKey="date" tickLine={false} axisLine={false} fontSize={12} />
                <ChartTooltip content={<ChartTooltipContent />} />
                <Bar dataKey="total" fill="var(--color-total)" radius={4} />
              </BarChart>
            </ChartContainer>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Orders by status</CardTitle>
          </CardHeader>
          <CardContent>
            <ChartContainer config={{ count: { label: "Orders" } }} className="mx-auto h-[240px] w-full max-w-[280px]">
              <PieChart>
                <ChartTooltip content={<ChartTooltipContent />} />
                <Pie data={charts.orders_by_status} dataKey="count" nameKey="status" innerRadius={50}>
                  {charts.orders_by_status.map((entry) => (
                    <Cell key={entry.status} fill={STATUS_COLORS[entry.status] ?? "#888"} />
                  ))}
                </Pie>
              </PieChart>
            </ChartContainer>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Recent orders</CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Order #</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Customer</TableHead>
                <TableHead>Total</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {charts.recent_orders.map((o) => (
                <TableRow key={o.order_number}>
                  <TableCell className="font-mono text-sm">{o.order_number}</TableCell>
                  <TableCell>{o.status}</TableCell>
                  <TableCell>{o.customer_email}</TableCell>
                  <TableCell>₱{o.total}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  )
}
```

---



## Part F — Prestige admin table

Read-only table of all prestige passes at `/admin/prestige`.

#### Append to `site/apps/web/src/types/api.ts`

```ts
export type PrestigePassRow = {
  id: number
  user_id: string
  user_email: string
  user_name: string
  granted_at: string
  expires_at: string
  source_order_id?: number | null
  active: boolean
}
```

#### Create `site/apps/web/src/api/prestige-admin.ts`

```ts
import { apiClient, unwrap } from "@/api/client"
import type { ApiEnvelope, PrestigePassRow } from "@/types/api"

export function fetchPrestigePasses() {
  return unwrap(
    apiClient.get<ApiEnvelope<PrestigePassRow[]>>("/api/v1/admin/prestige"),
  )
}
```

#### Create `site/apps/web/src/features/admin/prestige-admin-page.tsx`

```tsx
import { useQuery } from "@tanstack/react-query"

import { Badge } from "@workspace/ui/components/badge"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import { fetchPrestigePasses } from "@/api/prestige-admin"

export function PrestigeAdminPage() {
  const { data: rows = [], isLoading, error } = useQuery({
    queryKey: ["admin", "prestige"],
    queryFn: fetchPrestigePasses,
  })

  if (isLoading) {
    return <Skeleton className="h-48 w-full" />
  }

  if (error) {
    return (
      <p className="text-destructive text-sm">
        {error instanceof Error ? error.message : "Failed to load prestige passes"}
      </p>
    )
  }

  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-semibold">Prestige passes</h1>

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>User</TableHead>
            <TableHead>Email</TableHead>
            <TableHead>Granted</TableHead>
            <TableHead>Expires</TableHead>
            <TableHead>Status</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.length === 0 ? (
            <TableRow>
              <TableCell colSpan={5} className="text-center text-muted-foreground">
                No prestige passes yet.
              </TableCell>
            </TableRow>
          ) : (
            rows.map((row) => (
              <TableRow key={row.id}>
                <TableCell>{row.user_name}</TableCell>
                <TableCell>{row.user_email}</TableCell>
                <TableCell>{new Date(row.granted_at).toLocaleString()}</TableCell>
                <TableCell>{new Date(row.expires_at).toLocaleString()}</TableCell>
                <TableCell>
                  <Badge variant={row.active ? "default" : "secondary"}>
                    {row.active ? "Active" : "Expired"}
                  </Badge>
                </TableCell>
              </TableRow>
            ))
          )}
        </TableBody>
      </Table>
    </div>
  )
}
```

Route (already in section 11): `GET /api/v1/admin/prestige` behind `user_prestige:read`.

---



## Part G — Role management (super_admin)

Edit staff role permissions. **`super_admin` and `user` are not editable** — only roles returned by the API minus those slugs (includes `cashier`, `cashier_two`, and any custom staff roles).

#### Append to `site/apps/web/src/types/api.ts`

```ts
export type RoleWithPermissions = {
  slug: string
  name: string
  permissions: Permission[]
}
```

#### Create `site/apps/web/src/api/roles-admin.ts`

```ts
import { apiClient, unwrap } from "@/api/client"
import type { ApiEnvelope, RoleWithPermissions } from "@/types/api"

export function fetchRoles() {
  return unwrap(
    apiClient.get<ApiEnvelope<RoleWithPermissions[]>>("/api/v1/admin/roles"),
  )
}

export function updateRolePermissions(slug: string, permissionKeys: string[]) {
  return unwrap(
    apiClient.put<ApiEnvelope<RoleWithPermissions>>(
      `/api/v1/admin/roles/${slug}/permissions`,
      { permission_keys: permissionKeys },
    ),
  )
}
```

#### Create `site/apps/web/src/features/admin/roles-admin-page.tsx`

Full file — permission toggles grouped by resource; Save calls `PUT /api/v1/admin/roles/{slug}/permissions`:

```tsx
import { useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import { fetchRoles, updateRolePermissions } from "@/api/roles-admin"
import { usePermissions } from "@/hooks/use-permissions"
import type { RoleWithPermissions } from "@/types/api"

const RESOURCES = [
  "categories",
  "products",
  "user_prestige",
  "payments",
  "roles",
  "users",
] as const

const ACTIONS = ["create", "read", "update", "delete"] as const

const NON_EDITABLE_SLUGS = new Set(["super_admin", "user"])

function permissionKey(resource: string, action: string) {
  return `${resource}:${action}`
}

function collectAllPermissionKeys(roles: RoleWithPermissions[]) {
  const keys = new Set<string>()
  for (const role of roles) {
    for (const perm of role.permissions) {
      keys.add(permissionKey(perm.resource, perm.action))
    }
  }
  for (const resource of RESOURCES) {
    for (const action of ACTIONS) {
      keys.add(permissionKey(resource, action))
    }
  }
  return [...keys].sort()
}

export function RolesAdminPage() {
  const { can } = usePermissions()
  const qc = useQueryClient()
  const { data: roles = [], isLoading, error } = useQuery({
    queryKey: ["admin", "roles"],
    queryFn: fetchRoles,
  })

  const editableRoles = useMemo(
    () => roles.filter((r) => !NON_EDITABLE_SLUGS.has(r.slug)),
    [roles],
  )

  const allKeys = useMemo(() => collectAllPermissionKeys(roles), [roles])
  const [draft, setDraft] = useState<Record<string, string[]>>({})

  const saveMutation = useMutation({
    mutationFn: ({ slug, keys }: { slug: string; keys: string[] }) =>
      updateRolePermissions(slug, keys),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["admin", "roles"] }),
  })

  function selectedKeys(role: RoleWithPermissions): string[] {
    if (draft[role.slug]) return draft[role.slug]
    return role.permissions.map((p) => permissionKey(p.resource, p.action))
  }

  function toggleKey(roleSlug: string, role: RoleWithPermissions, key: string) {
    const current = new Set(selectedKeys(role))
    if (current.has(key)) current.delete(key)
    else current.add(key)
    setDraft((prev) => ({ ...prev, [roleSlug]: [...current].sort() }))
  }

  if (isLoading) return <Skeleton className="h-48 w-full" />
  if (error) {
    return (
      <p className="text-destructive text-sm">
        {error instanceof Error ? error.message : "Failed to load roles"}
      </p>
    )
  }

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">Role permissions</h1>
      <p className="text-sm text-muted-foreground">
        Edit permissions for staff roles. System roles (super_admin, user) are not editable here.
      </p>

      <div className="grid gap-6">
        {editableRoles.map((role) => (
          <Card key={role.slug}>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle className="text-base">
                {role.name}{" "}
                <span className="font-mono text-sm text-muted-foreground">
                  ({role.slug})
                </span>
              </CardTitle>
              {can("roles", "update") && (
                <Button
                  size="sm"
                  disabled={saveMutation.isPending}
                  onClick={() =>
                    saveMutation.mutate({
                      slug: role.slug,
                      keys: selectedKeys(role),
                    })
                  }
                >
                  Save
                </Button>
              )}
            </CardHeader>
            <CardContent>
              <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {RESOURCES.map((resource) => (
                  <div
                    key={resource}
                    className="flex flex-wrap gap-2 rounded-md border p-3"
                  >
                    <p className="w-full text-sm font-medium capitalize">
                      {resource.replace("_", " ")}
                    </p>
                    {ACTIONS.map((action) => {
                      const key = permissionKey(resource, action)
                      if (!allKeys.includes(key)) return null
                      const checked = selectedKeys(role).includes(key)
                      return (
                        <Button
                          key={key}
                          type="button"
                          size="sm"
                          variant={checked ? "default" : "outline"}
                          disabled={!can("roles", "update")}
                          onClick={() => toggleKey(role.slug, role, key)}
                        >
                          {action}
                        </Button>
                      )
                    })}
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  )
}
```

---



## Part H — User management (super_admin)

CRUD for users. Assignable roles: `user`, `cashier`, `cashier_two` — **never** `super_admin` via API.

#### Append to `site/apps/web/src/types/api.ts`

```ts
export type AdminUser = {
  id: string
  name: string
  email: string
  roles: string[]
  created_at: string
}

export type CreateAdminUserInput = {
  name: string
  email: string
  password: string
  roles: string[]
}

export type UpdateAdminUserInput = {
  name?: string
  email?: string
  password?: string
  roles: string[]
}
```

#### Create `site/apps/web/src/api/users-admin.ts`

```ts
import { apiClient, unwrap } from "@/api/client"
import type {
  AdminUser,
  ApiEnvelope,
  CreateAdminUserInput,
  UpdateAdminUserInput,
} from "@/types/api"

export function fetchAdminUsers() {
  return unwrap(
    apiClient.get<ApiEnvelope<AdminUser[]>>("/api/v1/admin/users"),
  )
}

export function createAdminUser(input: CreateAdminUserInput) {
  return unwrap(
    apiClient.post<ApiEnvelope<AdminUser>>("/api/v1/admin/users", input),
  )
}

export function updateAdminUser(id: string, input: UpdateAdminUserInput) {
  return unwrap(
    apiClient.patch<ApiEnvelope<AdminUser>>(`/api/v1/admin/users/${id}`, input),
  )
}

export function deleteAdminUser(id: string) {
  return unwrap(
    apiClient.delete<ApiEnvelope<null>>(`/api/v1/admin/users/${id}`),
  )
}
```

#### Create `site/apps/web/src/features/admin/users-admin-page.tsx`

```tsx
import { useState } from "react"
import { Pencil, Plus, Trash2 } from "lucide-react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@workspace/ui/components/alert-dialog"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import { Input } from "@workspace/ui/components/input"
import { Label } from "@workspace/ui/components/label"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import {
  createAdminUser,
  deleteAdminUser,
  fetchAdminUsers,
  updateAdminUser,
} from "@/api/users-admin"
import { usePermissions } from "@/hooks/use-permissions"
import type { AdminUser } from "@/types/api"

const ASSIGNABLE_ROLES = ["user", "cashier", "cashier_two"] as const

type UserFormState = {
  name: string
  email: string
  password: string
  roles: string[]
}

const emptyForm: UserFormState = {
  name: "",
  email: "",
  password: "",
  roles: ["user"],
}

export function UsersAdminPage() {
  const { can } = usePermissions()
  const qc = useQueryClient()
  const { data: users = [], isLoading, error } = useQuery({
    queryKey: ["admin", "users"],
    queryFn: fetchAdminUsers,
  })

  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<AdminUser | null>(null)
  const [deleting, setDeleting] = useState<AdminUser | null>(null)
  const [form, setForm] = useState<UserFormState>(emptyForm)
  const [formError, setFormError] = useState<string | null>(null)

  const createMutation = useMutation({
    mutationFn: createAdminUser,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["admin", "users"] })
      setFormOpen(false)
      setForm(emptyForm)
    },
    onError: (err) =>
      setFormError(err instanceof Error ? err.message : "Create failed"),
  })

  const updateMutation = useMutation({
    mutationFn: ({
      id,
      input,
    }: {
      id: string
      input: Parameters<typeof updateAdminUser>[1]
    }) => updateAdminUser(id, input),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["admin", "users"] })
      setFormOpen(false)
      setEditing(null)
      setForm(emptyForm)
    },
    onError: (err) =>
      setFormError(err instanceof Error ? err.message : "Update failed"),
  })

  const deleteMutation = useMutation({
    mutationFn: deleteAdminUser,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["admin", "users"] })
      setDeleting(null)
    },
  })

  function openCreate() {
    setEditing(null)
    setForm(emptyForm)
    setFormError(null)
    setFormOpen(true)
  }

  function openEdit(user: AdminUser) {
    setEditing(user)
    setForm({
      name: user.name,
      email: user.email,
      password: "",
      roles: user.roles.filter((r) => r !== "super_admin"),
    })
    setFormError(null)
    setFormOpen(true)
  }

  function toggleRole(slug: string) {
    setForm((prev) => {
      const has = prev.roles.includes(slug)
      const roles = has
        ? prev.roles.filter((r) => r !== slug)
        : [...prev.roles, slug]
      return { ...prev, roles: roles.length > 0 ? roles : prev.roles }
    })
  }

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setFormError(null)
    if (editing) {
      updateMutation.mutate({
        id: editing.id,
        input: {
          name: form.name,
          email: form.email,
          ...(form.password ? { password: form.password } : {}),
          roles: form.roles,
        },
      })
    } else {
      createMutation.mutate({
        name: form.name,
        email: form.email,
        password: form.password,
        roles: form.roles,
      })
    }
  }

  if (isLoading) return <Skeleton className="h-48 w-full" />
  if (error) {
    return (
      <p className="text-destructive text-sm">
        {error instanceof Error ? error.message : "Failed to load users"}
      </p>
    )
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Users</h1>
        {can("users", "create") && (
          <Button className="gap-2" onClick={openCreate}>
            <Plus className="size-4" />
            Add user
          </Button>
        )}
      </div>

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Name</TableHead>
            <TableHead>Email</TableHead>
            <TableHead>Roles</TableHead>
            <TableHead className="w-[120px]" />
          </TableRow>
        </TableHeader>
        <TableBody>
          {users.map((user) => (
            <TableRow key={user.id}>
              <TableCell>{user.name}</TableCell>
              <TableCell>{user.email}</TableCell>
              <TableCell>{user.roles.join(", ")}</TableCell>
              <TableCell className="flex gap-1">
                {can("users", "update") && (
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    onClick={() => openEdit(user)}
                  >
                    <Pencil className="size-4" />
                  </Button>
                )}
                {can("users", "delete") && (
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    onClick={() => setDeleting(user)}
                  >
                    <Trash2 className="size-4" />
                  </Button>
                )}
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>

      <Dialog open={formOpen} onOpenChange={setFormOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{editing ? "Edit user" : "Create user"}</DialogTitle>
          </DialogHeader>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="user-name">Name</Label>
              <Input
                id="user-name"
                value={form.name}
                onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="user-email">Email</Label>
              <Input
                id="user-email"
                type="email"
                value={form.email}
                onChange={(e) => setForm((f) => ({ ...f, email: e.target.value }))}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="user-password">
                Password{editing ? " (leave blank to keep)" : ""}
              </Label>
              <Input
                id="user-password"
                type="password"
                value={form.password}
                onChange={(e) =>
                  setForm((f) => ({ ...f, password: e.target.value }))
                }
                required={!editing}
                minLength={8}
              />
            </div>
            <div className="space-y-2">
              <Label>Roles</Label>
              <div className="flex flex-wrap gap-2">
                {ASSIGNABLE_ROLES.map((slug) => (
                  <Button
                    key={slug}
                    type="button"
                    size="sm"
                    variant={form.roles.includes(slug) ? "default" : "outline"}
                    onClick={() => toggleRole(slug)}
                  >
                    {slug}
                  </Button>
                ))}
              </div>
            </div>
            {formError && (
              <p className="text-sm text-destructive">{formError}</p>
            )}
            <DialogFooter>
              <Button
                type="submit"
                disabled={createMutation.isPending || updateMutation.isPending}
              >
                {editing ? "Save" : "Create"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <AlertDialog open={!!deleting} onOpenChange={() => setDeleting(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete user?</AlertDialogTitle>
            <AlertDialogDescription>
              This will permanently remove {deleting?.email}.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => deleting && deleteMutation.mutate(deleting.id)}
            >
              Delete
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
```

---



## Part I — Toast notifications (shadcn, bottom-right)

Use the [shadcn Toast component (Base UI)](https://ui.shadcn.com/docs/components/base/toast) for feedback across **shop and admin**. One global `<Toaster />` in `main.tsx` covers both shells.

### 20. Install toast

From `site/`:

```bash
cd site
npx shadcn@latest add toast -c apps/web
```

This adds `toast.tsx` under `packages/ui/src/components/` (monorepo alias: `@workspace/ui/components/toast`).

---



### 21. Position — bottom-right

After install, open `site/packages/ui/src/components/toast.tsx` and ensure the **viewport** is fixed to the **bottom-right**. The generated file uses Base UI `Toast`; set the viewport class to:

```tsx
// Inside toast.tsx — ToastViewport (name may vary after CLI generation)
className={cn(
  "fixed bottom-4 right-4 z-50 flex max-h-[min(80vh,420px)] w-full max-w-sm flex-col gap-2 p-0 outline-none",
  className,
)}
```

> If the CLI exports `<Toaster />`, pass the same classes on its viewport wrapper, or edit the viewport element directly. Toasts must **not** cover the kiosk header — bottom-right keeps them out of the way.

---



### 22. Mount `<Toaster />` once



#### Update `site/apps/web/src/main.tsx`

```tsx
import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import { QueryClientProvider } from "@tanstack/react-query"
import { ReactQueryDevtools } from "@tanstack/react-query-devtools"

import "@workspace/ui/globals.css"
import { Toaster } from "@workspace/ui/components/toast"
import { setupApiAuth } from "@/api/client"
import { App } from "./App.tsx"
import { ThemeProvider } from "@/components/theme-provider.tsx"
import { queryClient } from "@/lib/query-client"

setupApiAuth()

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <ThemeProvider>
      <QueryClientProvider client={queryClient}>
        <App />
        <Toaster />
        <ReactQueryDevtools initialIsOpen={false} />
      </QueryClientProvider>
    </ThemeProvider>
  </StrictMode>,
)
```

Import path matches your CLI output — use `@/components/ui/toast` only if the file landed under `apps/web/src/components/ui/`.

---



### 23. Notify helper

Centralize copy so shop and admin stay consistent.

#### Create `site/apps/web/src/lib/notify.ts`

```ts
import { toast } from "@workspace/ui/components/toast"

export const notify = {
  // —— Auth (shop + admin) ——
  loggedIn(name: string) {
    toast.add({
      type: "success",
      title: "Logged in",
      description: `Welcome back, ${name}.`,
    })
  },

  loggedOut() {
    toast.add({
      type: "info",
      title: "Logged out",
      description: "You have been signed out.",
    })
  },

  registered(name: string) {
    toast.add({
      type: "success",
      title: "Account created",
      description: `Welcome, ${name}!`,
    })
  },

  authError(message: string) {
    toast.add({
      type: "error",
      title: "Authentication failed",
      description: message,
    })
  },

  // —— Shop (customer) ——
  addedToCart(productName: string) {
    toast.add({
      type: "success",
      title: "Added to cart",
      description: productName,
    })
  },

  addedToWishlist(productName: string) {
    toast.add({
      type: "success",
      title: "Saved to wishlist",
      description: productName,
    })
  },

  removedFromWishlist(productName: string) {
    toast.add({
      type: "info",
      title: "Removed from wishlist",
      description: productName,
    })
  },

  // —— Admin CRUD (generic) ——
  created(entity: string, name: string) {
    toast.add({
      type: "success",
      title: `${entity} created`,
      description: name,
    })
  },

  updated(entity: string, name: string) {
    toast.add({
      type: "success",
      title: `${entity} updated`,
      description: name,
    })
  },

  deleted(entity: string, name: string) {
    toast.add({
      type: "success",
      title: `${entity} deleted`,
      description: name,
    })
  },

  saved(entity: string) {
    toast.add({
      type: "success",
      title: "Saved",
      description: entity,
    })
  },

  error(title: string, message?: string) {
    toast.add({
      type: "error",
      title,
      description: message,
    })
  },

  // —— Counter / orders ——
  paymentConfirmed(orderNumber: string) {
    toast.add({
      type: "success",
      title: "Payment confirmed",
      description: orderNumber,
    })
  },

  orderCancelled(orderNumber: string) {
    toast.add({
      type: "warning",
      title: "Order cancelled",
      description: orderNumber,
    })
  },
}
```

Usage (from [shadcn Toast docs](https://ui.shadcn.com/docs/components/base/toast)):

```ts
import { toast } from "@workspace/ui/components/toast"

toast.add({ title: "...", description: "...", type: "success" })
```

---



### 24. Wire toasts — shared (shop + admin)


| Event            | File                              | Call                                                                      |
| ---------------- | --------------------------------- | ------------------------------------------------------------------------- |
| Login success    | `features/auth/login-page.tsx`    | `notify.loggedIn(data.user.name)` after `setSession`                      |
| Login failure    | `login-page.tsx`                  | `notify.authError(message)` in `catch` (optional — keep inline error too) |
| Register success | `features/auth/register-page.tsx` | `notify.registered(data.user.name)`                                       |
| Logout           | `components/layout/app-shell.tsx` | `notify.loggedOut()` inside `handleLogout` **before** `navigate`          |
| Admin logout     | `features/admin/admin-layout.tsx` | Same if you add a logout button there                                     |




#### `login-page.tsx` (after successful login)

```tsx
import { notify } from "@/lib/notify"
import { syncCart } from "@/api/cart"
import { useCartStore } from "@/stores/cart-store"

// inside onSubmit try block:
const data = await login({ email, password })
setSession(data.user, data.token)
notify.loggedIn(data.user.name)

const staff = useAuthStore.getState().hasAdminAccess()
if (!staff) {
  const localItems = useCartStore.getState().items
  if (localItems.length > 0) {
    await syncCart(localItems.map((i) => ({
      product_id: i.product.id,
      quantity: i.quantity,
    })))
    useCartStore.getState().clearCart()
  }
  navigate(from, { replace: true })
} else {
  navigate("/admin/dashboard", { replace: true })
}
```



#### `app-shell.tsx`

```tsx
import { notify } from "@/lib/notify"

function handleLogout() {
  notify.loggedOut()
  clearSession()
  navigate("/login", { replace: true })
}
```

---



### 25. Wire toasts — shop (customer)



#### Add to cart — `features/catalog/product-card.tsx`

```tsx
import { notify } from "@/lib/notify"
import { useSyncCart } from "@/hooks/use-server-cart"

const isStaff = useAuthStore((s) => s.isStaff)
const syncCart = useSyncCart()

function handleAddToCart() {
  addItem(product, 1)
  notify.addedToCart(product.name)

  if (!user) {
    navigate("/login", { state: { from: "/" } })
    return
  }

  if (isStaff()) return

  syncCart.mutate(
    useCartStore.getState().items.map((i) => ({
      product_id: i.product.id,
      quantity: i.quantity,
    })),
  )
}
```



#### Wishlist — update `stores/wishlist-store.ts`

Call notify inside `toggle` when adding/removing (import `notify` at top):

```tsx
import { notify } from "@/lib/notify"

toggle: (product) =>
  set((state) => {
    const exists = state.items.some((p) => p.id === product.id)
    if (exists) {
      notify.removedFromWishlist(product.name)
      return { items: state.items.filter((p) => p.id !== product.id) }
    }
    notify.addedToWishlist(product.name)
    return { items: [...state.items, product] }
  }),
```

---



### 26. Wire toasts — admin mutations

Use `onSuccess` / `onError` on TanStack `useMutation` hooks and in page-level handlers.

#### Products — `hooks/use-admin-products.ts`

```tsx
import { notify } from "@/lib/notify"

export function useCreateProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createProduct,
    onSuccess: (product) => {
      qc.invalidateQueries({ queryKey: queryKeys.productsRoot })
      notify.created("Product", product.name)
    },
    onError: (err) =>
      notify.error("Could not create product", err instanceof Error ? err.message : undefined),
  })
}

export function useUpdateProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: UpdateProductInput }) =>
      updateProduct(id, input),
    onSuccess: (product) => {
      qc.invalidateQueries({ queryKey: queryKeys.productsRoot })
      notify.updated("Product", product.name)
    },
    onError: (err) =>
      notify.error("Could not update product", err instanceof Error ? err.message : undefined),
  })
}

export function useDeleteProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteProduct,
    onSuccess: (_data, productId) => {
      qc.invalidateQueries({ queryKey: queryKeys.productsRoot })
      notify.deleted("Product", productId)
    },
    onError: (err) =>
      notify.error("Could not delete product", err instanceof Error ? err.message : undefined),
  })
}
```

> For delete, pass the product **name** from the page: `deleteMutation.mutate(id, { onSuccess: () => notify.deleted("Product", product.name) })` if you prefer a readable description.



#### Categories — mirror in `hooks/use-admin-categories.ts`

Same pattern: `notify.created("Category", …)`, `notify.updated`, `notify.deleted`.

#### Other admin surfaces


| Surface                   | Success toast                                                                    |
| ------------------------- | -------------------------------------------------------------------------------- |
| `payments-admin-page.tsx` | `notify.paymentConfirmed(orderNumber)` / `notify.orderCancelled(orderNumber)`    |
| `roles-admin-page.tsx`    | `notify.saved("Role permissions")` after PUT                                     |
| `users-admin-page.tsx`    | `notify.created/updated/deleted("User", email)`                                  |
| `prestige-admin-page.tsx` | `notify.saved("Prestige pass")` on grant/revoke (Step 09+)                       |
| Checkout (customer)       | `notify.created("Order", result.order_number)` on `checkout-page.tsx` after POST |




#### Mutation error pattern (any admin hook)

```tsx
onError: (err) => {
  notify.error(
    "Operation failed",
    err instanceof Error ? err.message : undefined,
  )
},
```

---



### 27. Toast coverage checklist

**Shop + admin**

- [ ] Logged in
- [ ] Logged out
- [ ] Added to cart
- [ ] Added / removed wishlist

**Admin only**

- [ ] Product create / update / delete
- [ ] Category create / update / delete
- [ ] User create / update / delete
- [ ] Role permissions saved
- [ ] Payment confirmed / order cancelled
- [ ] Any new `useMutation` — add matching `notify.*` in `onSuccess` / `onError`

---



## Common mistakes


| Problem                          | Fix                                                                              |
| -------------------------------- | -------------------------------------------------------------------------------- |
| Staff can open `/cart`           | Wrap shop routes with `RequireCustomer`; redirect staff in `AppShell`            |
| `isStaff` hardcodes role slugs   | Use `hasAdminAccess()` / permissions — custom roles won't match slug lists       |
| Cart merge runs on every render  | Put `syncCart` + `clearCart` **inside `onSubmit`**, not in the component body    |
| Cart merge pasted in product-card | Login merge → `login-page.tsx`; add-to-cart sync → `product-card.tsx` only   |
| Cart shows another user's items  | Always filter `cart_items` by JWT user internal ID                               |
| `no new variables on left side of :=` in routes.go | Don't redeclare `cartRepo` — wire cart handler once after first `cartRepo :=` |
| QR scan returns JSON string      | `resolveOrderNumber()` parses `qr_payload` JSON                                  |
| super_admin permissions editable | Block `super_admin` slug in role admin API                                       |
| New super_admin via user form    | Reject `super_admin` role in `CreateAdminUser`                                   |
| Charts empty / `fetchDashboardStats` missing | Add both `fetchDashboardStats` + `fetchDashboardCharts` in `api/dashboard.ts` |
| `Order` / `OrderSummary` not found in orders.ts | Import types from `@/types/api`                          |
| QR scanner unused / eslint error             | Mount `Html5QrcodeScanner` in `useEffect`; use `handleScan` in `render` |
| `roles:read` 403                 | Run Step 09 migration; re-login as [super@example.com](mailto:super@example.com) |
| Toast not visible                | Add `<Toaster />` to `main.tsx`                                                  |
| Toast wrong position             | Edit viewport in `toast.tsx` → `fixed bottom-4 right-4`                          |
| `toast is not a function`        | Import from `@workspace/ui/components/toast` after `shadcn add toast`            |


---



## File map


| File                                                                                    | Action                               |
| --------------------------------------------------------------------------------------- | ------------------------------------ |
| `migrations/20260901100000_step09_cart_admin.sql`                                       | Create                               |
| `domain/cart.go`, `role_admin.go`, `user_admin.go`                                      | Create                               |
| `repository/cart_repository.go`, `role_repository.go`                                   | Create                               |
| `repository/order_repository.go`, `prestige_repository.go`, `user_repository.go`        | Extend                               |
| `service/cart_service.go`, `role_admin_service.go`, `user_admin_service.go`             | Create                               |
| `handler/cart_handler.go`, `role_admin_handler.go`, `user_admin_handler.go`             | Create                               |
| `handler/order_handler.go`, `dashboard_handler.go`, `routes.go`                         | Update                               |
| `site/.../require-customer.tsx`, `require-staff.tsx`                                    | Create                               |
| `site/.../router.tsx`                                                                   | Fix — cart under shop, staff blocked |
| `site/.../api/cart.ts`, `orders.ts`, `dashboard.ts`, `prestige-admin.ts`, `roles-admin.ts`, `users-admin.ts` | Create / extend |
| `site/.../features/cart/cart-page.tsx`                                                  | Replace — server Table               |
| `site/.../features/admin/payments-admin-page.tsx`                                       | Create                               |
| `site/.../features/admin/dashboard-page.tsx`                                            | Replace — recharts                   |
| `site/.../features/admin/prestige-admin-page.tsx`                                       | Create                               |
| `site/.../features/admin/roles-admin-page.tsx`                                          | Create                               |
| `site/.../features/admin/users-admin-page.tsx`                                          | Create                               |
| `site/.../stores/auth-store.ts`                                                         | Update — permission-based `isStaff` / `hasAdminAccess` |
| `site/.../types/api.ts`                                                                 | Update — extend `AdminResource` with `roles`, `users`  |
| `site/.../admin-layout.tsx`, `app-shell.tsx`                                            | Update                               |
| `packages/ui/src/components/toast.tsx`                                                  | Create (shadcn CLI)                  |
| `site/.../lib/notify.ts`                                                                | Create                               |
| `site/.../main.tsx`                                                                     | Update — mount `<Toaster />`         |
| `site/.../hooks/use-admin-products.ts`, `use-admin-categories.ts`                       | Update — mutation toasts             |
| `site/.../features/catalog/product-card.tsx`, `stores/wishlist-store.ts`                | Update — cart/wishlist toasts        |
| `site/.../features/auth/login-page.tsx`, `register-page.tsx`                            | Update — auth toasts                 |


---



## Done? What's next

When counter payment, server cart, dashboard charts, role/user admin, and staff routing all work:

- Polish kiosk UX (fullscreen, idle timeout)
- Email receipts (optional)
- Order search / filters on payments page
- Audit log for permission changes

You now have a complete **kiosk shop + counter admin** loop.