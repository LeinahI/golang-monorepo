package domain

import "time"

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type CreateOrderInput struct {
	Items []CreateOrderItemInput `json:"items"`
}

type CreateOrderItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type Order struct {
	ID                    string      `json:"id"`
	OrderNumber           string      `json:"order_number"`
	Status                OrderStatus `json:"status"`
	Subtotal              string      `json:"subtotal"`
	DiscountAmount        string      `json:"discount_amount"`
	Total                 string      `json:"total"`
	QRPayload             string      `json:"qr_payload"`
	HadPrestigeAtCheckout bool        `json:"had_prestige_at_checkout"`
	CreatedAt             time.Time   `json:"created_at"`
}

type OrderSummary struct {
	OrderNumber    string      `json:"order_number"`
	Status         OrderStatus `json:"status"`
	Subtotal       string      `json:"subtotal"`
	DiscountAmount string      `json:"discount_amount"`
	Total          string      `json:"total"`
	CustomerEmail  string      `json:"customer_email,omitempty"`
	CreatedAt      time.Time   `json:"created_at"`
}

type DashboardCharts struct {
	SalesByProduct []ProductSalesPoint `json:"sales_by_product"`
}

type ProductSalesPoint struct {
	ProductName string `json:"product_name"`
	Total       string `json:"total"`
	Quantity    int    `json:"quantity"`
}

type PrestigeTrendPoint struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

type SalesDayPoint struct {
	Date  string `json:"date"`
	Total string `json:"total"`
}

type StatusCount struct {
	Status OrderStatus `json:"status"`
	Count  int         `json:"count"`
}

// CreateOrderResponse is returned from POST /orders (frontend checkout).
type CreateOrderResponse struct {
	OrderNumber     string      `json:"order_number"`
	QRPayload       string      `json:"qr_payload"`
	Status          OrderStatus `json:"status"`
	Subtotal        string      `json:"subtotal"`
	DiscountAmount  string      `json:"discount_amount"`
	Total           string      `json:"total"`
	PrestigeApplied bool        `json:"prestige_applied"`
}

type DashboardStats struct {
	TotalSales      string `json:"total_sales"`
	ExpectedSales   string `json:"expected_sales"`
	CancelledOrders int    `json:"cancelled_orders"`
	TotalOrders     int    `json:"total_orders"`
	PendingOrders   int    `json:"pending_orders"`
	TotalProducts   int    `json:"total_products"`
	TotalUsers      int    `json:"total_users"`
	ActivePrestige  int    `json:"active_prestige"`
}
