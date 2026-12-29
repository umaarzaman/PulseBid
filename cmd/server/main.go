package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/umarfarooq/pulsebid/internal/cache"
	"github.com/umarfarooq/pulsebid/internal/config"
	"github.com/umarfarooq/pulsebid/internal/events"
	"github.com/umarfarooq/pulsebid/internal/handler"
	"github.com/umarfarooq/pulsebid/internal/metrics"
	"github.com/umarfarooq/pulsebid/internal/repository/postgres"
	"github.com/umarfarooq/pulsebid/internal/server"
	"github.com/umarfarooq/pulsebid/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := postgres.NewStore(ctx, cfg)
	if err != nil {
		logger.Error("failed to connect to PostgreSQL", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	if err := store.RunMigrations(ctx, "migrations"); err != nil {
		logger.Error("failed to run database migrations", "error", err)
		os.Exit(1)
	}

	redisClient, err := cache.NewClient(ctx, cfg)
	if err != nil {
		logger.Warn("redis unavailable, continuing without cache", "error", err)
		redisClient = &cache.Client{}
	}
	defer func() { _ = redisClient.Close() }()

	publisher := events.NewPublisher(cfg, logger)
	defer func() { _ = publisher.Close() }()

	if consumer := events.NewAnalyticsConsumer(cfg, logger); consumer != nil {
		go consumer.Run(ctx)
		defer func() { _ = consumer.Close() }()
	}

	m := metrics.New()

	campaignRepo := postgres.NewCampaignRepo(store)
	bidRepo := postgres.NewBidRepo(store)
	auctionRepo := postgres.NewAuctionRepo(store)
	idempotencyRepo := postgres.NewIdempotencyRepo(store)

	authSvc := service.NewAuthService(cfg)
	campaignSvc := service.NewCampaignService(campaignRepo, redisClient)
	auctionSvc := service.NewAuctionService(store, campaignRepo, bidRepo, auctionRepo, idempotencyRepo, redisClient, publisher, m, logger)
	analyticsSvc := service.NewAnalyticsService(auctionRepo)

	router := server.NewRouter(cfg, server.Handlers{
		Health:    handler.NewHealthHandler(store, redisClient, cfg.KafkaEnabled),
		Auth:      handler.NewAuthHandler(authSvc),
		Campaign:  handler.NewCampaignHandler(campaignSvc),
		Auction:   handler.NewAuctionHandler(auctionSvc),
		Analytics: handler.NewAnalyticsHandler(analyticsSvc),
	}, authSvc, redisClient, m, logger)

	srv := &http.Server{
		Addr:              cfg.Address(),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("pulsebid server listening", "addr", cfg.Address(), "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down pulsebid server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown error", "error", err)
	}
}
