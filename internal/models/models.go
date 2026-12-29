package models

import "time"

// CampaignStatus represents the lifecycle state of an advertising campaign.
type CampaignStatus string

const (
	CampaignStatusActive    CampaignStatus = "active"
	CampaignStatusPaused    CampaignStatus = "paused"
	CampaignStatusExhausted CampaignStatus = "exhausted"
)

// Campaign represents an advertising campaign with a total and remaining budget.
// Monetary values are stored in integer micro-dollars (1 USD = 1,000,000 micros)
// to guarantee exact arithmetic without floating-point rounding errors.
type Campaign struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	AdvertiserID    string         `json:"advertiser_id"`
	TotalBudget     int64          `json:"total_budget_micros"`
	RemainingBudget int64          `json:"remaining_budget_micros"`
	MaxBid          int64          `json:"max_bid_micros"`
	Status          CampaignStatus `json:"status"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

// CreateCampaignRequest is the payload for creating a new campaign.
type CreateCampaignRequest struct {
	Name         string `json:"name"`
	AdvertiserID string `json:"advertiser_id"`
	TotalBudget  int64  `json:"total_budget_micros"`
	MaxBid       int64  `json:"max_bid_micros"`
}

// UpdateCampaignRequest is the payload for updating an existing campaign.
type UpdateCampaignRequest struct {
	Name        *string         `json:"name,omitempty"`
	TotalBudget *int64          `json:"total_budget_micros,omitempty"`
	MaxBid      *int64          `json:"max_bid_micros,omitempty"`
	Status      *CampaignStatus `json:"status,omitempty"`
}

// BidStatus represents whether a bid was accepted, won, or rejected.
type BidStatus string

const (
	BidStatusAccepted BidStatus = "accepted"
	BidStatusWon      BidStatus = "won"
	BidStatusLost     BidStatus = "lost"
	BidStatusRejected BidStatus = "rejected"
)

// Bid represents a single bid submitted by a campaign for an ad slot.
type Bid struct {
	ID         string    `json:"id"`
	AuctionID  string    `json:"auction_id"`
	CampaignID string    `json:"campaign_id"`
	Amount     int64     `json:"amount_micros"`
	Status     BidStatus `json:"status"`
	Reason     string    `json:"reason,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// SubmitBidRequest is the payload for submitting a standalone bid or participating in an auction.
type SubmitBidRequest struct {
	CampaignID string `json:"campaign_id"`
	Amount     int64  `json:"amount_micros"`
}

// ExecuteAuctionRequest triggers a real-time auction for an ad slot with one or more candidate bids.
type ExecuteAuctionRequest struct {
	SlotID         string             `json:"slot_id"`
	FloorPrice     int64              `json:"floor_price_micros"`
	Bids           []SubmitBidRequest `json:"bids"`
	IdempotencyKey string             `json:"-"` // Populated from Idempotency-Key header
}

// AuctionStatus represents the outcome of an auction.
type AuctionStatus string

const (
	AuctionStatusCompleted AuctionStatus = "completed"
	AuctionStatusNoWinner  AuctionStatus = "no_winner"
)

// Auction represents a completed or no-winner ad auction record.
type Auction struct {
	ID                string        `json:"id"`
	SlotID            string        `json:"slot_id"`
	FloorPrice        int64         `json:"floor_price_micros"`
	WinningBidID      *string       `json:"winning_bid_id,omitempty"`
	WinningCampaignID *string       `json:"winning_campaign_id,omitempty"`
	WinningAmount     int64         `json:"winning_amount_micros"`
	BidCount          int           `json:"bid_count"`
	Status            AuctionStatus `json:"status"`
	Bids              []Bid         `json:"bids,omitempty"`
	CreatedAt         time.Time     `json:"created_at"`
}

// CampaignAnalytics summarizes performance metrics for a single campaign.
type CampaignAnalytics struct {
	CampaignID      string  `json:"campaign_id"`
	CampaignName    string  `json:"campaign_name"`
	TotalBids       int64   `json:"total_bids"`
	Wins            int64   `json:"wins"`
	WinRate         float64 `json:"win_rate"`
	TotalSpent      int64   `json:"total_spent_micros"`
	RemainingBudget int64   `json:"remaining_budget_micros"`
	AverageBid      float64 `json:"average_bid_micros"`
}

// OverviewAnalytics summarizes system-wide auction and budget metrics.
type OverviewAnalytics struct {
	TotalCampaigns    int64   `json:"total_campaigns"`
	ActiveCampaigns   int64   `json:"active_campaigns"`
	TotalAuctions     int64   `json:"total_auctions"`
	CompletedAuctions int64   `json:"completed_auctions"`
	TotalBids         int64   `json:"total_bids"`
	TotalSpendMicros  int64   `json:"total_spend_micros"`
	AverageWinningBid float64 `json:"average_winning_bid_micros"`
}

// APIError is the structured error response returned by all API endpoints.
type APIError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

// ErrorResponse wraps APIError for consistent JSON serialization.
type ErrorResponse struct {
	Error APIError `json:"error"`
}
