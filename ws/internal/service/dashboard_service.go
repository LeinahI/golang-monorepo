package service

import (
	"context"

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
		TotalSales:     totalSales,
		TotalOrders:    totalOrders,
		PendingOrders:  pendingOrders,
		TotalProducts:  totalProducts,
		TotalUsers:     totalUsers,
		ActivePrestige: activePrestige,
	}, nil
}

func (s *DashboardService) Charts(ctx context.Context) (domain.DashboardCharts, error) {
	sales, err := s.orders.SalesByDay(ctx, 7)
	if err != nil {
		return domain.DashboardCharts{}, err
	}
	byStatus, err := s.orders.CountGroupedByStatus(ctx)
	if err != nil {
		return domain.DashboardCharts{}, err
	}
	recent, err := s.orders.ListSummaries(ctx, "", 10)
	if err != nil {
		return domain.DashboardCharts{}, err
	}
	return domain.DashboardCharts{
		SalesByDay:     sales,
		OrdersByStatus: byStatus,
		RecentOrders:   recent,
	}, nil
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
