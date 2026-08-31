package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

type OrderService struct {
	orders   *repository.OrderRepository
	products *repository.ProductRepository
	users    *repository.UserRepository
	prestige *repository.PrestigeRepository
	carts    *repository.CartRepository
}

func NewOrderService(
	orders *repository.OrderRepository,
	products *repository.ProductRepository,
	users *repository.UserRepository,
	prestige *repository.PrestigeRepository,
	carts *repository.CartRepository,
) *OrderService {
	return &OrderService{
		orders:   orders,
		products: products,
		users:    users,
		prestige: prestige,
		carts:    carts,
	}
}

func (s *OrderService) Create(ctx context.Context, userUUID string, in domain.CreateOrderInput) (domain.CreateOrderResponse, error) {
	if len(in.Items) == 0 {
		return domain.CreateOrderResponse{}, fmt.Errorf("%w: cart is empty", domain.ErrInvalid)
	}

	userID, err := s.users.GetInternalIDByUUID(ctx, userUUID)
	if err != nil {
		return domain.CreateOrderResponse{}, err
	}

	hasPrestige, _, err := s.prestige.HasActivePrestige(ctx, userID)
	if err != nil {
		return domain.CreateOrderResponse{}, err
	}

	var subtotal float64
	items := make([]repository.CreateOrderItemParams, 0, len(in.Items))
	requestedQty := map[string]int{}

	for _, line := range in.Items {
		if line.Quantity <= 0 {
			return domain.CreateOrderResponse{}, fmt.Errorf("%w: quantity must be positive", domain.ErrInvalid)
		}
		requestedQty[line.ProductID] += line.Quantity
	}

	for productUUID, totalQty := range requestedQty {
		product, err := s.products.GetByUUID(ctx, productUUID)
		if err != nil {
			return domain.CreateOrderResponse{}, err
		}
		if totalQty > product.Stock {
			return domain.CreateOrderResponse{}, fmt.Errorf(
				"%w: insufficient stock for %s (requested %d, available %d)",
				domain.ErrInvalid, product.Name, totalQty, product.Stock,
			)
		}
	}

	for _, line := range in.Items {
		product, err := s.products.GetByUUID(ctx, line.ProductID)
		if err != nil {
			return domain.CreateOrderResponse{}, err
		}

		internalID, err := s.products.GetInternalIDByUUID(ctx, line.ProductID)
		if err != nil {
			return domain.CreateOrderResponse{}, err
		}

		unitPrice, err := parseMoney(product.Price)
		if err != nil {
			return domain.CreateOrderResponse{}, fmt.Errorf("%w: invalid product price", domain.ErrInvalid)
		}

		subtotal += unitPrice * float64(line.Quantity)
		items = append(items, repository.CreateOrderItemParams{
			ProductID: internalID,
			Quantity:  line.Quantity,
			UnitPrice: formatMoney(unitPrice),
		})
	}

	discount, total := calculateCheckoutTotals(subtotal, hasPrestige)

	orderNumber := generateOrderNumber()
	qrPayload, err := json.Marshal(map[string]string{
		"order_number": orderNumber,
		"total":        formatMoney(total),
		"status":       string(domain.OrderStatusPending),
	})
	if err != nil {
		return domain.CreateOrderResponse{}, err
	}

	order, err := s.orders.Create(ctx, repository.CreateOrderParams{
		UserID:                userID,
		OrderNumber:           orderNumber,
		QRPayload:             string(qrPayload),
		Subtotal:              formatMoney(subtotal),
		DiscountAmount:        formatMoney(discount),
		Total:                 formatMoney(total),
		HadPrestigeAtCheckout: hasPrestige,
		Items:                 items,
	})
	if err != nil {
		return domain.CreateOrderResponse{}, err
	}

	_ = s.carts.ClearForUser(ctx, userID)

	return domain.CreateOrderResponse{
		OrderNumber:     order.OrderNumber,
		QRPayload:       order.QRPayload,
		Status:          order.Status,
		Subtotal:        order.Subtotal,
		DiscountAmount:  order.DiscountAmount,
		Total:           order.Total,
		PrestigeApplied: hasPrestige && discount > 0,
	}, nil
}

func (s *OrderService) ConfirmPayment(ctx context.Context, orderNumber string) (domain.Order, error) {
	order, orderID, userID, err := s.orders.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		return domain.Order{}, err
	}

	if order.Status != domain.OrderStatusPending {
		return domain.Order{}, fmt.Errorf("%w: order is not pending", domain.ErrInvalid)
	}

	if err := s.orders.MarkPaidAndDecrementStock(ctx, orderID); err != nil {
		return domain.Order{}, err
	}
	order.Status = domain.OrderStatusPaid

	subtotal, err := parseMoney(order.Subtotal)
	if err != nil {
		return domain.Order{}, err
	}

	// Grant prestige on FIRST paid order ≥ ₱1000 when user did NOT have prestige at checkout.
	if !order.HadPrestigeAtCheckout && subtotal >= domain.PrestigeEarnThresholdPHP {
		expiresAt := time.Now().AddDate(0, 0, domain.PrestigeValidityDays)
		if err := s.prestige.GrantFromOrder(ctx, userID, orderID, expiresAt); err != nil {
			return domain.Order{}, err
		}
	}

	return order, nil
}

func (s *OrderService) GetByOrderNumber(ctx context.Context, orderNumber string) (domain.Order, error) {
	order, _, _, err := s.orders.GetByOrderNumber(ctx, orderNumber)
	return order, err
}

func calculateCheckoutTotals(subtotal float64, hasPrestige bool) (discount, total float64) {
	if hasPrestige && subtotal >= domain.PrestigeDiscountThresholdPHP {
		discount = roundMoney(subtotal * domain.PrestigeDiscountRate)
		total = roundMoney(subtotal - discount)
		return discount, total
	}
	return 0, subtotal
}

func parseMoney(value string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(value), 64)
}

func formatMoney(value float64) string {
	return fmt.Sprintf("%.2f", roundMoney(value))
}

func roundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}

func generateOrderNumber() string {
	return fmt.Sprintf("ORD-%s-%s", time.Now().Format("20060102"), strings.ToUpper(uuid.NewString()[:8]))
}

func (s *OrderService) Cancel(ctx context.Context, orderNumber string) (domain.Order, error) {
	order, orderID, _, err := s.orders.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		return domain.Order{}, err
	}
	if err := s.orders.MarkCancelled(ctx, orderID); err != nil {
		return domain.Order{}, err
	}
	order.Status = domain.OrderStatusCancelled
	return order, nil
}

func (s *OrderService) ListAdmin(ctx context.Context, status domain.OrderStatus) ([]domain.OrderSummary, error) {
	return s.orders.ListSummaries(ctx, status, 100)
}
