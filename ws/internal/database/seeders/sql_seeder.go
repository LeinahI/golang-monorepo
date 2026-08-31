package seeder

import (
	"context"
	"database/sql"
	_ "embed"
)

//go:embed sql/product_categories.sql
var productCategoriesSQL string

//go:embed sql/products.sql
var productsSQL string

type SQLSeeder struct {
	db   *sql.DB
	name string
	sql  string
}

func NewSQLSeeder(db *sql.DB, name, sql string) *SQLSeeder {
	return &SQLSeeder{db: db, name: name, sql: sql}
}

func (s *SQLSeeder) Name() string { return s.name }

func (s *SQLSeeder) Run(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, s.sql)
	return err
}
