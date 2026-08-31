package repository

import (
	"context"
	"database/sql"
	"errors"

	"golang-monorepo/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	return r.scanUser(r.db.QueryRowContext(ctx, `
		SELECT uuid, name, email, password_hash, created_at, updated_at
		FROM users WHERE email = $1
	`, email))
}

func (r *UserRepository) GetByUUID(ctx context.Context, userUUID string) (domain.User, error) {
	return r.scanUser(r.db.QueryRowContext(ctx, `
		SELECT uuid, name, email, password_hash, created_at, updated_at
		FROM users WHERE uuid = $1
	`, userUUID))
}

// Create inserts a user and assigns ONE role by slug (e.g. "user", "cashier").
func (r *UserRepository) Create(
	ctx context.Context,
	name, email, passwordHash, roleSlug string,
) (domain.User, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.User{}, err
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
			return domain.User{}, domain.ErrConflict
		}
		return domain.User{}, err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE slug = $2
	`, userID, roleSlug)
	if err != nil {
		return domain.User{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.User{}, err
	}

	return r.GetByUUID(ctx, userUUID)
}

func (r *UserRepository) scanUser(row *sql.Row) (domain.User, error) {
	var u domain.User
	err := row.Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return u, err
}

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
