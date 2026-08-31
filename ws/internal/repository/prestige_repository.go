package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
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
