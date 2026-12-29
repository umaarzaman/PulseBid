package postgres

import (
	"context"
	"fmt"

	"github.com/umarfarooq/pulsebid/internal/models"
)

// BidRepo implements repository.BidRepository using PostgreSQL.
type BidRepo struct {
	store *Store
}

func NewBidRepo(store *Store) *BidRepo {
	return &BidRepo{store: store}
}

func (r *BidRepo) CreateBatch(ctx context.Context, bids []models.Bid) error {
	if len(bids) == 0 {
		return nil
	}
	conn := r.store.Conn(ctx)
	query := `
		INSERT INTO bids (id, auction_id, campaign_id, amount_micros, status, reason, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	for _, b := range bids {
		if _, err := conn.Exec(ctx, query, b.ID, b.AuctionID, b.CampaignID, b.Amount, b.Status, b.Reason, b.CreatedAt); err != nil {
			return fmt.Errorf("insert bid %s: %w", b.ID, err)
		}
	}
	return nil
}

func (r *BidRepo) ListByAuctionID(ctx context.Context, auctionID string) ([]models.Bid, error) {
	query := `
		SELECT id, auction_id, campaign_id, amount_micros, status, reason, created_at
		FROM bids WHERE auction_id = $1 ORDER BY amount_micros DESC, campaign_id ASC`
	rows, err := r.store.Conn(ctx).Query(ctx, query, auctionID)
	if err != nil {
		return nil, fmt.Errorf("list bids by auction: %w", err)
	}
	defer rows.Close()

	var out []models.Bid
	for rows.Next() {
		var b models.Bid
		if err := rows.Scan(&b.ID, &b.AuctionID, &b.CampaignID, &b.Amount, &b.Status, &b.Reason, &b.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan bid: %w", err)
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *BidRepo) ListByCampaignID(ctx context.Context, campaignID string, limit, offset int) ([]models.Bid, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `
		SELECT id, auction_id, campaign_id, amount_micros, status, reason, created_at
		FROM bids WHERE campaign_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.store.Conn(ctx).Query(ctx, query, campaignID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list bids by campaign: %w", err)
	}
	defer rows.Close()

	var out []models.Bid
	for rows.Next() {
		var b models.Bid
		if err := rows.Scan(&b.ID, &b.AuctionID, &b.CampaignID, &b.Amount, &b.Status, &b.Reason, &b.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan bid: %w", err)
		}
		out = append(out, b)
	}
	return out, rows.Err()
}
