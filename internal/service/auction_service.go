package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/umarfarooq/pulsebid/internal/cache"
	"github.com/umarfarooq/pulsebid/internal/events"
	"github.com/umarfarooq/pulsebid/internal/metrics"
	"github.com/umarfarooq/pulsebid/internal/models"
	"github.com/umarfarooq/pulsebid/internal/repository"
)

type AuctionService struct {
	txManager       repository.TxManager
	campaignRepo    repository.CampaignRepository
	bidRepo         repository.BidRepository
	auctionRepo     repository.AuctionRepository
	idempotencyRepo repository.IdempotencyRepository
	cache           *cache.Client
	publisher       events.Publisher
	metrics         *metrics.Metrics
	logger          *slog.Logger
}

func NewAuctionService(
	txManager repository.TxManager,
	campaignRepo repository.CampaignRepository,
	bidRepo repository.BidRepository,
	auctionRepo repository.AuctionRepository,
	idempotencyRepo repository.IdempotencyRepository,
	cacheClient *cache.Client,
	publisher events.Publisher,
	m *metrics.Metrics,
	logger *slog.Logger,
) *AuctionService {
	return &AuctionService{
		txManager:       txManager,
		campaignRepo:    campaignRepo,
		bidRepo:         bidRepo,
		auctionRepo:     auctionRepo,
		idempotencyRepo: idempotencyRepo,
		cache:           cacheClient,
		publisher:       publisher,
		metrics:         m,
		logger:          logger,
	}
}

