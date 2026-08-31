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

func (s *CategoryService) Create(ctx context.Context, in domain.CreateCategoryInput) (domain.Category, error) {
	if err := s.validateCreate(in); err != nil {
		return domain.Category{}, err
	}
	return s.categories.Create(ctx, in)
}

func (s *CategoryService) Update(ctx context.Context, id string, in domain.UpdateCategoryInput) (domain.Category, error) {
	if err := validateUUID(id); err != nil {
		return domain.Category{}, fmt.Errorf("%w: %v", domain.ErrInvalid, err)
	}
	if err := s.validateUpdate(in); err != nil {
		return domain.Category{}, err
	}
	return s.categories.UpdateByUUID(ctx, id, in)
}

func (s *CategoryService) Delete(ctx context.Context, id string) error {
	if err := validateUUID(id); err != nil {
		return fmt.Errorf("%w: %v", domain.ErrInvalid, err)
	}
	return s.categories.DeleteByUUID(ctx, id)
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

func (s *CategoryService) validateCreate(in domain.CreateCategoryInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Slug = strings.TrimSpace(strings.ToLower(in.Slug))

	var errs []string
	if in.Name == "" {
		errs = append(errs, "name is required")
	}
	if in.Slug == "" {
		errs = append(errs, "slug is required")
	} else if !slugPattern.MatchString(in.Slug) {
		errs = append(errs, "slug must be lowercase alphanumeric with hyphens")
	}
	if len(errs) > 0 {
		return fmt.Errorf("%w: %s", domain.ErrInvalid, strings.Join(errs, "; "))
	}
	return nil
}

func (s *CategoryService) validateUpdate(in domain.UpdateCategoryInput) error {
	var errs []string

	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		errs = append(errs, "name cannot be empty")
	}
	if in.Slug != nil {
		slug := strings.TrimSpace(strings.ToLower(*in.Slug))
		if slug == "" {
			errs = append(errs, "slug cannot be empty")
		} else if !slugPattern.MatchString(slug) {
			errs = append(errs, "slug must be lowercase alphanumeric with hyphens")
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%w: %s", domain.ErrInvalid, strings.Join(errs, "; "))
	}
	return nil
}
