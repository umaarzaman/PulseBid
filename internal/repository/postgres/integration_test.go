package postgres_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/umarfarooq/pulsebid/internal/cache"
	"github.com/umarfarooq/pulsebid/internal/config"
	"github.com/umarfarooq/pulsebid/internal/models"
	"github.com/umarfarooq/pulsebid/internal/repository/postgres"
)

func TestPostgresCampaignAndBudgetIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("skipping PostgreSQL integration test: TEST_DATABASE_URL not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg := &config.Config{
		DatabaseURL:       dsn,
		DBMaxOpenConns:    5,
		DBMaxIdleConns:    2,
		DBConnMaxLifetime: time.Minute,
	}
	store, err := postgres.NewStore(ctx, cfg)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	defer store.Close()

	if err := store.RunMigrations(ctx, "../../../migrations"); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	repo := postgres.NewCampaignRepo(store)
	now := time.Now().UTC()
	c := &models.Campaign{
		ID:              "cmp_int_" + uuid.NewString(),
		Name:            "Integration Test Campaign",
		AdvertiserID:    "adv_int",
		TotalBudget:     1_000_000,
		RemainingBudget: 1_000_000,
		MaxBid:          500_000,
		Status:          models.CampaignStatusActive,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := repo.Create(ctx, c); err != nil {
		t.Fatalf("create campaign: %v", err)
	}
	defer func() { _ = repo.Delete(ctx, c.ID) }()

	err = store.WithTx(ctx, func(txCtx context.Context) error {
		updated, err := repo.DeductBudget(txCtx, c.ID, 400_000)
		if err != nil {
			return err
		}
		if updated.RemainingBudget != 600_000 {
			t.Fatalf("expected 600000 remaining, got %d", updated.RemainingBudget)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("tx deduct budget: %v", err)
	}
}

func TestRedisIntegration(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("skipping Redis integration test: TEST_REDIS_ADDR not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := cache.NewClient(ctx, &config.Config{
		RedisEnabled: true,
		RedisAddr:    addr,
	})
	if err != nil {
		t.Fatalf("connect redis: %v", err)
	}
	defer func() { _ = client.Close() }()

	if err := client.Ping(ctx); err != nil {
		t.Fatalf("redis ping: %v", err)
	}
}