// ExecuteAuction validates all candidate bids, selects the highest valid bid with deterministic
// tie-breaking (highest amount, then lowest campaign_id), atomically deducts the winning
// campaign's budget inside a database transaction, and persists the auction & bids.
func (s *AuctionService) ExecuteAuction(ctx context.Context, req models.ExecuteAuctionRequest) (*models.Auction, bool, error) {
	start := time.Now()
	defer func() {
		if s.metrics != nil {
			s.metrics.AuctionDuration.Observe(time.Since(start).Seconds())
		}
	}()

	if strings.TrimSpace(req.SlotID) == "" {
		return nil, false, errors.New("slot_id is required")
	}
	if req.FloorPrice < 0 {
		return nil, false, errors.New("floor_price_micros cannot be negative")
	}
	if len(req.Bids) == 0 {
		return nil, false, errors.New("at least one bid is required")
	}

	// Idempotency check
	if req.IdempotencyKey != "" && s.idempotencyRepo != nil {
		if existing, err := s.idempotencyRepo.Get(ctx, req.IdempotencyKey); err == nil && existing != nil {
			var cached models.Auction
			if unmarshalErr := json.Unmarshal(existing.ResponseBody, &cached); unmarshalErr == nil {
				return &cached, true, nil
			}
		}
	}

	now := time.Now().UTC()
	auctionID := "auc_" + uuid.NewString()

	var result *models.Auction
	err := s.txManager.WithTx(ctx, func(txCtx context.Context) error {
		bids := make([]models.Bid, 0, len(req.Bids))
		validIndices := make([]int, 0, len(req.Bids))

		for _, bReq := range req.Bids {
			b := models.Bid{
				ID:         "bid_" + uuid.NewString(),
				AuctionID:  auctionID,
				CampaignID: strings.TrimSpace(bReq.CampaignID),
				Amount:     bReq.Amount,
				CreatedAt:  now,
			}

			if b.CampaignID == "" || b.Amount <= 0 {
				b.Status = models.BidStatusRejected
				b.Reason = "invalid campaign_id or non-positive amount"
				bids = append(bids, b)
				continue
			}
			if b.Amount < req.FloorPrice {
				b.Status = models.BidStatusRejected
				b.Reason = "below floor price"
				bids = append(bids, b)
				continue
			}

			camp, err := s.campaignRepo.GetByID(txCtx, b.CampaignID)
			if err != nil {
				b.Status = models.BidStatusRejected
				b.Reason = "campaign not found"
				bids = append(bids, b)
				continue
			}
			if camp.Status != models.CampaignStatusActive {
				b.Status = models.BidStatusRejected
				b.Reason = "campaign is not active"
				bids = append(bids, b)
				continue
			}
			if b.Amount > camp.MaxBid {
				b.Status = models.BidStatusRejected
				b.Reason = "exceeds campaign max_bid_micros"
				bids = append(bids, b)
				continue
			}
			if b.Amount > camp.RemainingBudget {
				b.Status = models.BidStatusRejected
				b.Reason = "insufficient campaign remaining budget"
				bids = append(bids, b)
				continue
			}

			b.Status = models.BidStatusAccepted
			bids = append(bids, b)
			validIndices = append(validIndices, len(bids)-1)
		}

		// Deterministic tie-breaking: highest amount first, then lexicographically smallest CampaignID.
		sort.SliceStable(validIndices, func(i, j int) bool {
			bi := bids[validIndices[i]]
			bj := bids[validIndices[j]]
			if bi.Amount != bj.Amount {
				return bi.Amount > bj.Amount
			}
			return bi.CampaignID < bj.CampaignID
		})

		auction := &models.Auction{
			ID:         auctionID,
			SlotID:     strings.TrimSpace(req.SlotID),
			FloorPrice: req.FloorPrice,
			BidCount:   len(bids),
			Status:     models.AuctionStatusNoWinner,
			CreatedAt:  now,
		}

		// Try to deduct budget for the highest-ranked valid bid; if a concurrent transaction
		// exhausted it between read and FOR UPDATE, fall through to the next valid candidate.
		winnerIdx := -1
		for _, idx := range validIndices {
			candidate := &bids[idx]
			if _, err := s.campaignRepo.DeductBudget(txCtx, candidate.CampaignID, candidate.Amount); err != nil {
				if errors.Is(err, repository.ErrInsufficientBudget) || errors.Is(err, repository.ErrCampaignInactive) {
					candidate.Status = models.BidStatusRejected
					candidate.Reason = err.Error()
					continue
				}
				return err
			}
			candidate.Status = models.BidStatusWon
			winnerIdx = idx
			auction.Status = models.AuctionStatusCompleted
			auction.WinningBidID = &candidate.ID
			auction.WinningCampaignID = &candidate.CampaignID
			auction.WinningAmount = candidate.Amount
			break
		}

		for i := range bids {
			if i != winnerIdx && bids[i].Status == models.BidStatusAccepted {
				bids[i].Status = models.BidStatusLost
			}
		}

		if err := s.auctionRepo.Create(txCtx, auction); err != nil {
			return err
		}
		if err := s.bidRepo.CreateBatch(txCtx, bids); err != nil {
			return err
		}

		auction.Bids = bids
		result = auction

		if req.IdempotencyKey != "" && s.idempotencyRepo != nil {
			body, marshalErr := json.Marshal(auction)
			if marshalErr == nil {
				_ = s.idempotencyRepo.Save(txCtx, &repository.IdempotencyRecord{
					Key:          req.IdempotencyKey,
					ResponseCode: http.StatusCreated,
					ResponseBody: body,
				})
			}
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}

	// Invalidate winner campaign cache so reads reflect updated remaining budget.
	if result.WinningCampaignID != nil && s.cache != nil {
		_ = s.cache.InvalidateCampaign(ctx, *result.WinningCampaignID)
	}

	// Update Prometheus metrics
	if s.metrics != nil {
		s.metrics.AuctionsTotal.WithLabelValues(string(result.Status)).Inc()
		for _, b := range result.Bids {
			s.metrics.BidsTotal.WithLabelValues(string(b.Status)).Inc()
		}
		if result.WinningAmount > 0 {
			s.metrics.BudgetDeductedTotal.Add(float64(result.WinningAmount))
		}
	}

	// Publish to Kafka asynchronously (do not fail an already-committed auction on broker error)
	if s.publisher != nil {
		if pubErr := s.publisher.PublishAuction(ctx, result); pubErr != nil && s.logger != nil {
			s.logger.Warn("failed to publish auction event to kafka", "auction_id", result.ID, "error", pubErr)
		}
	}

	return result, false, nil
}

func (s *AuctionService) GetAuction(ctx context.Context, id string) (*models.Auction, error) {
	a, err := s.auctionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	bids, err := s.bidRepo.ListByAuctionID(ctx, id)
	if err == nil {
		a.Bids = bids
	}
	return a, nil
}

func (s *AuctionService) ListAuctions(ctx context.Context, limit, offset int) ([]models.Auction, error) {
	return s.auctionRepo.List(ctx, limit, offset)
}

func (s *AuctionService) ListBidsByCampaign(ctx context.Context, campaignID string, limit, offset int) ([]models.Bid, error) {
	return s.bidRepo.ListByCampaignID(ctx, campaignID, limit, offset)
}
