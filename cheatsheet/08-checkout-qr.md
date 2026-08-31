# Step 08 — Cart, Checkout QR & Prestige Pass

**Goal:** Build a **kiosk-style** shop: customers browse and checkout on the web app, then **pay face-to-face at the counter**. Checkout creates a pending order with a **QR code + order number**; the cashier scans the QR (or types the order number if the QR fails) to confirm payment. Includes prestige pricing on the **backend**, cart/checkout UI with `qrcode.react`, guest→login cart flow, admin dashboard stub, and auth navigation fixes.

**Time:** ~4–5 hours  
**Prerequisite:** Step 07 complete (RBAC admin CRUD works)

**Module path:** `golang-monorepo`

---

## Kiosk checkout model

Treat this app as an **in-store kiosk**, not an online delivery shop.

| Actor | What they do |
|-------|----------------|
| **Customer (user)** | Browse on kiosk → add to cart → checkout → see **QR + order number** → take a screenshot or photo → walk to the **payment counter** |
| **Cashier (`cashier_two` / staff)** | Scan the customer's QR **or** manually enter the **order number** → confirm cash/card payment received → order becomes `paid` |

**Payment never happens inside the app** — there is no payment gateway. The system only records order state.

**Order statuses (only three):**

| Status | Meaning |
|--------|---------|
| `pending` | Customer checked out; awaiting payment at counter |
| `paid` | Cashier confirmed payment received |
| `cancelled` | Order voided (admin/cashier — optional in Step 09) |

There is **no `shipped`** status — nothing is shipped; the customer already has the items (or picks them up at the counter).

```
Customer at kiosk
    → POST /api/v1/orders  (status: pending, QR + order_number)
    → Customer shows QR / order number at counter
    → Cashier scans QR OR types order number
    → PATCH /api/v1/orders/{order_number}/pay  → status: paid
    → If eligible: grant prestige (applies on next purchase)
```

---

## Prestige Pass rules (read this first)

These rules are enforced on the **backend** — the frontend only displays what the API returns.

| Scenario | At checkout (POST `/orders`) | After payment confirmed |
|----------|------------------------------|-------------------------|
| User has **no** active prestige | **No discount** — pay full subtotal | If subtotal **≥ ₱1,000** → grant prestige (valid 1 year). Discount does **not** apply to this order. |
| User **already has** active prestige | If subtotal **≥ ₱800** → **30% off** subtotal (e.g. ₱800 → ₱560) | Prestige stays active (no re-grant) |
| User has prestige but subtotal **< ₱800** | No discount | — |

**Important:**

1. Prestige earned on a ₱1,000+ order applies to the **next** purchase, not the earning order.
2. `had_prestige_at_checkout` is stored on the order so payment confirmation knows whether to grant prestige.
3. Payment is **face-to-face at the counter** — the app only moves `pending` → `paid` when the cashier confirms (Step 09 UI; API included here for testing).

```
Guest/user adds to cart (localStorage)
    → Login required for checkout
    → POST /api/v1/orders  (status: pending, totals + QR + order_number)
    → Customer takes photo of QR / notes order number → goes to counter
    → Cashier scans QR or enters order_number manually
    → PATCH /api/v1/orders/{order_number}/pay  (cashier — Step 09 UI)
    → If eligible: INSERT user_prestige (starts next order)
```

---

## Checklist

### Backend (`ws/`)

- [ ] 1. Run migrations (checkout columns + remove `shipped` status)
- [ ] 2. Domain: `order.go`, `prestige.go` (verify constants)
- [ ] 3. Repositories: order, prestige (+ user/product internal ID lookups)
- [ ] 4. `order_service.go` — pricing + create + confirm payment
- [ ] 5. `dashboard_service.go` + handler
- [ ] 6. `order_handler.go`
- [ ] 7. Wire routes + include prestige in `/auth/me`
- [ ] 8. Verify with `curl`

### Frontend (`site/`)

- [ ] 9. Auth/navigation fixes (guest cart, login redirect, logout, hide cart badge)
- [ ] 10. `api/orders.ts` + types
- [ ] 11. Cart page + checkout flow + QR success page
- [ ] 12. Install `qrcode.react`
- [ ] 13. Admin dashboard stub (`/admin/dashboard`)
- [ ] 14. Router updates

---

## Part A — Backend

### 1. Migration

Create `ws/internal/database/migrations/20260831193000_add_checkout_prestige.sql` (skip if it already exists):

```sql
-- +goose Up
ALTER TABLE orders
    ADD COLUMN uuid UUID NOT NULL DEFAULT gen_random_uuid(),
    ADD COLUMN order_number VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN qr_payload TEXT NOT NULL DEFAULT '',
    ADD COLUMN subtotal NUMERIC(12, 2) NOT NULL DEFAULT 0 CHECK (subtotal >= 0),
    ADD COLUMN discount_amount NUMERIC(12, 2) NOT NULL DEFAULT 0 CHECK (discount_amount >= 0),
    ADD COLUMN had_prestige_at_checkout BOOLEAN NOT NULL DEFAULT FALSE;

CREATE UNIQUE INDEX idx_orders_uuid ON orders (uuid);
CREATE UNIQUE INDEX idx_orders_order_number ON orders (order_number);

CREATE TABLE user_prestige (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    granted_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMPTZ NOT NULL,
    source_order_id BIGINT REFERENCES orders (id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_user_prestige_user_id ON user_prestige (user_id);
CREATE INDEX idx_user_prestige_expires_at ON user_prestige (expires_at);

-- +goose Down
DROP TABLE IF EXISTS user_prestige;

DROP INDEX IF EXISTS idx_orders_order_number;
DROP INDEX IF EXISTS idx_orders_uuid;

ALTER TABLE orders
    DROP COLUMN IF EXISTS had_prestige_at_checkout,
    DROP COLUMN IF EXISTS discount_amount,
    DROP COLUMN IF EXISTS subtotal,
    DROP COLUMN IF EXISTS qr_payload,
    DROP COLUMN IF EXISTS order_number,
    DROP COLUMN IF EXISTS uuid;
```

```bash
cd ws
make migrate
```

#### 1b. Remove `shipped` from order status (kiosk model)

The original `orders` migration allowed `shipped` — drop it. Create `ws/internal/database/migrations/20260831200000_order_status_kiosk.sql`:

