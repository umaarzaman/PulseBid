package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/umarfarooq/pulsebid/internal/cache"
	"github.com/umarfarooq/pulsebid/internal/repository/postgres"
)

type HealthHandler struct {
	store        *postgres.Store
	redis        *cache.Client
	kafkaEnabled bool
}

func NewHealthHandler(store *postgres.Store, redis *cache.Client, kafkaEnabled bool) *HealthHandler {
	return &HealthHandler{
		store:        store,
		redis:        redis,
		kafkaEnabled: kafkaEnabled,
	}
}

func (h *HealthHandler) Healthz(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"service":   "pulsebid",
		"timestamp": time.Now().UTC(),
	})
}

func (h *HealthHandler) Readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	checks := map[string]string{
		"postgres": "ok",
		"redis":    "disabled",
		"kafka":    "disabled",
	}
	ready := true

	if h.store == nil || h.store.Pool == nil {
		checks["postgres"] = "unavailable"
		ready = false
	} else if err := h.store.Pool.Ping(ctx); err != nil {
		checks["postgres"] = "error: " + err.Error()
		ready = false
	}

	if h.redis != nil && h.redis.Enabled() {
		if err := h.redis.Ping(ctx); err != nil {
			checks["redis"] = "error: " + err.Error()
			ready = false
		} else {
			checks["redis"] = "ok"
		}
	}

	if h.kafkaEnabled {
		checks["kafka"] = "configured"
	}

	status := http.StatusOK
	if !ready {
		status = http.StatusServiceUnavailable
	}
	WriteJSON(w, status, map[string]any{
		"ready":     ready,
		"checks":    checks,
		"timestamp": time.Now().UTC(),
	})
}
