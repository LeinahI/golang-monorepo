package domain

type CartItem struct {
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	ProductSlug string `json:"product_slug"`
	Price       string `json:"price"`
	Stock       int    `json:"stock"`
	Quantity    int    `json:"quantity"`
}

type SyncCartInput struct {
	Items []SyncCartItemInput `json:"items"`
}

type SyncCartItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}