```sql
-- +goose Up
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_status_check;

ALTER TABLE orders
    ADD CONSTRAINT orders_status_check
    CHECK (status IN ('pending', 'paid', 'cancelled'));

-- +goose Down
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_status_check;

ALTER TABLE orders
    ADD CONSTRAINT orders_status_check
    CHECK (status IN ('pending', 'paid', 'shipped', 'cancelled'));
```

```bash
make migrate
```

> If you have not run the original orders migration yet, you can edit `20260830175534_add_orders_table.sql` directly to use `('pending', 'paid', 'cancelled')` and skip this migration.

---

### 2. Domain

#### `ws/internal/domain/prestige.go`

```go
package domain

import "time"

const (
	PrestigeEarnThresholdPHP     = 1000.0 // grant after paid order (no prestige at checkout)
	PrestigeDiscountThresholdPHP = 800.0  // min subtotal for 30% off when prestige active
	PrestigeDiscountRate         = 0.30
	PrestigeValidityDays         = 365
)

type UserPrestige struct {
	ID        int64
	UserID    int64
	GrantedAt time.Time
	ExpiresAt time.Time
}

type PrestigeStatus struct {
	Active    bool       `json:"active"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}
```

#### `ws/internal/domain/order.go`

```go
package domain

import "time"

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type CreateOrderInput struct {
	Items []CreateOrderItemInput `json:"items"`
}

type CreateOrderItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type Order struct {
	ID                    string      `json:"id"`
	OrderNumber           string      `json:"order_number"`
	Status                OrderStatus `json:"status"`
	Subtotal              string      `json:"subtotal"`
	DiscountAmount        string      `json:"discount_amount"`
	Total                 string      `json:"total"`
	QRPayload             string      `json:"qr_payload"`
	HadPrestigeAtCheckout bool        `json:"had_prestige_at_checkout"`
	CreatedAt             time.Time   `json:"created_at"`
}

// CreateOrderResponse is returned from POST /orders (frontend checkout).
type CreateOrderResponse struct {
	OrderNumber string      `json:"order_number"`
	QRPayload   string      `json:"qr_payload"`
	Status      OrderStatus `json:"status"`
	Subtotal    string      `json:"subtotal"`
	DiscountAmount string   `json:"discount_amount"`
	Total       string      `json:"total"`
	PrestigeApplied bool    `json:"prestige_applied"`
}

type DashboardStats struct {
	TotalSales     string `json:"total_sales"`
	TotalOrders    int    `json:"total_orders"`
	PendingOrders  int    `json:"pending_orders"`
	TotalProducts  int    `json:"total_products"`
	TotalUsers     int    `json:"total_users"`
	ActivePrestige int    `json:"active_prestige"`
}
```

#### Update `ws/internal/domain/user.go` — add prestige to `PublicUser`

Ensure `PublicUser` includes prestige (may already exist from scaffolding):

```go
type PublicUser struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Email       string         `json:"email"`
	Roles       []string       `json:"roles"`
	Permissions []Permission   `json:"permissions"`
	Prestige    PrestigeStatus `json:"prestige"`
}
```

---

### 3. Repository helpers

Add internal ID lookups (orders table uses `BIGINT` FKs).

#### Append to `ws/internal/repository/user_repository.go`

```go
func (r *UserRepository) GetInternalIDByUUID(ctx context.Context, userUUID string) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `SELECT id FROM users WHERE uuid = $1`, userUUID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, domain.ErrNotFound
	}
	return id, err
}

func (r *UserRepository) CountAll(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	return count, err
}
```

#### Append to `ws/internal/repository/product_repository.go`

```go
func (r *ProductRepository) GetInternalIDByUUID(ctx context.Context, productUUID string) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `SELECT id FROM products WHERE uuid = $1`, productUUID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, domain.ErrNotFound
	}
	return id, err
}

func (r *ProductRepository) CountAll(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM products`).Scan(&count)
	return count, err
}
```

#### `ws/internal/repository/order_repository.go`

Create or replace with full file:

```go
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"golang-monorepo/internal/domain"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

type CreateOrderParams struct {
	UserID                int64
	OrderNumber           string
	QRPayload             string
	Subtotal              string
	DiscountAmount        string
	Total                 string
	HadPrestigeAtCheckout bool
	Items                 []CreateOrderItemParams
}

type CreateOrderItemParams struct {
	ProductID int64
	Quantity  int
	UnitPrice string
}

func (r *OrderRepository) Create(ctx context.Context, p CreateOrderParams) (domain.Order, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Order{}, err
	}
	defer tx.Rollback()

	var orderID int64
	var orderUUID string
	var createdAt sql.NullTime
	err = tx.QueryRowContext(ctx, `
		INSERT INTO orders (
			user_id, status, subtotal, discount_amount, total,
			order_number, qr_payload, had_prestige_at_checkout
		)
		VALUES ($1, 'pending', $2, $3, $4, $5, $6, $7)
		RETURNING id, uuid, created_at
	`, p.UserID, p.Subtotal, p.DiscountAmount, p.Total,
		p.OrderNumber, p.QRPayload, p.HadPrestigeAtCheckout,
	).Scan(&orderID, &orderUUID, &createdAt)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Order{}, domain.ErrConflict
		}
		return domain.Order{}, err
	}

	for _, item := range p.Items {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO order_items (order_id, product_id, quantity, unit_price)
			VALUES ($1, $2, $3, $4)
		`, orderID, item.ProductID, item.Quantity, item.UnitPrice)
		if err != nil {
			return domain.Order{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return domain.Order{}, err
	}

	return domain.Order{
		ID:                    orderUUID,
		OrderNumber:           p.OrderNumber,
		Status:                domain.OrderStatusPending,
		Subtotal:              p.Subtotal,
		DiscountAmount:        p.DiscountAmount,
		Total:                 p.Total,
		QRPayload:             p.QRPayload,
		HadPrestigeAtCheckout: p.HadPrestigeAtCheckout,
		CreatedAt:             createdAt.Time,
	}, nil
}

