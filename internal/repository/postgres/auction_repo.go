package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/umarfarooq/pulsebid/internal/models"
	"github.com/umarfarooq/pulsebid/internal/repository"
)

// AuctionRepo implements repository.AuctionRepository using PostgreSQL.
type AuctionRepo struct {
	store *Store
}

func NewAuctionRepo(store *Store) *AuctionRepo {
	return &AuctionRepo{store: store}
}

func (r *AuctionRepo) Create(ctx context.Context, a *models.Auction) error {
	query := `
		INSERT INTO auctions (id, slot_id, floor_price_micros, winning_bid_id, winning_campaign_id, winning_amount_micros, bid_count, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.store.Conn(ctx).Exec(ctx, query,
		a.ID, a.SlotID, a.FloorPrice, a.WinningBidID, a.WinningCampaignID, a.WinningAmount, a.BidCount, a.Status, a.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert auction: %w", err)
	}
	return nil
}

func (r *AuctionRepo) GetByID(ctx context.Context, id string) (*models.Auction, error) {
	query := `
		SELECT id, slot_id, floor_price_micros, winning_bid_id, winning_campaign_id, winning_amount_micros, bid_count, status, created_at
		FROM auctions WHERE id = $1`
	var a models.Auction
	err := r.store.Conn(ctx).QueryRow(ctx, query, id).Scan(
		&a.ID, &a.SlotID, &a.FloorPrice, &a.WinningBidID, &a.WinningCampaignID, &a.WinningAmount, &a.BidCount, &a.Status, &a.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get auction: %w", err)
	}
	return &a, nil
}

func (r *AuctionRepo) List(ctx context.Context, limit, offset int) ([]models.Auction, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `
		SELECT id, slot_id, floor_price_micros, winning_bid_id, winning_campaign_id, winning_amount_micros, bid_count, status, created_at
		FROM auctions ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.store.Conn(ctx).Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list auctions: %w", err)
	}
	defer rows.Close()

	var out []models.Auction
	for rows.Next() {
		var a models.Auction
		if err := rows.Scan(&a.ID, &a.SlotID, &a.FloorPrice, &a.WinningBidID, &a.WinningCampaignID, &a.WinningAmount, &a.BidCount, &a.Status, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan auction: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *AuctionRepo) GetCampaignAnalytics(ctx context.Context, campaignID string) (*models.CampaignAnalytics, error) {
	conn := r.store.Conn(ctx)
	var name string
	var totalBudget, remainingBudget int64
	err := conn.QueryRow(ctx,
		`SELECT name, total_budget_micros, remaining_budget_micros FROM campaigns WHERE id = $1`,
		campaignID,
	).Scan(&name, &totalBudget, &remainingBudget)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query campaign for analytics: %w", err)
	}

	var totalBids, wins int64
	var avgBid float64
	err = conn.QueryRow(ctx, `
		SELECT
			COUNT(*)::bigint,
			COUNT(*) FILTER (WHERE status = 'won')::bigint,
			COALESCE(AVG(amount_micros), 0)::float8
		FROM bids
		WHERE campaign_id = $1`, campaignID,
	).Scan(&totalBids, &wins, &avgBid)
	if err != nil {
		return nil, fmt.Errorf("query bid stats: %w", err)
	}

	var winRate float64
	if totalBids > 0 {
		winRate = float64(wins) / float64(totalBids)
	}

	return &models.CampaignAnalytics{
		CampaignID:      campaignID,
		CampaignName:    name,
		TotalBids:       totalBids,
		Wins:            wins,
		WinRate:         winRate,
		TotalSpent:      totalBudget - remainingBudget,
		RemainingBudget: remainingBudget,
		AverageBid:      avgBid,
	}, nil
}

func (r *AuctionRepo) GetOverviewAnalytics(ctx context.Context) (*models.OverviewAnalytics, error) {
	conn := r.store.Conn(ctx)
	var out models.OverviewAnalytics

	err := conn.QueryRow(ctx, `
		SELECT
			COUNT(*)::bigint,
			COUNT(*) FILTER (WHERE status = 'active')::bigint,
			COALESCE(SUM(total_budget_micros - remaining_budget_micros), 0)::bigint
		FROM campaigns`).Scan(&out.TotalCampaigns, &out.ActiveCampaigns, &out.TotalSpendMicros)
	if err != nil {
		return nil, fmt.Errorf("query campaign overview: %w", err)
	}

	err = conn.QueryRow(ctx, `
		SELECT
			COUNT(*)::bigint,
			COUNT(*) FILTER (WHERE status = 'completed')::bigint,
			COALESCE(SUM(bid_count), 0)::bigint,
			COALESCE(AVG(winning_amount_micros) FILTER (WHERE status = 'completed'), 0)::float8
		FROM auctions`).Scan(&out.TotalAuctions, &out.CompletedAuctions, &out.TotalBids, &out.AverageWinningBid)
	if err != nil {
		return nil, fmt.Errorf("query auction overview: %w", err)
	}

	return &out, nil
}
