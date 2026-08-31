package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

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
