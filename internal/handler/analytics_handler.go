package handler

import (
	"errors"
	"net/http"

	"github.com/umarfarooq/pulsebid/internal/repository"
	"github.com/umarfarooq/pulsebid/internal/service"
)

type AnalyticsHandler struct {
	svc *service.AnalyticsService
}

func NewAnalyticsHandler(svc *service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{svc: svc}
}

func (h *AnalyticsHandler) GetCampaignAnalytics(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	stats, err := h.svc.GetCampaignAnalytics(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "campaign not found")
		return
	}
	if err != nil {
		WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to compute campaign analytics")
		return
	}
	WriteJSON(w, http.StatusOK, stats)
}

func (h *AnalyticsHandler) GetOverview(w http.ResponseWriter, r *http.Request) {
	stats, err := h.svc.GetOverview(r.Context())
	if err != nil {
		WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to compute overview analytics")
		return
	}
	WriteJSON(w, http.StatusOK, stats)
}
