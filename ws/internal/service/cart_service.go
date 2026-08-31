package service

import (
	"context"
	"fmt"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

type CartService struct {
	carts *repository.CartRepository
	users *repository.UserRepository
}

func NewCartService(carts *repository.CartRepository, users *repository.UserRepository) *CartService {
	return &CartService{carts: carts, users: users}
}

func (s *CartService) List(ctx context.Context, userUUID string) ([]domain.CartItem, error) {
	userID, err := s.users.GetInternalIDByUUID(ctx, userUUID)
	if err != nil {
		return nil, err
	}
	items, err := s.carts.ListForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []domain.CartItem{}, nil
	}
	return items, nil
}

func (s *CartService) Sync(ctx context.Context, userUUID string, in domain.SyncCartInput) ([]domain.CartItem, error) {
	userID, err := s.users.GetInternalIDByUUID(ctx, userUUID)
	if err != nil {
		return nil, err
	}
	for _, line := range in.Items {
		if line.Quantity <= 0 {
			return nil, fmt.Errorf("%w: quantity must be positive", domain.ErrInvalid)
		}
	}
	if err := s.carts.ReplaceForUser(ctx, userID, in.Items); err != nil {
		return nil, err
	}
	return s.List(ctx, userUUID)
}
