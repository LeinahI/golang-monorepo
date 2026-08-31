package domain

import "time"

type Product struct {
	ID           string    `json:"id"`
	CategoryID   string    `json:"category_id"`
	CategorySlug string    `json:"category_slug,omitempty"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	Description  *string   `json:"description"`
	Price        string    `json:"price"` // NUMERIC(12,2) as string — avoids float rounding
	Stock        int       `json:"stock"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateProductInput struct {
	CategoryID  string  `json:"category_id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`
	Price       string  `json:"price"`
	Stock       int     `json:"stock"`
}

type UpdateProductInput struct {
	CategoryID  *string `json:"category_id"`
	Name        *string `json:"name"`
	Slug        *string `json:"slug"`
	Description *string `json:"description"`
	Price       *string `json:"price"`
	Stock       *int    `json:"stock"`
}

type ListProductsFilter struct {
	CategorySlug string
	Query        string // matches name or slug (ILIKE)
	Page         int
	PerPage      int
}
