package middleware

import (
	"net/http"
	"strings"

	"github.com/umarfarooq/pulsebid/internal/handler"
	"github.com/umarfarooq/pulsebid/internal/service"
)

// RequireAuth verifies the Bearer JWT token on administrative endpoints.
func RequireAuth(authSvc *service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				handler.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "missing or invalid Authorization header")
				return
			}
			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			if _, err := authSvc.VerifyToken(tokenStr); err != nil {
				handler.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired token")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
