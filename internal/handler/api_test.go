package handler_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/umarfarooq/pulsebid/internal/config"
	"github.com/umarfarooq/pulsebid/internal/handler"
	"github.com/umarfarooq/pulsebid/internal/models"
	"github.com/umarfarooq/pulsebid/internal/server"
	"github.com/umarfarooq/pulsebid/internal/service"
)

func TestHealthzAndAuthAPI(t *testing.T) {
	cfg := &config.Config{
		AppEnv:             "development",
		AdminUsername:      "admin",
		AdminPassword:      "secret-pass",
		JWTSecret:          "test-secret-key-for-unit-tests-32chars",
		JWTDuration:        time.Hour,
		RateLimitRPS:       100,
		RateLimitBurst:     200,
		CORSAllowedOrigins: []string{"*"},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	authSvc := service.NewAuthService(cfg)

	router := server.NewRouter(cfg, server.Handlers{
		Health:    handler.NewHealthHandler(nil, nil, false),
		Auth:      handler.NewAuthHandler(authSvc),
		Campaign:  handler.NewCampaignHandler(nil),
		Auction:   handler.NewAuctionHandler(nil),
		Analytics: handler.NewAnalyticsHandler(nil),
	}, authSvc, nil, nil, logger)

	// 1. Healthz
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /healthz, got %d", rec.Code)
	}

	// 2. Unauthenticated admin mutation must return 401 with structured APIError
	req = httptest.NewRequest(http.MethodPost, "/api/v1/campaigns", bytes.NewBufferString(`{}`))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated POST /api/v1/campaigns, got %d", rec.Code)
	}
	var errResp models.ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
		t.Fatalf("failed to decode structured error: %v", err)
	}
	if errResp.Error.Code != "UNAUTHORIZED" {
		t.Fatalf("expected UNAUTHORIZED error code, got %s", errResp.Error.Code)
	}

	// 3. Login with valid credentials
	loginBody := `{"username":"admin","password":"secret-pass"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(loginBody))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d", rec.Code)
	}
	var loginResp map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&loginResp)
	if loginResp["access_token"] == "" {
		t.Fatal("expected non-empty access_token")
	}
}
