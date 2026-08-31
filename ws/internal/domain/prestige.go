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
