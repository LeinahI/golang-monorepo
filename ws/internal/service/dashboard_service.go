package service

import (
	"context"
	"strings"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

type DashboardService struct {
	orders   *repository.OrderRepository
	products *repository.ProductRepository
	users    *repository.UserRepository
	prestige *repository.PrestigeRepository
}

func NewDashboardService(
	orders *repository.OrderRepository,
	products *repository.ProductRepository,
	users *repository.UserRepository,
	prestige *repository.PrestigeRepository,
) *DashboardService {
	return &DashboardService{
		orders:   orders,
		products: products,
		users:    users,
		prestige: prestige,
	}
}

func (s *DashboardService) Stats(ctx context.Context) (domain.DashboardStats, error) {
	totalSales, err := s.orders.SumPaidSales(ctx)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	expectedSales, err := s.products.SumPotentialSales(ctx)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	cancelledOrders, err := s.orders.CountByStatus(ctx, domain.OrderStatusCancelled)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	totalOrders, err := s.orders.CountAll(ctx)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	pendingOrders, err := s.orders.CountByStatus(ctx, domain.OrderStatusPending)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	totalProducts, err := s.products.CountAll(ctx)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	totalUsers, err := s.users.CountAll(ctx)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	activePrestige, err := s.prestige.CountActive(ctx)
	if err != nil {
		return domain.DashboardStats{}, err
	}

	return domain.DashboardStats{
		TotalSales:      totalSales,
		ExpectedSales:   expectedSales,
		CancelledOrders: cancelledOrders,
		TotalOrders:     totalOrders,
		PendingOrders:   pendingOrders,
		TotalProducts:   totalProducts,
		TotalUsers:      totalUsers,
		ActivePrestige:  activePrestige,
	}, nil
}

func (s *DashboardService) Charts(ctx context.Context) (domain.DashboardCharts, error) {
	salesByProduct, err := s.orders.SalesByProduct(ctx, 8)
	if err != nil {
		return domain.DashboardCharts{}, err
	}
	if salesByProduct == nil {
		salesByProduct = []domain.ProductSalesPoint{}
	}
	return domain.DashboardCharts{
		SalesByProduct: salesByProduct,
	}, nil
}

func (s *DashboardService) PrestigeTrend(ctx context.Context, period string) ([]domain.PrestigeTrendPoint, error) {
	switch strings.ToLower(strings.TrimSpace(period)) {
	case "monthly":
		points, err := s.prestige.GrantsByWeek(ctx, 4)
		if err != nil {
			return nil, err
		}
		if points == nil {
			return []domain.PrestigeTrendPoint{}, nil
		}
		return points, nil
	default:
		points, err := s.prestige.GrantsByDay(ctx, 7)
		if err != nil {
			return nil, err
		}
		if points == nil {
			return []domain.PrestigeTrendPoint{}, nil
		}
		return points, nil
	}
}

func (s *DashboardService) ListPrestige(ctx context.Context) ([]domain.PrestigePassRow, error) {
	rows, err := s.prestige.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return []domain.PrestigePassRow{}, nil
	}
	return rows, nil
}