func (r *OrderRepository) GetByOrderNumber(ctx context.Context, orderNumber string) (domain.Order, int64, int64, error) {
	var o domain.Order
	var orderID int64
	var userID int64
	var createdAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT id, uuid, user_id, status, subtotal::text, discount_amount::text, total::text,
		       qr_payload, had_prestige_at_checkout, created_at
		FROM orders
		WHERE order_number = $1
	`, orderNumber).Scan(
		&orderID, &o.ID, &userID, &o.Status,
		&o.Subtotal, &o.DiscountAmount, &o.Total,
		&o.QRPayload, &o.HadPrestigeAtCheckout, &createdAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Order{}, 0, 0, domain.ErrNotFound
	}
	if err != nil {
		return domain.Order{}, 0, 0, err
	}
	o.OrderNumber = orderNumber
	o.CreatedAt = createdAt.Time
	return o, orderID, userID, nil
}

func (r *OrderRepository) MarkPaid(ctx context.Context, orderID int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE orders
		SET status = 'paid', updated_at = NOW()
		WHERE id = $1 AND status = 'pending'
	`, orderID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: order not pending", domain.ErrInvalid)
	}
	return nil
}

func (r *OrderRepository) SumPaidSales(ctx context.Context) (string, error) {
	var total sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total), 0)::text FROM orders WHERE status = 'paid'
	`).Scan(&total)
	if err != nil {
		return "0.00", err
	}
	if !total.Valid {
		return "0.00", nil
	}
	return total.String, nil
}

func (r *OrderRepository) CountByStatus(ctx context.Context, status domain.OrderStatus) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM orders WHERE status = $1
	`, status).Scan(&count)
	return count, err
}

func (r *OrderRepository) CountAll(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM orders`).Scan(&count)
	return count, err
}
```

#### `ws/internal/repository/prestige_repository.go`

```go
package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"golang-monorepo/internal/domain"
)

type PrestigeRepository struct {
	db *sql.DB
}

func NewPrestigeRepository(db *sql.DB) *PrestigeRepository {
	return &PrestigeRepository{db: db}
}

func (r *PrestigeRepository) HasActivePrestige(ctx context.Context, userID int64) (bool, *time.Time, error) {
	var expiresAt time.Time
	err := r.db.QueryRowContext(ctx, `
		SELECT expires_at
		FROM user_prestige
		WHERE user_id = $1 AND expires_at > NOW()
		ORDER BY expires_at DESC
		LIMIT 1
	`, userID).Scan(&expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, err
	}
	return true, &expiresAt, nil
}

func (r *PrestigeRepository) GrantFromOrder(ctx context.Context, userID, orderID int64, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_prestige (user_id, expires_at, source_order_id)
		VALUES ($1, $2, $3)
	`, userID, expiresAt, orderID)
	return err
}

