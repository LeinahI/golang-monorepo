package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"golang-monorepo/internal/domain"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) ListPaginated(ctx context.Context, filter domain.ListProductsFilter) (domain.PaginatedProducts, error) {
	params := domain.NormalizePageParams(filter.Page, filter.PerPage)

	where := "WHERE 1=1"
	args := []any{}
	argN := 1

	if filter.CategorySlug != "" {
		where += fmt.Sprintf(" AND c.slug = $%d", argN)
		args = append(args, filter.CategorySlug)
		argN++
	}
	if filter.Query != "" {
		where += fmt.Sprintf(" AND (p.name ILIKE $%d OR p.slug ILIKE $%d)", argN, argN)
		args = append(args, "%"+filter.Query+"%")
		argN++
	}

	var total int
	countQuery := `
		SELECT COUNT(*)
		FROM products p
		JOIN product_categories c ON c.id = p.category_id
	` + where
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return domain.PaginatedProducts{}, err
	}

	offset := (params.Page - 1) * params.PerPage
	listArgs := append(append([]any{}, args...), params.PerPage, offset)

	query := fmt.Sprintf(`
		SELECT p.uuid, c.uuid, c.slug, p.name, p.slug, p.description, p.price::text,
		       p.stock, p.created_at, p.updated_at
		FROM products p
		JOIN product_categories c ON c.id = p.category_id
		%s
		ORDER BY p.name ASC
		LIMIT $%d OFFSET $%d
	`, where, argN, argN+1)

	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return domain.PaginatedProducts{}, err
	}
	defer rows.Close()

	items := []domain.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return domain.PaginatedProducts{}, err
		}
		items = append(items, p)
	}
	if err := rows.Err(); err != nil {
		return domain.PaginatedProducts{}, err
	}

	return domain.PaginatedProducts{
		Items: items,
		Meta:  domain.NewPageMeta(params, total),
	}, nil
}

func (r *ProductRepository) GetByUUID(ctx context.Context, productUUID string) (domain.Product, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT p.uuid, c.uuid, c.slug, p.name, p.slug, p.description, p.price::text,
		       p.stock, p.created_at, p.updated_at
		FROM products p
		JOIN product_categories c ON c.id = p.category_id
		WHERE p.uuid = $1
	`, productUUID)

	p, err := scanProduct(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Product{}, domain.ErrNotFound
	}
	return p, err
}

func (r *ProductRepository) Create(ctx context.Context, in domain.CreateProductInput) (domain.Product, error) {
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO products (category_id, name, slug, description, price, stock)
		SELECT c.id, $2, $3, $4, $5::numeric, $6
		FROM product_categories c
		WHERE c.uuid = $1
		RETURNING uuid
	`, in.CategoryID, in.Name, in.Slug, in.Description, in.Price, in.Stock)

	var productUUID string
	err := row.Scan(&productUUID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Product{}, domain.ErrNotFound
		}
		if isUniqueViolation(err) {
			return domain.Product{}, domain.ErrConflict
		}
		return domain.Product{}, err
	}

	return r.GetByUUID(ctx, productUUID)
}

func (r *ProductRepository) UpdateByUUID(ctx context.Context, productUUID string, in domain.UpdateProductInput) (domain.Product, error) {
	sets := []string{"updated_at = NOW()"}
	args := []any{}
	argN := 1

	if in.CategoryID != nil {
		sets = append(sets, fmt.Sprintf(
			"category_id = (SELECT id FROM product_categories WHERE uuid = $%d)", argN,
		))
		args = append(args, *in.CategoryID)
		argN++
	}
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
	if in.Description != nil {
		sets = append(sets, fmt.Sprintf("description = $%d", argN))
		args = append(args, *in.Description)
		argN++
	}
	if in.Price != nil {
		sets = append(sets, fmt.Sprintf("price = $%d::numeric", argN))
		args = append(args, *in.Price)
		argN++
	}
	if in.Stock != nil {
		sets = append(sets, fmt.Sprintf("stock = $%d", argN))
		args = append(args, *in.Stock)
		argN++
	}

	if len(sets) == 1 {
		return r.GetByUUID(ctx, productUUID)
	}

	args = append(args, productUUID)
	query := fmt.Sprintf(`
		UPDATE products SET %s WHERE uuid = $%d
		RETURNING uuid
	`, strings.Join(sets, ", "), argN)

	var updatedUUID string
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&updatedUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Product{}, domain.ErrNotFound
	}
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Product{}, domain.ErrConflict
		}
		return domain.Product{}, err
	}

	return r.GetByUUID(ctx, updatedUUID)
}

func (r *ProductRepository) DeleteByUUID(ctx context.Context, productUUID string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM products WHERE uuid = $1`, productUUID)
	if err != nil {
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

func (r *ProductRepository) CategoryExistsByUUID(ctx context.Context, categoryUUID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM product_categories WHERE uuid = $1)
	`, categoryUUID).Scan(&exists)
	return exists, err
}

type scannable interface {
	Scan(dest ...any) error
}

func scanProduct(row scannable) (domain.Product, error) {
	var p domain.Product
	var desc sql.NullString
	err := row.Scan(
		&p.ID, &p.CategoryID, &p.CategorySlug,
		&p.Name, &p.Slug, &desc, &p.Price,
		&p.Stock, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return domain.Product{}, err
	}
	if desc.Valid {
		p.Description = &desc.String
	}
	return p, nil
}

func isUniqueViolation(err error) bool {
	// pgx/stdlib wraps postgres errors; string match is enough for this step
	return err != nil && strings.Contains(err.Error(), "duplicate key")
}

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

func (r *ProductRepository) SumPotentialSales(ctx context.Context) (string, error) {
	var total sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(price * stock), 0)::text FROM products
	`).Scan(&total)
	if err != nil {
		return "0.00", err
	}
	if !total.Valid {
		return "0.00", nil
	}
	return total.String, nil
}
