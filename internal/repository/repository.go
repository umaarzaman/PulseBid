package repository

import (
	"context"
	"errors"

	"github.com/umarfarooq/pulsebid/internal/models"
)

var (
	ErrNotFound           = errors.New("resource not found")
	ErrInsufficientBudget = errors.New("insufficient campaign budget")
	ErrCampaignInactive   = errors.New("campaign is not active")
	ErrDuplicateKey       = errors.New("duplicate idempotency key")
)

// TxManager abstracts database transactions so services can execute atomic operations
// without coupling to a specific SQL driver.
type TxManager interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// CampaignRepository defines persistence operations for advertising campaigns.
type CampaignRepository interface {
	Create(ctx context.Context, c *models.Campaign) error
	GetByID(ctx context.Context, id string) (*models.Campaign, error)
	List(ctx context.Context, limit, offset int) ([]models.Campaign, error)
	Update(ctx context.Context, c *models.Campaign) error
	Delete(ctx context.Context, id string) error
	// DeductBudget atomically locks the campaign row, verifies active status & sufficient
	// remaining budget, deducts amountMicros, and marks status='exhausted' if remaining reaches 0.
	DeductBudget(ctx context.Context, campaignID string, amountMicros int64) (*models.Campaign, error)
}

// BidRepository defines persistence operations for bids.
type BidRepository interface {
	CreateBatch(ctx context.Context, bids []models.Bid) error
	ListByAuctionID(ctx context.Context, auctionID string) ([]models.Bid, error)
	ListByCampaignID(ctx context.Context, campaignID string, limit, offset int) ([]models.Bid, error)
}

// AuctionRepository defines persistence operations for auctions and analytics.
type AuctionRepository interface {
	Create(ctx context.Context, a *models.Auction) error
	GetByID(ctx context.Context, id string) (*models.Auction, error)
	List(ctx context.Context, limit, offset int) ([]models.Auction, error)
	GetCampaignAnalytics(ctx context.Context, campaignID string) (*models.CampaignAnalytics, error)
	GetOverviewAnalytics(ctx context.Context) (*models.OverviewAnalytics, error)
}

// IdempotencyRecord stores a cached HTTP response for an idempotency key.
type IdempotencyRecord struct {
	Key          string
	ResponseCode int
	ResponseBody []byte
}

// IdempotencyRepository defines persistence for idempotency keys.
type IdempotencyRepository interface {
	Get(ctx context.Context, key string) (*IdempotencyRecord, error)
	Save(ctx context.Context, rec *IdempotencyRecord) error
}
