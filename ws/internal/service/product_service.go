package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var pricePattern = regexp.MustCompile(`^\d+(?:\.\d{1,2})?$`)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) List(ctx context.Context, filter domain.ListProductsFilter) (domain.PaginatedProducts, error) {
	return s.repo.ListPaginated(ctx, filter)
}

func (s *ProductService) GetByID(ctx context.Context, id string) (domain.Product, error) {
	if err := validateUUID(id); err != nil {
		return domain.Product{}, fmt.Errorf("%w: %v", domain.ErrInvalid, err)
	}
	return s.repo.GetByUUID(ctx, id)
}

func (s *ProductService) Create(ctx context.Context, in domain.CreateProductInput) (domain.Product, error) {
	if err := s.validateCreate(in); err != nil {
		return domain.Product{}, err
	}

	exists, err := s.repo.CategoryExistsByUUID(ctx, in.CategoryID)
	if err != nil {
		return domain.Product{}, err
	}
	if !exists {
		return domain.Product{}, fmt.Errorf("%w: category not found", domain.ErrNotFound)
	}

	return s.repo.Create(ctx, in)
}

func (s *ProductService) Update(ctx context.Context, id string, in domain.UpdateProductInput) (domain.Product, error) {
	if err := validateUUID(id); err != nil {
		return domain.Product{}, fmt.Errorf("%w: %v", domain.ErrInvalid, err)
	}
	if err := s.validateUpdate(in); err != nil {
		return domain.Product{}, err
	}

	if in.CategoryID != nil {
		exists, err := s.repo.CategoryExistsByUUID(ctx, *in.CategoryID)
		if err != nil {
			return domain.Product{}, err
		}
		if !exists {
			return domain.Product{}, fmt.Errorf("%w: category not found", domain.ErrNotFound)
		}
	}

	return s.repo.UpdateByUUID(ctx, id, in)
}

func (s *ProductService) Delete(ctx context.Context, id string) error {
	if err := validateUUID(id); err != nil {
		return fmt.Errorf("%w: %v", domain.ErrInvalid, err)
	}
	return s.repo.DeleteByUUID(ctx, id)
}

func (s *ProductService) validateCreate(in domain.CreateProductInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Slug = strings.TrimSpace(strings.ToLower(in.Slug))
	in.Price = strings.TrimSpace(in.Price)

	var fieldErrors []string

	if in.CategoryID == "" {
		fieldErrors = append(fieldErrors, "category_id is required")
	} else if err := validateUUID(in.CategoryID); err != nil {
		fieldErrors = append(fieldErrors, "category_id must be a valid UUID")
	}
	if in.Name == "" {
		fieldErrors = append(fieldErrors, "name is required")
	}
	if in.Slug == "" {
		fieldErrors = append(fieldErrors, "slug is required")
	} else if !slugPattern.MatchString(in.Slug) {
		fieldErrors = append(fieldErrors, "slug must be lowercase alphanumeric with hyphens")
	}
	if in.Price == "" {
		fieldErrors = append(fieldErrors, "price is required")
	} else if !pricePattern.MatchString(in.Price) {
		fieldErrors = append(fieldErrors, "price must be a positive number with up to 2 decimal places")
	}
	if in.Stock < 0 {
		fieldErrors = append(fieldErrors, "stock cannot be negative")
	}

	if len(fieldErrors) > 0 {
		return fmt.Errorf("%w: %s", domain.ErrInvalid, strings.Join(fieldErrors, "; "))
	}
	return nil
}

func (s *ProductService) validateUpdate(in domain.UpdateProductInput) error {
	var fieldErrors []string

	if in.CategoryID != nil {
		if err := validateUUID(*in.CategoryID); err != nil {
			fieldErrors = append(fieldErrors, "category_id must be a valid UUID")
		}
	}
	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		fieldErrors = append(fieldErrors, "name cannot be empty")
	}
	if in.Slug != nil {
		slug := strings.TrimSpace(strings.ToLower(*in.Slug))
		if slug == "" {
			fieldErrors = append(fieldErrors, "slug cannot be empty")
		} else if !slugPattern.MatchString(slug) {
			fieldErrors = append(fieldErrors, "slug must be lowercase alphanumeric with hyphens")
		}
	}
	if in.Price != nil {
		price := strings.TrimSpace(*in.Price)
		if !pricePattern.MatchString(price) {
			fieldErrors = append(fieldErrors, "price must be a positive number with up to 2 decimal places")
		}
	}
	if in.Stock != nil && *in.Stock < 0 {
		fieldErrors = append(fieldErrors, "stock cannot be negative")
	}

	if len(fieldErrors) > 0 {
		return fmt.Errorf("%w: %s", domain.ErrInvalid, strings.Join(fieldErrors, "; "))
	}
	return nil
}

func validateUUID(value string) error {
	if _, err := uuid.Parse(value); err != nil {
		return fmt.Errorf("invalid UUID %q", value)
	}
	return nil
}
