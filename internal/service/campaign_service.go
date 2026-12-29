package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/umarfarooq/pulsebid/internal/cache"
	"github.com/umarfarooq/pulsebid/internal/models"
	"github.com/umarfarooq/pulsebid/internal/repository"
)

var ErrValidation = errors.New("validation error")

type CampaignService struct {
	repo  repository.CampaignRepository
	cache *cache.Client
}

func NewCampaignService(repo repository.CampaignRepository, cacheClient *cache.Client) *CampaignService {
	return &CampaignService{repo: repo, cache: cacheClient}
}

func (s *CampaignService) Create(ctx context.Context, req models.CreateCampaignRequest) (*models.Campaign, error) {
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("campaign name is required")
	}
	if strings.TrimSpace(req.AdvertiserID) == "" {
		return nil, errors.New("advertiser_id is required")
	}
	if req.TotalBudget <= 0 {
		return nil, errors.New("total_budget_micros must be greater than 0")
	}
	if req.MaxBid <= 0 {
		return nil, errors.New("max_bid_micros must be greater than 0")
	}
	if req.MaxBid > req.TotalBudget {
		return nil, errors.New("max_bid_micros cannot exceed total_budget_micros")
	}

	now := time.Now().UTC()
	c := &models.Campaign{
		ID:              "cmp_" + uuid.NewString(),
		Name:            strings.TrimSpace(req.Name),
		AdvertiserID:    strings.TrimSpace(req.AdvertiserID),
		TotalBudget:     req.TotalBudget,
		RemainingBudget: req.TotalBudget,
		MaxBid:          req.MaxBid,
		Status:          models.CampaignStatusActive,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	_ = s.cache.SetCampaign(ctx, c, 30*time.Second)
	return c, nil
}

func (s *CampaignService) GetByID(ctx context.Context, id string) (*models.Campaign, error) {
	if cached, err := s.cache.GetCampaign(ctx, id); err == nil && cached != nil {
		return cached, nil
	}
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	_ = s.cache.SetCampaign(ctx, c, 30*time.Second)
	return c, nil
}

func (s *CampaignService) List(ctx context.Context, limit, offset int) ([]models.Campaign, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *CampaignService) Update(ctx context.Context, id string, req models.UpdateCampaignRequest) (*models.Campaign, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			return nil, errors.New("campaign name cannot be empty")
		}
		c.Name = trimmed
	}
	if req.TotalBudget != nil {
		spent := c.TotalBudget - c.RemainingBudget
		if *req.TotalBudget < spent {
			return nil, errors.New("total_budget_micros cannot be less than already spent budget")
		}
		c.TotalBudget = *req.TotalBudget
		c.RemainingBudget = *req.TotalBudget - spent
		if c.RemainingBudget > 0 && c.Status == models.CampaignStatusExhausted {
			c.Status = models.CampaignStatusActive
		}
	}
	if req.MaxBid != nil {
		if *req.MaxBid <= 0 {
			return nil, errors.New("max_bid_micros must be greater than 0")
		}
		c.MaxBid = *req.MaxBid
	}
	if req.Status != nil {
		c.Status = *req.Status
	}
	if err := s.repo.Update(ctx, c); err != nil {
		return nil, err
	}
	_ = s.cache.InvalidateCampaign(ctx, id)
	return c, nil
}

func (s *CampaignService) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	_ = s.cache.InvalidateCampaign(ctx, id)
	return nil
}
