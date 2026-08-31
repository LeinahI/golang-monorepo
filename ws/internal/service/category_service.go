package service

import (
	"context"
	"fmt"
	"strings"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

type CategoryService struct {
	categories *repository.CategoryRepository
	products   *repository.ProductRepository
}

func NewCategoryService(
	categories *repository.CategoryRepository,
	products *repository.ProductRepository,
) *CategoryService {
	return &CategoryService{
		categories: categories,
		products:   products,
	}
}

func (s *CategoryService) List(ctx context.Context) ([]domain.Category, error) {
	categories, err := s.categories.List(ctx)
	if err != nil {
		return nil, err
	}
	if categories == nil {
		return []domain.Category{}, nil
	}
	return categories, nil
}

func (s *CategoryService) ProductsBySlug(
	ctx context.Context,
	slug string,
	page, perPage int,
	query string,
) (domain.PaginatedProducts, error) {
	slug = strings.TrimSpace(strings.ToLower(slug))
	if slug == "" {
		return domain.PaginatedProducts{}, fmt.Errorf("%w: slug is required", domain.ErrInvalid)
	}
	if !slugPattern.MatchString(slug) {
		return domain.PaginatedProducts{}, fmt.Errorf("%w: invalid slug format", domain.ErrInvalid)
	}

	if _, err := s.categories.GetBySlug(ctx, slug); err != nil {
		return domain.PaginatedProducts{}, err
	}

	return s.products.ListPaginated(ctx, domain.ListProductsFilter{
		CategorySlug: slug,
		Query:        query,
		Page:         page,
		PerPage:      perPage,
	})
}
