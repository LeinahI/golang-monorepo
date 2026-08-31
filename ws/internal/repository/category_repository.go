package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"golang-monorepo/internal/domain"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) List(ctx context.Context) ([]domain.Category, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT uuid, name, slug, created_at, updated_at
		FROM product_categories
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []domain.Category
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (r *CategoryRepository) GetBySlug(ctx context.Context, slug string) (domain.Category, error) {
	var c domain.Category
	err := r.db.QueryRowContext(ctx, `
		SELECT uuid, name, slug, created_at, updated_at
		FROM product_categories
		WHERE slug = $1
	`, slug).Scan(&c.ID, &c.Name, &c.Slug, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Category{}, domain.ErrNotFound
	}
	return c, err
}

func (r *CategoryRepository) GetByUUID(ctx context.Context, categoryUUID string) (domain.Category, error) {
	var c domain.Category
	err := r.db.QueryRowContext(ctx, `
		SELECT uuid, name, slug, created_at, updated_at
		FROM product_categories
		WHERE uuid = $1
	`, categoryUUID).Scan(&c.ID, &c.Name, &c.Slug, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Category{}, domain.ErrNotFound
	}
	return c, err
}

func (r *CategoryRepository) Create(ctx context.Context, in domain.CreateCategoryInput) (domain.Category, error) {
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO product_categories (name, slug)
		VALUES ($1, $2)
		RETURNING uuid, name, slug, created_at, updated_at
	`, in.Name, in.Slug)

	var c domain.Category
	err := row.Scan(&c.ID, &c.Name, &c.Slug, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Category{}, domain.ErrConflict
		}
		return domain.Category{}, err
	}
	return c, nil
}

func (r *CategoryRepository) UpdateByUUID(ctx context.Context, categoryUUID string, in domain.UpdateCategoryInput) (domain.Category, error) {
	sets := []string{"updated_at = NOW()"}
	args := []any{}
	argN := 1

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

	if len(sets) == 1 {
		return r.GetByUUID(ctx, categoryUUID)
	}

	args = append(args, categoryUUID)
	query := fmt.Sprintf(`
		UPDATE product_categories SET %s WHERE uuid = $%d
		RETURNING uuid, name, slug, created_at, updated_at
	`, strings.Join(sets, ", "), argN)

	var c domain.Category
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&c.ID, &c.Name, &c.Slug, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Category{}, domain.ErrNotFound
	}
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Category{}, domain.ErrConflict
		}
		return domain.Category{}, err
	}
	return c, nil
}

func (r *CategoryRepository) DeleteByUUID(ctx context.Context, categoryUUID string) error {
	res, err := r.db.ExecContext(ctx, `
		DELETE FROM product_categories WHERE uuid = $1
	`, categoryUUID)
	if err != nil {
		if isForeignKeyViolation(err) {
			return fmt.Errorf("%w: category has products", domain.ErrConflict)
		}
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

func isForeignKeyViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "foreign key")
}
