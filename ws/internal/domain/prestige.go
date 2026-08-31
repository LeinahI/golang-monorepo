package domain

import "time"

const (
	PrestigeEarnThresholdPHP     = 1000.0 // grant after paid order (no prestige at checkout)
	PrestigeDiscountThresholdPHP = 800.0  // min subtotal for 30% off when prestige active
	PrestigeDiscountRate         = 0.30
	PrestigeValidityDays         = 365
)

type UserPrestige struct {
	ID        int64
	UserID    int64
	GrantedAt time.Time
	ExpiresAt time.Time
}

type PrestigeStatus struct {
	Active    bool       `json:"active"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type PrestigePassRow struct {
	ID            int64     `json:"id"`
	UserID        string    `json:"user_id"`
	UserEmail     string    `json:"user_email"`
	UserName      string    `json:"user_name"`
	GrantedAt     time.Time `json:"granted_at"`
	ExpiresAt     time.Time `json:"expires_at"`
	SourceOrderID *int64    `json:"source_order_id,omitempty"`
	Active        bool      `json:"active"`
}
