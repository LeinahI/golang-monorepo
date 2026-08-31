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
