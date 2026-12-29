package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/umarfarooq/pulsebid/internal/models"
	"github.com/umarfarooq/pulsebid/internal/repository"
)

// CampaignRepo implements repository.CampaignRepository using PostgreSQL.
type CampaignRepo struct {
	store *Store
}

func NewCampaignRepo(store *Store) *CampaignRepo {
	return &CampaignRepo{store: store}
}

func (r *CampaignRepo) Create(ctx context.Context, c *models.Campaign) error {
	query := `
		INSERT INTO campaigns (id, name, advertiser_id, total_budget_micros, remaining_budget_micros, max_bid_micros, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.store.Conn(ctx).Exec(ctx, query,
		c.ID, c.Name, c.AdvertiserID, c.TotalBudget, c.RemainingBudget, c.MaxBid, c.Status, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert campaign: %w", err)
	}
	return nil
}

func (r *CampaignRepo) GetByID(ctx context.Context, id string) (*models.Campaign, error) {
	query := `
		SELECT id, name, advertiser_id, total_budget_micros, remaining_budget_micros, max_bid_micros, status, created_at, updated_at
		FROM campaigns WHERE id = $1`
	var c models.Campaign
	err := r.store.Conn(ctx).QueryRow(ctx, query, id).Scan(
		&c.ID, &c.Name, &c.AdvertiserID, &c.TotalBudget, &c.RemainingBudget, &c.MaxBid, &c.Status, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get campaign: %w", err)
	}
	return &c, nil
}

func (r *CampaignRepo) List(ctx context.Context, limit, offset int) ([]models.Campaign, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `
		SELECT id, name, advertiser_id, total_budget_micros, remaining_budget_micros, max_bid_micros, status, created_at, updated_at
		FROM campaigns
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`
	rows, err := r.store.Conn(ctx).Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list campaigns: %w", err)
	}
	defer rows.Close()

	var out []models.Campaign
	for rows.Next() {
		var c models.Campaign
		if err := rows.Scan(&c.ID, &c.Name, &c.AdvertiserID, &c.TotalBudget, &c.RemainingBudget, &c.MaxBid, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan campaign: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *CampaignRepo) Update(ctx context.Context, c *models.Campaign) error {
	c.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE campaigns
		SET name = $2, total_budget_micros = $3, remaining_budget_micros = $4, max_bid_micros = $5, status = $6, updated_at = $7
		WHERE id = $1`
	tag, err := r.store.Conn(ctx).Exec(ctx, query,
		c.ID, c.Name, c.TotalBudget, c.RemainingBudget, c.MaxBid, c.Status, c.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update campaign: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *CampaignRepo) Delete(ctx context.Context, id string) error {
	tag, err := r.store.Conn(ctx).Exec(ctx, `DELETE FROM campaigns WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete campaign: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// DeductBudget locks the campaign row with FOR UPDATE, validates active status and sufficient budget,
// and atomically deducts amountMicros. Must be called inside a transaction.
func (r *CampaignRepo) DeductBudget(ctx context.Context, campaignID string, amountMicros int64) (*models.Campaign, error) {
	conn := r.store.Conn(ctx)
	var c models.Campaign
	lockQuery := `
		SELECT id, name, advertiser_id, total_budget_micros, remaining_budget_micros, max_bid_micros, status, created_at, updated_at
		FROM campaigns
		WHERE id = $1
		FOR UPDATE`
	err := conn.QueryRow(ctx, lockQuery, campaignID).Scan(
		&c.ID, &c.Name, &c.AdvertiserID, &c.TotalBudget, &c.RemainingBudget, &c.MaxBid, &c.Status, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock campaign: %w", err)
	}

	if c.Status != models.CampaignStatusActive {
		return nil, repository.ErrCampaignInactive
	}
	if c.RemainingBudget < amountMicros {
		return nil, repository.ErrInsufficientBudget
	}

	c.RemainingBudget -= amountMicros
	if c.RemainingBudget == 0 {
		c.Status = models.CampaignStatusExhausted
	}
	c.UpdatedAt = time.Now().UTC()

	updateQuery := `
		UPDATE campaigns
		SET remaining_budget_micros = $2, status = $3, updated_at = $4
		WHERE id = $1`
	if _, err := conn.Exec(ctx, updateQuery, c.ID, c.RemainingBudget, c.Status, c.UpdatedAt); err != nil {
		return nil, fmt.Errorf("deduct campaign budget: %w", err)
	}
	return &c, nil
}
