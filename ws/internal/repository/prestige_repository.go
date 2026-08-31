package repository

import (
	"context"
	"database/sql"
	"errors"
	"golang-monorepo/internal/domain"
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

func (r *PrestigeRepository) GrantsByDay(ctx context.Context, days int) ([]domain.PrestigeTrendPoint, error) {
	if days <= 0 {
		days = 7
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT to_char(granted_at::date, 'Dy') AS label,
		       COUNT(*)::int
		FROM user_prestige
		WHERE granted_at >= NOW() - make_interval(days => $1)
		GROUP BY granted_at::date, label
		ORDER BY MIN(granted_at::date) ASC
	`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.PrestigeTrendPoint{}
	for rows.Next() {
		var p domain.PrestigeTrendPoint
		if err := rows.Scan(&p.Label, &p.Count); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *PrestigeRepository) GrantsByWeek(ctx context.Context, weeks int) ([]domain.PrestigeTrendPoint, error) {
	if weeks <= 0 {
		weeks = 4
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT 'W' || to_char(date_trunc('week', granted_at), 'WW') AS label,
		       COUNT(*)::int
		FROM user_prestige
		WHERE granted_at >= NOW() - make_interval(weeks => $1)
		GROUP BY date_trunc('week', granted_at), label
		ORDER BY date_trunc('week', granted_at) ASC
	`, weeks)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.PrestigeTrendPoint{}
	for rows.Next() {
		var p domain.PrestigeTrendPoint
		if err := rows.Scan(&p.Label, &p.Count); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
