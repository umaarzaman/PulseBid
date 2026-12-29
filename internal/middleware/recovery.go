package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/umarfarooq/pulsebid/internal/handler"
)

func Recovery(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.Error("panic recovered", "panic", rec, "stack", string(debug.Stack()))
					handler.WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected internal error occurred")
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
