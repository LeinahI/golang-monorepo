package middleware

import (
	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
	"net/http"
)

func RequirePermission(resource domain.Resource, action domain.Action) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := domain.UserFromContext(r.Context())
			if !ok {
				response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
				return
			}

			// super_admin bypasses checks (has all permissions in DB anyway)
			if claims.IsSuperAdmin || domain.HasPermission(claims.Permissions, resource, action) {
				next.ServeHTTP(w, r)
				return
			}

			response.Fail(w, http.StatusForbidden, "Forbidden.", nil)
		})
	}
}

func RequireStaff() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := domain.UserFromContext(r.Context())
			if !ok {
				response.Fail(w, http.StatusUnauthorized, "Unauthorized.", nil)
				return
			}

			if claims.IsSuperAdmin || domain.HasStaffAccess(claims.Permissions) {
				next.ServeHTTP(w, r)
				return
			}

			response.Fail(w, http.StatusForbidden, "Forbidden.", nil)
		})
	}
}
