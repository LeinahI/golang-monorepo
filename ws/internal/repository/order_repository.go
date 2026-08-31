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

func (r *OrderRepository) MarkPaidAndDecrementStock(ctx context.Context, orderID int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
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

	rows, err := tx.QueryContext(ctx, `
		SELECT oi.product_id, oi.quantity, p.name
		FROM order_items oi
		JOIN products p ON p.id = oi.product_id
		WHERE oi.order_id = $1
	`, orderID)
	if err != nil {
		return err
	}
	defer rows.Close()

	type line struct {
		productID int64
		quantity  int
		name      string
	}
	var lines []line
	for rows.Next() {
		var l line
		if err := rows.Scan(&l.productID, &l.quantity, &l.name); err != nil {
			return err
		}
		lines = append(lines, l)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, l := range lines {
		res, err := tx.ExecContext(ctx, `
			UPDATE products
			SET stock = stock - $1, updated_at = NOW()
			WHERE id = $2 AND stock >= $1
		`, l.quantity, l.productID)
		if err != nil {
			return err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return fmt.Errorf("%w: insufficient stock for %s", domain.ErrInvalid, l.name)
		}
	}

	return tx.Commit()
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
		  AND created_at >= NOW() - make_interval(days => $1)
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

func (r *OrderRepository) SalesByProduct(ctx context.Context, limit int) ([]domain.ProductSalesPoint, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.name,
		       COALESCE(SUM(oi.quantity * oi.unit_price), 0)::text,
		       COALESCE(SUM(oi.quantity), 0)::int
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id AND o.status = 'paid'
		JOIN products p ON p.id = oi.product_id
		GROUP BY p.id, p.name
		ORDER BY SUM(oi.quantity * oi.unit_price) DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.ProductSalesPoint{}
	for rows.Next() {
		var p domain.ProductSalesPoint
		if err := rows.Scan(&p.ProductName, &p.Total, &p.Quantity); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
