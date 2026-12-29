package service_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/umarfarooq/pulsebid/internal/events"
	"github.com/umarfarooq/pulsebid/internal/models"
	"github.com/umarfarooq/pulsebid/internal/repository"
	"github.com/umarfarooq/pulsebid/internal/service"
)

// --- Thread-safe test doubles for unit & concurrency testing ---

type memTxManager struct {
	mu sync.Mutex
}

func (m *memTxManager) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return fn(ctx)
}

type memCampaignRepo struct {
	mu        sync.RWMutex
	campaigns map[string]*models.Campaign
}

func newMemCampaignRepo() *memCampaignRepo {
	return &memCampaignRepo{campaigns: make(map[string]*models.Campaign)}
}

func (r *memCampaignRepo) Create(_ context.Context, c *models.Campaign) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *c
	r.campaigns[c.ID] = &cp
	return nil
}

func (r *memCampaignRepo) GetByID(_ context.Context, id string) (*models.Campaign, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.campaigns[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *c
	return &cp, nil
}

func (r *memCampaignRepo) List(_ context.Context, limit, offset int) ([]models.Campaign, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.Campaign, 0, len(r.campaigns))
	for _, c := range r.campaigns {
		out = append(out, *c)
	}
	return out, nil
}

func (r *memCampaignRepo) Update(_ context.Context, c *models.Campaign) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.campaigns[c.ID]; !ok {
		return repository.ErrNotFound
	}
	cp := *c
	r.campaigns[c.ID] = &cp
	return nil
}

func (r *memCampaignRepo) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.campaigns, id)
	return nil
}

func (r *memCampaignRepo) DeductBudget(_ context.Context, campaignID string, amountMicros int64) (*models.Campaign, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.campaigns[campaignID]
	if !ok {
		return nil, repository.ErrNotFound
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
	cp := *c
	return &cp, nil
}

type memBidRepo struct {
	mu   sync.Mutex
	bids []models.Bid
}

func (r *memBidRepo) CreateBatch(_ context.Context, bids []models.Bid) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bids = append(r.bids, bids...)
	return nil
}

func (r *memBidRepo) ListByAuctionID(_ context.Context, auctionID string) ([]models.Bid, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []models.Bid
	for _, b := range r.bids {
		if b.AuctionID == auctionID {
			out = append(out, b)
		}
	}
	return out, nil
}

func (r *memBidRepo) ListByCampaignID(_ context.Context, campaignID string, _, _ int) ([]models.Bid, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []models.Bid
	for _, b := range r.bids {
		if b.CampaignID == campaignID {
			out = append(out, b)
		}
	}
	return out, nil
}

type memAuctionRepo struct {
	mu       sync.Mutex
	auctions map[string]*models.Auction
	failNext bool
}

func newMemAuctionRepo() *memAuctionRepo {
	return &memAuctionRepo{auctions: make(map[string]*models.Auction)}
}

func (r *memAuctionRepo) Create(_ context.Context, a *models.Auction) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failNext {
		r.failNext = false
		return errors.New("simulated db failure")
	}
	cp := *a
	r.auctions[a.ID] = &cp
	return nil
}

func (r *memAuctionRepo) GetByID(_ context.Context, id string) (*models.Auction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.auctions[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *a
	return &cp, nil
}

func (r *memAuctionRepo) List(_ context.Context, _, _ int) ([]models.Auction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]models.Auction, 0, len(r.auctions))
	for _, a := range r.auctions {
		out = append(out, *a)
	}
	return out, nil
}

func (r *memAuctionRepo) GetCampaignAnalytics(_ context.Context, _ string) (*models.CampaignAnalytics, error) {
	return &models.CampaignAnalytics{}, nil
}

func (r *memAuctionRepo) GetOverviewAnalytics(_ context.Context) (*models.OverviewAnalytics, error) {
	return &models.OverviewAnalytics{}, nil
}

type memIdempotencyRepo struct {
	mu   sync.Mutex
	keys map[string]*repository.IdempotencyRecord
}

func newMemIdempotencyRepo() *memIdempotencyRepo {
	return &memIdempotencyRepo{keys: make(map[string]*repository.IdempotencyRecord)}
}

func (r *memIdempotencyRepo) Get(_ context.Context, key string) (*repository.IdempotencyRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.keys[key]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return rec, nil
}

func (r *memIdempotencyRepo) Save(_ context.Context, rec *repository.IdempotencyRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.keys[rec.Key] = rec
	return nil
}

func setupAuctionTest() (*service.AuctionService, *memCampaignRepo, *memAuctionRepo) {
	campRepo := newMemCampaignRepo()
	bidRepo := &memBidRepo{}
	aucRepo := newMemAuctionRepo()
	idemRepo := newMemIdempotencyRepo()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := service.NewAuctionService(&memTxManager{}, campRepo, bidRepo, aucRepo, idemRepo, nil, &events.NoopPublisher{}, nil, logger)
	return svc, campRepo, aucRepo
}

