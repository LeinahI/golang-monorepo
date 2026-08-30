package seeder

import (
	"context"
	"database/sql"
	"fmt"

	"golang-monorepo/internal/config"
	"golang-monorepo/internal/crypto"
)

type Seeder interface {
	Name() string
	Run(ctx context.Context) error
}

type Deps struct {
	DB        *sql.DB
	Cfg       *config.Config
	SeederCfg *config.SeederConfig
	Enc       *crypto.Encrypter
}

// RunAll is the DatabaseSeeder equivalent — call seeders in order.
func RunAll(ctx context.Context, deps Deps) error {
	seeders := []Seeder{
		NewUserSeeder(deps),
		NewSQLSeeder(deps.DB, "product_categories", productCategoriesSQL),
		NewSQLSeeder(deps.DB, "products", productsSQL),
	}

	for _, s := range seeders {
		if err := s.Run(ctx); err != nil {
			return fmt.Errorf("seeder %s: %w", s.Name(), err)
		}
	}
	return nil
}
