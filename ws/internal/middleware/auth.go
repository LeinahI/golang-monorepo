package middleware

import (
	"net/http"
	"strings"

	"golang-monorepo/internal/auth"
	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/handler/response"
)

func Authenticate(jwt *auth.JWTService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				response.Fail(w, http.StatusUnauthorized, "Authorization header required.", nil)
				return
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				response.Fail(w, http.StatusUnauthorized, "Invalid authorization header.", nil)
				return
			}

			claims, err := jwt.Parse(parts[1])
			if err != nil {
				response.FromError(w, err)
				return
			}

			ctx := domain.ContextWithUser(r.Context(), claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