func TestHighestValidBidAndDeterministicTieBreak(t *testing.T) {
	svc, campRepo, _ := setupAuctionTest()
	ctx := context.Background()
	now := time.Now().UTC()

	_ = campRepo.Create(ctx, &models.Campaign{
		ID: "cmp_b", Name: "B", AdvertiserID: "adv1", TotalBudget: 10_000_000, RemainingBudget: 10_000_000, MaxBid: 5_000_000, Status: models.CampaignStatusActive, CreatedAt: now, UpdatedAt: now,
	})
	_ = campRepo.Create(ctx, &models.Campaign{
		ID: "cmp_a", Name: "A", AdvertiserID: "adv2", TotalBudget: 10_000_000, RemainingBudget: 10_000_000, MaxBid: 5_000_000, Status: models.CampaignStatusActive, CreatedAt: now, UpdatedAt: now,
	})

	// Both bid 2_000_000; deterministic tie-break must pick cmp_a (lexicographically smaller).
	res, replayed, err := svc.ExecuteAuction(ctx, models.ExecuteAuctionRequest{
		SlotID:     "header-banner",
		FloorPrice: 1_000_000,
		Bids: []models.SubmitBidRequest{
			{CampaignID: "cmp_b", Amount: 2_000_000},
			{CampaignID: "cmp_a", Amount: 2_000_000},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if replayed {
		t.Fatal("expected replayed=false")
	}
	if res.Status != models.AuctionStatusCompleted {
		t.Fatalf("expected completed, got %s", res.Status)
	}
	if res.WinningCampaignID == nil || *res.WinningCampaignID != "cmp_a" {
		t.Fatalf("expected cmp_a to win tie-break, got %v", res.WinningCampaignID)
	}

	// Verify budget deducted only from winner
	campA, _ := campRepo.GetByID(ctx, "cmp_a")
	campB, _ := campRepo.GetByID(ctx, "cmp_b")
	if campA.RemainingBudget != 8_000_000 {
		t.Fatalf("expected cmp_a remaining 8000000, got %d", campA.RemainingBudget)
	}
	if campB.RemainingBudget != 10_000_000 {
		t.Fatalf("expected cmp_b remaining 10000000, got %d", campB.RemainingBudget)
	}
}

func TestIdempotencyProtection(t *testing.T) {
	svc, campRepo, _ := setupAuctionTest()
	ctx := context.Background()
	now := time.Now().UTC()

	_ = campRepo.Create(ctx, &models.Campaign{
		ID: "cmp_1", Name: "C1", AdvertiserID: "adv1", TotalBudget: 5_000_000, RemainingBudget: 5_000_000, MaxBid: 5_000_000, Status: models.CampaignStatusActive, CreatedAt: now, UpdatedAt: now,
	})

	req := models.ExecuteAuctionRequest{
		SlotID:         "sidebar",
		FloorPrice:     500_000,
		Bids:           []models.SubmitBidRequest{{CampaignID: "cmp_1", Amount: 1_000_000}},
		IdempotencyKey: "idem-key-123",
	}

	first, replayed1, err := svc.ExecuteAuction(ctx, req)
	if err != nil || replayed1 {
		t.Fatalf("first call failed: err=%v replayed=%v", err, replayed1)
	}

	second, replayed2, err := svc.ExecuteAuction(ctx, req)
	if err != nil || !replayed2 {
		t.Fatalf("expected idempotent replay, err=%v replayed=%v", err, replayed2)
	}
	if first.ID != second.ID {
		t.Fatalf("expected same auction ID %s, got %s", first.ID, second.ID)
	}

	camp, _ := campRepo.GetByID(ctx, "cmp_1")
	if camp.RemainingBudget != 4_000_000 {
		t.Fatalf("budget deducted twice! remaining=%d", camp.RemainingBudget)
	}
}

func TestConcurrentAuctionsNeverOverspendBudget(t *testing.T) {
	svc, campRepo, _ := setupAuctionTest()
	ctx := context.Background()
	now := time.Now().UTC()

	// Budget allows exactly 3 wins of 1_000_000 each
	_ = campRepo.Create(ctx, &models.Campaign{
		ID: "cmp_conc", Name: "Concurrent", AdvertiserID: "adv1", TotalBudget: 3_000_000, RemainingBudget: 3_000_000, MaxBid: 1_000_000, Status: models.CampaignStatusActive, CreatedAt: now, UpdatedAt: now,
	})

	const workers = 10
	var wg sync.WaitGroup
	wg.Add(workers)
	wins := 0
	var mu sync.Mutex

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			res, _, err := svc.ExecuteAuction(ctx, models.ExecuteAuctionRequest{
				SlotID:     "slot-1",
				FloorPrice: 500_000,
				Bids:       []models.SubmitBidRequest{{CampaignID: "cmp_conc", Amount: 1_000_000}},
			})
			if err == nil && res.Status == models.AuctionStatusCompleted {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if wins != 3 {
		t.Fatalf("expected exactly 3 wins, got %d", wins)
	}
	camp, _ := campRepo.GetByID(ctx, "cmp_conc")
	if camp.RemainingBudget != 0 || camp.Status != models.CampaignStatusExhausted {
		t.Fatalf("expected remaining=0 and exhausted, got remaining=%d status=%s", camp.RemainingBudget, camp.Status)
	}
}
