package service

import (
	"context"

	"github.com/umarfarooq/pulsebid/internal/models"
	"github.com/umarfarooq/pulsebid/internal/repository"
)

type AnalyticsService struct {
	auctionRepo repository.AuctionRepository
}

func NewAnalyticsService(auctionRepo repository.AuctionRepository) *AnalyticsService {
	return &AnalyticsService{auctionRepo: auctionRepo}
}

func (s *AnalyticsService) GetCampaignAnalytics(ctx context.Context, campaignID string) (*models.CampaignAnalytics, error) {
	return s.auctionRepo.GetCampaignAnalytics(ctx, campaignID)
}

func (s *AnalyticsService) GetOverview(ctx context.Context) (*models.OverviewAnalytics, error) {
	return s.auctionRepo.GetOverviewAnalytics(ctx)
}
