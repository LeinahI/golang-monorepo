package middleware

import (
	"net/http"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
)

func RequireRoles(roles ...domain.Role) func(http.Handler) http.Handler {
	allowed := make(map[domain.Role]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := domain.UserFromContext(r.Context())
			if !ok {
				response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
				return
			}

			if _, ok := allowed[claims.Role]; !ok {
				response.Fail(w, http.StatusForbidden, "Forbidden.", nil)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
