package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/umarfarooq/pulsebid/internal/models"
	"github.com/umarfarooq/pulsebid/internal/repository"
	"github.com/umarfarooq/pulsebid/internal/service"
)

type AuctionHandler struct {
	svc *service.AuctionService
}

func NewAuctionHandler(svc *service.AuctionService) *AuctionHandler {
	return &AuctionHandler{svc: svc}
}

func (h *AuctionHandler) Execute(w http.ResponseWriter, r *http.Request) {
	var req models.ExecuteAuctionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, r, http.StatusBadRequest, "INVALID_JSON", "invalid request body")
		return
	}
	req.IdempotencyKey = r.Header.Get("Idempotency-Key")

	auction, replayed, err := h.svc.ExecuteAuction(r.Context(), req)
	if err != nil {
		WriteError(w, r, http.StatusBadRequest, "AUCTION_ERROR", err.Error())
		return
	}
	if replayed {
		w.Header().Set("X-Idempotent-Replay", "true")
		WriteJSON(w, http.StatusOK, auction)
		return
	}
	WriteJSON(w, http.StatusCreated, auction)
}

func (h *AuctionHandler) SubmitBid(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SlotID     string `json:"slot_id"`
		FloorPrice int64  `json:"floor_price_micros"`
		CampaignID string `json:"campaign_id"`
		Amount     int64  `json:"amount_micros"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, r, http.StatusBadRequest, "INVALID_JSON", "invalid request body")
		return
	}
	if req.SlotID == "" {
		req.SlotID = "default-slot"
	}
	auctionReq := models.ExecuteAuctionRequest{
		SlotID:         req.SlotID,
		FloorPrice:     req.FloorPrice,
		Bids:           []models.SubmitBidRequest{{CampaignID: req.CampaignID, Amount: req.Amount}},
		IdempotencyKey: r.Header.Get("Idempotency-Key"),
	}
	auction, replayed, err := h.svc.ExecuteAuction(r.Context(), auctionReq)
	if err != nil {
		WriteError(w, r, http.StatusBadRequest, "BID_ERROR", err.Error())
		return
	}
	if replayed {
		w.Header().Set("X-Idempotent-Replay", "true")
		WriteJSON(w, http.StatusOK, auction)
		return
	}
	WriteJSON(w, http.StatusCreated, auction)
}

func (h *AuctionHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := h.svc.GetAuction(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "auction not found")
		return
	}
	if err != nil {
		WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch auction")
		return
	}
	WriteJSON(w, http.StatusOK, a)
}

func (h *AuctionHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	list, err := h.svc.ListAuctions(r.Context(), limit, offset)
	if err != nil {
		WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list auctions")
		return
	}
	if list == nil {
		list = []models.Auction{}
	}
	WriteJSON(w, http.StatusOK, map[string]any{"auctions": list, "limit": limit, "offset": offset})
}
