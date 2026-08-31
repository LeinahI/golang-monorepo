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
		SELECT uuid, name, email, password_hash, role, created_at, updated_at
		FROM users WHERE email = $1
	`, email))
}

func (r *UserRepository) GetByUUID(ctx context.Context, userUUID string) (domain.User, error) {
	return r.scanUser(r.db.QueryRowContext(ctx, `
		SELECT uuid, name, email, password_hash, role, created_at, updated_at
		FROM users WHERE uuid = $1
	`, userUUID))
}

func (r *UserRepository) Create(ctx context.Context, name, email, passwordHash string, role domain.Role) (domain.User, error) {
	var userUUID string
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO users (name, email, password_hash, role)
		VALUES ($1, $2, $3, $4)
		RETURNING uuid
	`, name, email, passwordHash, role).Scan(&userUUID)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.User{}, domain.ErrConflict
		}
		return domain.User{}, err
	}
	return r.GetByUUID(ctx, userUUID)
}

func (r *UserRepository) scanUser(row *sql.Row) (domain.User, error) {
	var u domain.User
	var role string
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &role, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	u.Role = domain.Role(role)
	return u, nil
}

func (r *UserRepository) ToPublic(u domain.User) domain.PublicUser {
	return domain.PublicUser{
		ID:    u.ID,
		Name:  u.Name,
		Email: u.Email,
		Role:  u.Role,
	}
}