func (r *PrestigeRepository) CountActive(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(DISTINCT user_id)
		FROM user_prestige
		WHERE expires_at > NOW()
	`).Scan(&count)
	return count, err
}
```

---

### 4. Order service

Create `ws/internal/service/order_service.go`:

```go
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

type OrderService struct {
	orders    *repository.OrderRepository
	products  *repository.ProductRepository
	users     *repository.UserRepository
	prestige  *repository.PrestigeRepository
}

func NewOrderService(
	orders *repository.OrderRepository,
	products *repository.ProductRepository,
	users *repository.UserRepository,
	prestige *repository.PrestigeRepository,
) *OrderService {
	return &OrderService{
		orders:   orders,
		products: products,
		users:    users,
		prestige: prestige,
	}
}

func (s *OrderService) Create(ctx context.Context, userUUID string, in domain.CreateOrderInput) (domain.CreateOrderResponse, error) {
	if len(in.Items) == 0 {
		return domain.CreateOrderResponse{}, fmt.Errorf("%w: cart is empty", domain.ErrInvalid)
	}

	userID, err := s.users.GetInternalIDByUUID(ctx, userUUID)
	if err != nil {
		return domain.CreateOrderResponse{}, err
	}

	hasPrestige, _, err := s.prestige.HasActivePrestige(ctx, userID)
	if err != nil {
		return domain.CreateOrderResponse{}, err
	}

	var subtotal float64
	items := make([]repository.CreateOrderItemParams, 0, len(in.Items))

	for _, line := range in.Items {
		if line.Quantity <= 0 {
			return domain.CreateOrderResponse{}, fmt.Errorf("%w: quantity must be positive", domain.ErrInvalid)
		}

		product, err := s.products.GetByUUID(ctx, line.ProductID)
		if err != nil {
			return domain.CreateOrderResponse{}, err
		}

		internalID, err := s.products.GetInternalIDByUUID(ctx, line.ProductID)
		if err != nil {
			return domain.CreateOrderResponse{}, err
		}

		unitPrice, err := parseMoney(product.Price)
		if err != nil {
			return domain.CreateOrderResponse{}, fmt.Errorf("%w: invalid product price", domain.ErrInvalid)
		}

		subtotal += unitPrice * float64(line.Quantity)
		items = append(items, repository.CreateOrderItemParams{
			ProductID: internalID,
			Quantity:  line.Quantity,
			UnitPrice: formatMoney(unitPrice),
		})
	}

	discount, total := calculateCheckoutTotals(subtotal, hasPrestige)

	orderNumber := generateOrderNumber()
	qrPayload, err := json.Marshal(map[string]string{
		"order_number": orderNumber,
		"total":        formatMoney(total),
		"status":       string(domain.OrderStatusPending),
	})
	if err != nil {
		return domain.CreateOrderResponse{}, err
	}

	order, err := s.orders.Create(ctx, repository.CreateOrderParams{
		UserID:                userID,
		OrderNumber:           orderNumber,
		QRPayload:             string(qrPayload),
		Subtotal:              formatMoney(subtotal),
		DiscountAmount:        formatMoney(discount),
		Total:                 formatMoney(total),
		HadPrestigeAtCheckout: hasPrestige,
		Items:                 items,
	})
	if err != nil {
		return domain.CreateOrderResponse{}, err
	}

	return domain.CreateOrderResponse{
		OrderNumber:     order.OrderNumber,
		QRPayload:       order.QRPayload,
		Status:          order.Status,
		Subtotal:        order.Subtotal,
		DiscountAmount:  order.DiscountAmount,
		Total:           order.Total,
		PrestigeApplied: hasPrestige && discount > 0,
	}, nil
}

func (s *OrderService) ConfirmPayment(ctx context.Context, orderNumber string) (domain.Order, error) {
	order, orderID, userID, err := s.orders.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		return domain.Order{}, err
	}

	if order.Status != domain.OrderStatusPending {
		return domain.Order{}, fmt.Errorf("%w: order is not pending", domain.ErrInvalid)
	}

	if err := s.orders.MarkPaid(ctx, orderID); err != nil {
		return domain.Order{}, err
	}
	order.Status = domain.OrderStatusPaid

	subtotal, err := parseMoney(order.Subtotal)
	if err != nil {
		return domain.Order{}, err
	}

	// Grant prestige on FIRST paid order ≥ ₱1000 when user did NOT have prestige at checkout.
	if !order.HadPrestigeAtCheckout && subtotal >= domain.PrestigeEarnThresholdPHP {
		expiresAt := time.Now().AddDate(0, 0, domain.PrestigeValidityDays)
		if err := s.prestige.GrantFromOrder(ctx, userID, orderID, expiresAt); err != nil {
			return domain.Order{}, err
		}
	}

	return order, nil
}

func (s *OrderService) GetByOrderNumber(ctx context.Context, orderNumber string) (domain.Order, error) {
	order, _, _, err := s.orders.GetByOrderNumber(ctx, orderNumber)
	return order, err
}

func calculateCheckoutTotals(subtotal float64, hasPrestige bool) (discount, total float64) {
	if hasPrestige && subtotal >= domain.PrestigeDiscountThresholdPHP {
		discount = roundMoney(subtotal * domain.PrestigeDiscountRate)
		total = roundMoney(subtotal - discount)
		return discount, total
	}
	return 0, subtotal
}

func parseMoney(value string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(value), 64)
}

func formatMoney(value float64) string {
	return fmt.Sprintf("%.2f", roundMoney(value))
}

func roundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}

func generateOrderNumber() string {
	return fmt.Sprintf("ORD-%s-%s", time.Now().Format("20060102"), strings.ToUpper(uuid.NewString()[:8]))
}
```

**QR payload (for counter scan):** JSON string the cashier app decodes in Step 09:

```json
{"order_number":"ORD-20260831-AB12CD34","total":"560.00","status":"pending"}
```

The **`order_number`** is also shown in large text on the customer screen — cashier can type it manually if the QR photo won't scan.

---

### 5. Dashboard service

Create `ws/internal/service/dashboard_service.go`:

```go
package service

import (
	"context"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

type DashboardService struct {
	orders   *repository.OrderRepository
	products *repository.ProductRepository
	users    *repository.UserRepository
	prestige *repository.PrestigeRepository
}

func NewDashboardService(
	orders *repository.OrderRepository,
	products *repository.ProductRepository,
	users *repository.UserRepository,
	prestige *repository.PrestigeRepository,
) *DashboardService {
	return &DashboardService{
		orders:   orders,
		products: products,
		users:    users,
		prestige: prestige,
	}
}

func (s *DashboardService) Stats(ctx context.Context) (domain.DashboardStats, error) {
	totalSales, err := s.orders.SumPaidSales(ctx)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	totalOrders, err := s.orders.CountAll(ctx)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	pendingOrders, err := s.orders.CountByStatus(ctx, domain.OrderStatusPending)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	totalProducts, err := s.products.CountAll(ctx)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	totalUsers, err := s.users.CountAll(ctx)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	activePrestige, err := s.prestige.CountActive(ctx)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	return domain.DashboardStats{
		TotalSales:     totalSales,
		TotalOrders:    totalOrders,
		PendingOrders:  pendingOrders,
		TotalProducts:  totalProducts,
		TotalUsers:     totalUsers,
		ActivePrestige: activePrestige,
	}, nil
}
```

---

### 6. Handlers

#### `ws/internal/handler/order_handler.go`

```go
package handler

import (
	"encoding/json"
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := domain.UserFromContext(r.Context())
	if !ok {
		response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
		return
	}

	var in domain.CreateOrderInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Fail(w, http.StatusBadRequest, "Invalid JSON body.", nil)
		return
	}

	result, err := h.svc.Create(r.Context(), claims.UserID, in)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.Created(w, "Order created.", result)
}

func (h *OrderHandler) Get(w http.ResponseWriter, r *http.Request) {
	orderNumber := r.PathValue("order_number")

	order, err := h.svc.GetByOrderNumber(r.Context(), orderNumber)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Order retrieved.", order)
}

func (h *OrderHandler) ConfirmPayment(w http.ResponseWriter, r *http.Request) {
	orderNumber := r.PathValue("order_number")

	order, err := h.svc.ConfirmPayment(r.Context(), orderNumber)
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Payment confirmed.", order)
}
```

#### `ws/internal/handler/dashboard_handler.go`

```go
package handler

import (
	"net/http"

	"golang-monorepo/internal/handler/response"
	"golang-monorepo/internal/service"
)

type DashboardHandler struct {
	svc *service.DashboardService
}

func NewDashboardHandler(svc *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{svc: svc}
}

func (h *DashboardHandler) Stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.svc.Stats(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}

	response.OK(w, "Dashboard stats retrieved.", stats)
}
```

---

### 7. Include prestige in auth responses

Update `ws/internal/service/auth_service.go` so **register**, **login**, and **`/auth/me`** all return `prestige` on the user object.

**Flow:** `Me` / `buildAuthResponse` → `loadPrestigeStatus(userUUID)` → `GetInternalIDByUUID` → `HasActivePrestige` → set `PublicUser.Prestige`.

#### Struct + constructor

Add `prestige` to `AuthService` and inject it in `NewAuthService`:

```go
type AuthService struct {
	users    *repository.UserRepository
	prestige *repository.PrestigeRepository
	perms    *repository.PermissionRepository
	jwt      *auth.JWTService
	cfg      *config.Config
}

func NewAuthService(
	users *repository.UserRepository,
	prestige *repository.PrestigeRepository,
	perms *repository.PermissionRepository,
	jwt *auth.JWTService,
	cfg *config.Config,
) *AuthService {
	return &AuthService{users: users, prestige: prestige, perms: perms, jwt: jwt, cfg: cfg}
}
```

#### `Me` — load prestige after permissions

```go
func (s *AuthService) Me(ctx context.Context, userUUID string) (domain.PublicUser, error) {
	user, err := s.users.GetByUUID(ctx, userUUID)
	if err != nil {
		return domain.PublicUser{}, err
	}

	claims, err := s.perms.LoadForUser(ctx, user.ID)
	if err != nil {
		return domain.PublicUser{}, err
	}

	prestige, err := s.loadPrestigeStatus(ctx, user.ID)
	if err != nil {
		return domain.PublicUser{}, err
	}

	return domain.PublicUser{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		Prestige:    prestige,
	}, nil
}
```

#### `buildAuthResponse` — same for register / login

Register and Login already call `buildAuthResponse`; add prestige there so the JWT payload and login/register JSON include it:

```go
func (s *AuthService) buildAuthResponse(ctx context.Context, user domain.User) (domain.AuthResponse, error) {
	claims, err := s.perms.LoadForUser(ctx, user.ID)
	if err != nil {
		return domain.AuthResponse{}, err
	}

	prestige, err := s.loadPrestigeStatus(ctx, user.ID)
	if err != nil {
		return domain.AuthResponse{}, err
	}

	public := domain.PublicUser{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		Prestige:    prestige,
	}

	token, err := s.jwt.Sign(public)
	if err != nil {
		return domain.AuthResponse{}, err
	}

	return domain.AuthResponse{User: public, Token: token}, nil
}
```

#### Helper — resolve UUID → internal ID → active prestige row

```go
func (s *AuthService) loadPrestigeStatus(ctx context.Context, userUUID string) (domain.PrestigeStatus, error) {
	userID, err := s.users.GetInternalIDByUUID(ctx, userUUID)
	if err != nil {
		return domain.PrestigeStatus{}, err
	}
	active, expiresAt, err := s.prestige.HasActivePrestige(ctx, userID)
	if err != nil {
		return domain.PrestigeStatus{}, err
	}
	return domain.PrestigeStatus{Active: active, ExpiresAt: expiresAt}, nil
}
```

#### Wire `PrestigeRepository` in routes

In `ws/internal/handler/routes.go`, create `prestigeRepo` once and pass it into **both** `NewAuthService` and the order/dashboard services (see section 8).

**Example JSON** (`GET /api/v1/auth/me`):

```json
{
  "prestige": {
    "active": true,
    "expires_at": "2027-08-31T12:00:00Z"
  }
}
```

No active prestige → `"prestige": { "active": false }` (`expires_at` omitted).

---

### 8. Routes

Update `ws/internal/handler/routes.go` — add repos/services/handlers:

```go
	prestigeRepo := repository.NewPrestigeRepository(db)

	// Auth — prestige on register / login / me
	authSvc := service.NewAuthService(userRepo, prestigeRepo, permRepo, jwtSvc, cfg)

	orderRepo := repository.NewOrderRepository(db)

	orderSvc := service.NewOrderService(orderRepo, productRepo, userRepo, prestigeRepo)
	dashboardSvc := service.NewDashboardService(orderRepo, productRepo, userRepo, prestigeRepo)

	orders := NewOrderHandler(orderSvc)
	dashboard := NewDashboardHandler(dashboardSvc)

	// Orders — authenticated shoppers
	mux.Handle("POST /api/v1/orders",
		Chain(http.HandlerFunc(orders.Create), authenticate))
	mux.Handle("GET /api/v1/orders/{order_number}",
		Chain(http.HandlerFunc(orders.Get), authenticate))

	// Payment confirm — cashier_two / super_admin (Step 09 UI)
	mux.Handle("PATCH /api/v1/orders/{order_number}/pay",
		Chain(http.HandlerFunc(orders.ConfirmPayment), authenticate,
			perm(domain.ResourcePayments, domain.ActionUpdate)))

	// Admin dashboard stats
	mux.Handle("GET /api/v1/admin/dashboard",
		Chain(http.HandlerFunc(dashboard.Stats), authenticate,
			perm(domain.ResourceProducts, domain.ActionRead)))
```

> Create `prestigeRepo` **once** and reuse it for auth, orders, and dashboard. Replace your existing `NewAuthService(userRepo, permRepo, …)` call with the version that includes `prestigeRepo` (section 7).

> Cashier and super_admin have `products:read` — they can load dashboard stats. Adjust permission if you prefer a dedicated resource later.

---

### 9. Verify with curl

```bash
# Login as test user (shopper)
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"G0l@ng2026"}' | jq -r '.data.token')

# Check prestige status (should be inactive for new user)
curl -s http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer $TOKEN" | jq '.data.prestige'

# Create order (replace PRODUCT_UUID)
curl -s -X POST http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"items":[{"product_id":"PRODUCT_UUID","quantity":2}]}' | jq

# Confirm payment as cashier_two (grants prestige if subtotal ≥ 1000)
CTWO_TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"cashier_two@example.com","password":"password"}' | jq -r '.data.token')

curl -s -X PATCH http://localhost:8080/api/v1/orders/ORD-YYYYMMDD-XXXXXXXX/pay \
  -H "Authorization: Bearer $CTWO_TOKEN" | jq

# Dashboard stats (cashier)
CASHIER_TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"cashier@example.com","password":"password"}' | jq -r '.data.token')

curl -s http://localhost:8080/api/v1/admin/dashboard \
  -H "Authorization: Bearer $CASHIER_TOKEN" | jq
```

---

## Part B — Auth & navigation fixes

### 10. Auth store — admin access helper

Add to `site/apps/web/src/stores/auth-store.ts`:

```ts
hasAdminAccess: () => boolean
```

Full helper inside the store:

```ts
hasAdminAccess: () => {
  const { can } = get()
  return (
    can("products", "read") ||
    can("categories", "read") ||
    can("user_prestige", "read") ||
    can("payments", "read")
  )
},
```

---

### 11. Guest add-to-cart → login

#### Replace `site/apps/web/src/features/catalog/product-card.tsx`

```tsx
import { useNavigate } from "react-router-dom"
import { Heart, ShoppingCart } from "lucide-react"

import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import type { Product } from "@/types/api"
import { useAuthStore } from "@/stores/auth-store"
import { useCartStore } from "@/stores/cart-store"
import { useWishlistStore } from "@/stores/wishlist-store"

type Props = {
  product: Product
}

export function ProductCard({ product }: Props) {
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const addItem = useCartStore((s) => s.addItem)
  const { toggle, has } = useWishlistStore()
  const saved = has(product.id)

  function handleAddToCart() {
    addItem(product, 1)
    if (!user) {
      navigate("/login", { state: { from: "/" } })
    }
  }

  return (
    <Card className="flex h-full flex-col">
      <CardHeader className="pb-2">
        <div className="flex items-start justify-between gap-2">
          <CardTitle className="line-clamp-2 text-base">
            {product.name}
          </CardTitle>
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={saved ? "Remove from wishlist" : "Save product"}
            onClick={() => toggle(product)}
          >
            <Heart className={saved ? "fill-current text-red-500" : ""} />
          </Button>
        </div>
        {product.category_slug && (
          <Badge variant="secondary">{product.category_slug}</Badge>
        )}
      </CardHeader>
      <CardContent className="flex-1 text-sm text-muted-foreground">
        <p className="line-clamp-3">
          {product.description ?? "No description."}
        </p>
        <p className="mt-3 text-lg font-semibold text-foreground">
          ₱{product.price}
        </p>
      </CardContent>
      <CardFooter>
        <Button className="w-full" onClick={handleAddToCart}>
          <ShoppingCart />
          Add to cart
        </Button>
      </CardFooter>
    </Card>
  )
}
```

> Cart uses the same Zustand `persist` key — items added as a guest remain after login.

---

### 12. Hide cart badge when logged out

#### Update `site/apps/web/src/features/catalog/catalog-page.tsx`

Only show the cart badge when `user` is set:

```tsx
import { useAuthStore } from "@/stores/auth-store"

export function CatalogPage() {
  const user = useAuthStore((s) => s.user)
  const cartCount = useCartStore((s) => s.totalItems())

  // inside JSX header:
  {user && (
    <Badge variant="outline">Cart: {cartCount} item(s)</Badge>
  )}
```

---

### 13. Login redirect by role

#### Replace `site/apps/web/src/features/auth/login-page.tsx`

```tsx
import { useState } from "react"
import { Link, useLocation, useNavigate } from "react-router-dom"

import { Button } from "@workspace/ui/components/button"
import { Card, CardContent, CardHeader, CardTitle } from "@workspace/ui/components/card"
import { Input } from "@workspace/ui/components/input"
import { Label } from "@workspace/ui/components/label"
import { login } from "@/api/auth"
import { useAuthStore } from "@/stores/auth-store"

export function LoginPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const setSession = useAuthStore((s) => s.setSession)
  const hasAdminAccess = useAuthStore((s) => s.hasAdminAccess)

  const from =
    (location.state as { from?: string } | null)?.from ?? "/"

  const [email, setEmail] = useState("")
  const [password, setPassword] = useState("")
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault()
    setLoading(true)
    setError(null)
    try {
      const data = await login({ email, password })
      setSession(data.user, data.token)

      // Staff → admin dashboard; shoppers → return URL or shop
      if (hasAdminAccess()) {
        navigate("/admin/dashboard", { replace: true })
      } else {
        navigate(from, { replace: true })
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Login failed")
    } finally {
      setLoading(false)
    }
  }

  return (
    <Card className="mx-auto max-w-md">
      <CardHeader>
        <CardTitle>Login</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={onSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="email">Email</Label>
            <Input
              id="email"
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="password">Password</Label>
            <Input
              id="password"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
            />
          </div>
          {error && <p className="text-destructive text-sm">{error}</p>}
          <Button type="submit" className="w-full" disabled={loading}>
            {loading ? "Signing in…" : "Sign in"}
          </Button>
        </form>
        <p className="mt-4 text-sm text-muted-foreground">
          No account?{" "}
          <Link to="/register" className="underline">
            Register
          </Link>
        </p>
      </CardContent>
    </Card>
  )
}
```

> **Note:** Call `hasAdminAccess()` **after** `setSession` — or compute from `data.user.permissions` inline if Zustand hasn't re-rendered yet:

```ts
setSession(data.user, data.token)
const staff =
  data.user.permissions.some(
    (p) => p.action === "read" && p.resource !== "payments",
  ) || data.user.roles.includes("super_admin")
```

Simplest fix — check roles directly:

```ts
const isStaff = data.user.roles.some((r) =>
  ["cashier", "super_admin", "cashier_two"].includes(r),
)
navigate(isStaff ? "/admin/dashboard" : from, { replace: true })
```

Use whichever you prefer; role check is most reliable immediately after login.

---

### 14. Logout → `/login`

#### Update `site/apps/web/src/components/layout/app-shell.tsx`

```tsx
import { Link, Outlet, useNavigate } from "react-router-dom"

// inside component:
const navigate = useNavigate()

function handleLogout() {
  clearSession()
  navigate("/login", { replace: true })
}

// replace onClick on Logout button:
<Button variant="ghost" onClick={handleLogout}>
  Logout
</Button>
```

---

## Part C — Cart & checkout UI

### 15. Install QR library

```bash
cd site
npm install qrcode.react
```

---

### 16. Types + API

#### Append to `site/apps/web/src/types/api.ts`

```ts
export type PrestigeStatus = {
  active: boolean
  expires_at?: string | null
}

export type CreateOrderItemInput = {
  product_id: string
  quantity: number
}

export type CreateOrderInput = {
  items: CreateOrderItemInput[]
}

export type CreateOrderResponse = {
  order_number: string
  qr_payload: string
  status: "pending" | "paid" | "cancelled"
  subtotal: string
  discount_amount: string
  total: string
  prestige_applied: boolean
}

export type DashboardStats = {
  total_sales: string
  total_orders: number
  pending_orders: number
  total_products: number
  total_users: number
  active_prestige: number
}
```

Update `PublicUser`:

```ts
export type PublicUser = {
  id: string
  name: string
  email: string
  roles: string[]
  permissions: Permission[]
  prestige: PrestigeStatus
}
```

#### Create `site/apps/web/src/api/orders.ts`

```ts
import { apiClient, unwrap } from "@/api/client"
import type { ApiEnvelope, CreateOrderInput, CreateOrderResponse } from "@/types/api"

export function createOrder(input: CreateOrderInput) {
  return unwrap(
    apiClient.post<ApiEnvelope<CreateOrderResponse>>("/api/v1/orders", input),
  )
}

export function fetchOrder(orderNumber: string) {
  return unwrap(
    apiClient.get<ApiEnvelope<import("@/types/api").Order>>(
      `/api/v1/orders/${orderNumber}`,
    ),
  )
}
```

Add `Order` type to `types/api.ts` if you use `fetchOrder` (mirror backend `Order` struct).

#### Create `site/apps/web/src/api/dashboard.ts`

```ts
import { apiClient, unwrap } from "@/api/client"
import type { ApiEnvelope, DashboardStats } from "@/types/api"

export function fetchDashboardStats() {
  return unwrap(
    apiClient.get<ApiEnvelope<DashboardStats>>("/api/v1/admin/dashboard"),
  )
}
```

---

### 17. Cart page

Create `site/apps/web/src/features/cart/cart-page.tsx`:

```tsx
import { Link, useNavigate } from "react-router-dom"
import { Minus, Plus, Trash2 } from "lucide-react"

import { Button } from "@workspace/ui/components/button"
import { Card, CardContent, CardHeader, CardTitle } from "@workspace/ui/components/card"
import { useAuthStore } from "@/stores/auth-store"
import { useCartStore } from "@/stores/cart-store"

export function CartPage() {
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const items = useCartStore((s) => s.items)
  const updateQuantity = useCartStore((s) => s.updateQuantity)
  const removeItem = useCartStore((s) => s.removeItem)
  const subtotal = useCartStore((s) => s.subtotal())

  const hasPrestige = user?.prestige.active ?? false
  const discountEligible = hasPrestige && subtotal >= 800
  const estimatedDiscount = discountEligible ? subtotal * 0.3 : 0
  const estimatedTotal = subtotal - estimatedDiscount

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

      <div className="grid gap-4">
        {items.map(({ product, quantity }) => (
          <Card key={product.id}>
            <CardHeader className="pb-2">
              <CardTitle className="text-base">{product.name}</CardTitle>
            </CardHeader>
            <CardContent className="flex flex-wrap items-center justify-between gap-4">
              <p className="font-semibold">₱{product.price}</p>
              <div className="flex items-center gap-2">
                <Button
                  variant="outline"
                  size="icon-sm"
                  onClick={() => updateQuantity(product.id, quantity - 1)}
                >
                  <Minus className="size-4" />
                </Button>
                <span className="w-8 text-center">{quantity}</span>
                <Button
                  variant="outline"
                  size="icon-sm"
                  onClick={() => updateQuantity(product.id, quantity + 1)}
                >
                  <Plus className="size-4" />
                </Button>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  onClick={() => removeItem(product.id)}
                >
                  <Trash2 className="size-4" />
                </Button>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      <Card>
        <CardContent className="space-y-2 pt-6">
          <div className="flex justify-between text-sm">
            <span>Subtotal</span>
            <span>₱{subtotal.toFixed(2)}</span>
          </div>
          {hasPrestige ? (
            <p className="text-muted-foreground text-xs">
              Prestige active — 30% off applies at checkout when subtotal ≥ ₱800
            </p>
          ) : (
            <p className="text-muted-foreground text-xs">
              Spend ₱1,000+ on a paid order to earn Prestige (discount starts on
              your next purchase)
            </p>
          )}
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
          <p className="text-muted-foreground text-xs">
            Final totals are calculated by the server at checkout.
          </p>
          <Button className="w-full" onClick={() => navigate("/checkout")}>
            Proceed to checkout
          </Button>
        </CardContent>
      </Card>
    </div>
  )
}
```

---

### 18. Checkout + QR success page

Create `site/apps/web/src/features/checkout/checkout-page.tsx`:

```tsx
import { useState } from "react"
import { useNavigate } from "react-router-dom"
import { QRCodeSVG } from "qrcode.react"

import { Button } from "@workspace/ui/components/button"
import { Card, CardContent, CardHeader, CardTitle } from "@workspace/ui/components/card"
import { createOrder } from "@/api/orders"
import { useCartStore } from "@/stores/cart-store"

export function CheckoutPage() {
  const navigate = useNavigate()
  const items = useCartStore((s) => s.items)
  const clearCart = useCartStore((s) => s.clearCart)

  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [result, setResult] = useState<Awaited<ReturnType<typeof createOrder>> | null>(null)

  async function handleCheckout() {
    setLoading(true)
    setError(null)
    try {
      const order = await createOrder({
        items: items.map((i) => ({
          product_id: i.product.id,
          quantity: i.quantity,
        })),
      })
      clearCart()
      setResult(order)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Checkout failed")
    } finally {
      setLoading(false)
    }
  }

  if (result) {
    return (
      <div className="mx-auto max-w-md space-y-6 text-center">
        <h1 className="text-2xl font-semibold">Take this to the counter</h1>
        <p className="text-muted-foreground text-sm">
          Screenshot or photograph this screen. Pay at the counter — the cashier
          will scan the QR code or enter your order number below if scanning
          fails.
        </p>
        <Card>
          <CardHeader>
            <CardTitle className="font-mono text-base">{result.order_number}</CardTitle>
            <p className="text-muted-foreground text-xs">
              Order number (backup if QR does not scan)
            </p>
          </CardHeader>
          <CardContent className="flex flex-col items-center gap-4">
            <QRCodeSVG value={result.qr_payload} size={200} />
            <div className="w-full space-y-1 text-sm">
              <div className="flex justify-between">
                <span>Subtotal</span>
                <span>₱{result.subtotal}</span>
              </div>
              {parseFloat(result.discount_amount) > 0 && (
                <div className="flex justify-between text-green-600">
                  <span>Prestige discount</span>
                  <span>-₱{result.discount_amount}</span>
                </div>
              )}
              <div className="flex justify-between font-semibold">
                <span>Pay at counter</span>
                <span>₱{result.total}</span>
              </div>
              <p className="text-muted-foreground text-xs">
                Status: {result.status} — awaiting payment
              </p>
            </div>
          </CardContent>
        </Card>
        <Button onClick={() => navigate("/")}>Back to shop</Button>
      </div>
    )
  }

  return (
    <div className="mx-auto max-w-md space-y-4">
      <h1 className="text-2xl font-semibold">Confirm checkout</h1>
      <p className="text-muted-foreground text-sm">
        {items.length} item(s). You will receive a QR code and order number to
        pay at the counter — no online payment.
      </p>
      {error && <p className="text-destructive text-sm">{error}</p>}
      <Button className="w-full" disabled={loading} onClick={handleCheckout}>
        {loading ? "Placing order…" : "Place order"}
      </Button>
      <Button variant="outline" className="w-full" onClick={() => navigate("/cart")}>
        Back to cart
      </Button>
    </div>
  )
}
```

---

### 19. Router — cart + checkout routes

Update `site/apps/web/src/router.tsx` — add under `AppShell` children with `RequireAuth`:

```tsx
import { CartPage } from "@/features/cart/cart-page"
import { CheckoutPage } from "@/features/checkout/checkout-page"

// inside AppShell children, wrap with RequireAuth:
{
  element: <RequireAuth />,
  children: [
    { path: "cart", element: <CartPage /> },
    { path: "checkout", element: <CheckoutPage /> },
  ],
},
```

---

## Part D — Admin dashboard stub

### 20. Dashboard page

Create `site/apps/web/src/features/admin/dashboard-page.tsx`:

```tsx
import { useQuery } from "@tanstack/react-query"

import { Card, CardContent, CardHeader, CardTitle } from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import { fetchDashboardStats } from "@/api/dashboard"

export function DashboardPage() {
  const { data, isLoading, error } = useQuery({
    queryKey: ["admin", "dashboard"],
    queryFn: fetchDashboardStats,
  })

  if (isLoading) {
    return (
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {Array.from({ length: 6 }).map((_, i) => (
          <Skeleton key={i} className="h-28" />
        ))}
      </div>
    )
  }

  if (error) {
    return (
      <p className="text-destructive text-sm">
        {error instanceof Error ? error.message : "Failed to load dashboard"}
      </p>
    )
  }

  if (!data) return null

  const cards = [
    { label: "Total sales (paid)", value: `₱${data.total_sales}` },
    { label: "Total orders", value: data.total_orders },
    { label: "Pending orders", value: data.pending_orders },
    { label: "Products", value: data.total_products },
    { label: "Users", value: data.total_users },
    { label: "Active prestige passes", value: data.active_prestige },
  ]

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">Dashboard</h1>
      <p className="text-muted-foreground text-sm">
        Cart and wishlist counts are client-side only — not included here.
      </p>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {cards.map((card) => (
          <Card key={card.label}>
            <CardHeader className="pb-2">
              <CardTitle className="text-sm font-medium text-muted-foreground">
                {card.label}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-2xl font-semibold">{card.value}</p>
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  )
}
```

---

### 21. Admin nav + index redirect

#### Update `site/apps/web/src/features/admin/admin-layout.tsx`

Add dashboard link first in `navItems`:

```tsx
{ to: "/admin/dashboard", label: "Dashboard", resource: "products" },
```

> Dashboard uses `products:read` gate — cashier and super_admin have it.

#### Update `site/apps/web/src/features/admin/admin-index-redirect.tsx`

```tsx
export function AdminIndexRedirect() {
  const { can } = usePermissions()

  if (can("products", "read")) {
    return <Navigate to="/admin/dashboard" replace />
  }
  // ... rest unchanged (categories, prestige, payments)
}
```

#### Update `site/apps/web/src/router.tsx` — admin routes

```tsx
import { DashboardPage } from "@/features/admin/dashboard-page"

// inside AdminLayout children:
{
  element: <RequirePermission resource="products" />,
  children: [
    { path: "dashboard", element: <DashboardPage /> },
    { path: "products", element: <ProductsAdminPage /> },
  ],
},
```

---

## Common mistakes

| Problem | Fix |
|---------|-----|
| Discount applied on first ₱1,000 order | Prestige is granted **after pay**, not at checkout — check `had_prestige_at_checkout` |
| Guest cart lost after login | Add item **before** redirect; same `cart-storage` persist key |
| Cart badge visible when logged out | Wrap catalog badge with `{user && …}` |
| Staff lands on shop after login | Redirect `cashier` / `super_admin` / `cashier_two` to `/admin/dashboard` |
| Logout stays on protected page | `navigate("/login", { replace: true })` after `clearSession()` |
| `product_id` FK error on order insert | Use `GetInternalIDByUUID` — orders store BIGINT FKs |
| QR doesn't render | `npm install qrcode.react` in `site/` |
| Cashier can't find order | QR encodes JSON; fallback is **order number** text (e.g. `ORD-20260831-AB12CD34`) |
| Used `shipped` status somewhere | Kiosk model uses only `pending`, `paid`, `cancelled` |

---

## File map

| File | Action |
|------|--------|
| `migrations/20260831193000_add_checkout_prestige.sql` | Create / run |
| `migrations/20260831200000_order_status_kiosk.sql` | Create / run (drop `shipped`) |
| `domain/order.go`, `domain/prestige.go`, `domain/user.go` | Create / update |
| `repository/order_repository.go`, `prestige_repository.go` | Create |
| `repository/user_repository.go`, `product_repository.go` | Extend (internal IDs + counts) |
| `service/order_service.go`, `dashboard_service.go` | Create |
| `service/auth_service.go` | Update — inject `PrestigeRepository`; set `Prestige` in `Me` + `buildAuthResponse` |
| `handler/order_handler.go`, `dashboard_handler.go` | Create |
| `handler/routes.go` | Update — `prestigeRepo` for auth, orders, dashboard |
| `site/.../stores/auth-store.ts` | Update (`hasAdminAccess`) |
| `site/.../features/catalog/product-card.tsx` | Update |
| `site/.../features/catalog/catalog-page.tsx` | Update |
| `site/.../features/auth/login-page.tsx` | Update |
| `site/.../components/layout/app-shell.tsx` | Update (logout redirect) |
| `site/.../api/orders.ts`, `api/dashboard.ts` | Create |
| `site/.../features/cart/cart-page.tsx` | Create |
| `site/.../features/checkout/checkout-page.tsx` | Create |
| `site/.../features/admin/dashboard-page.tsx` | Create |
| `site/.../router.tsx` | Update |

---

## Done? What's next

Continue with **Step 09** — Counter payment UI (cashier kiosk):

- **Scan QR** from customer's phone/screenshot (decode `qr_payload` → `order_number`)
- **Manual entry** — type order number when QR scan fails
- `PATCH /orders/{order_number}/pay` to mark `paid` after cash/card received at counter
- Optional: cancel pending orders (`cancelled`)
- Prestige pass admin table for `cashier_two` / super_admin
- Pending vs paid order lists on dashboard

Prestige grant on pay is already implemented in Step 08 — Step 09 wires the **counter-facing** cashier UI.
