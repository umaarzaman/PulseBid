package server

import (
	"log/slog"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/umarfarooq/pulsebid/internal/cache"
	"github.com/umarfarooq/pulsebid/internal/config"
	"github.com/umarfarooq/pulsebid/internal/handler"
	"github.com/umarfarooq/pulsebid/internal/metrics"
	"github.com/umarfarooq/pulsebid/internal/middleware"
	"github.com/umarfarooq/pulsebid/internal/service"
)

type Handlers struct {
	Health    *handler.HealthHandler
	Auth      *handler.AuthHandler
	Campaign  *handler.CampaignHandler
	Auction   *handler.AuctionHandler
	Analytics *handler.AnalyticsHandler
}

// NewRouter builds the versioned REST API router with middleware.
func NewRouter(
	cfg *config.Config,
	h Handlers,
	authSvc *service.AuthService,
	redisClient *cache.Client,
	m *metrics.Metrics,
	logger *slog.Logger,
) http.Handler {
	mux := http.NewServeMux()

	// Operational endpoints
	mux.HandleFunc("GET /healthz", h.Health.Healthz)
	mux.HandleFunc("GET /readyz", h.Health.Readyz)
	mux.Handle("GET /metrics", promhttp.Handler())

	// Public auth endpoint
	mux.HandleFunc("POST /api/v1/auth/login", h.Auth.Login)

	// Public bidding & auction execution endpoints
	mux.HandleFunc("POST /api/v1/bids", h.Auction.SubmitBid)
	mux.HandleFunc("POST /api/v1/auctions/execute", h.Auction.Execute)
	mux.HandleFunc("GET /api/v1/auctions", h.Auction.List)
	mux.HandleFunc("GET /api/v1/auctions/{id}", h.Auction.Get)

	// Public read-only analytics & campaign listing for dashboard
	mux.HandleFunc("GET /api/v1/campaigns", h.Campaign.List)
	mux.HandleFunc("GET /api/v1/campaigns/{id}", h.Campaign.Get)
	mux.HandleFunc("GET /api/v1/analytics/overview", h.Analytics.GetOverview)
	mux.HandleFunc("GET /api/v1/analytics/campaigns/{id}", h.Analytics.GetCampaignAnalytics)

	// Admin-protected campaign mutations
	adminAuth := middleware.RequireAuth(authSvc)
	mux.Handle("POST /api/v1/campaigns", adminAuth(http.HandlerFunc(h.Campaign.Create)))
	mux.Handle("PUT /api/v1/campaigns/{id}", adminAuth(http.HandlerFunc(h.Campaign.Update)))
	mux.Handle("DELETE /api/v1/campaigns/{id}", adminAuth(http.HandlerFunc(h.Campaign.Delete)))

	rl := middleware.NewRateLimiter(redisClient, cfg.RateLimitRPS, cfg.RateLimitBurst)

	var root http.Handler = mux
	root = rl.Middleware(root)
	root = middleware.CORS(cfg.CORSAllowedOrigins)(root)
	root = middleware.Logging(logger, m)(root)
	root = middleware.Recovery(logger)(root)
	return root
}
