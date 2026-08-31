package domain

import "context"

type contextKey string

const userContextKey contextKey = "authUser"

type AuthClaims struct {
	UserID string
	Email  string
	Role   Role
}

func ContextWithUser(ctx context.Context, claims AuthClaims) context.Context {
	return context.WithValue(ctx, userContextKey, claims)
}

func UserFromContext(ctx context.Context) (AuthClaims, bool) {
	claims, ok := ctx.Value(userContextKey).(AuthClaims)
	return claims, ok
}
