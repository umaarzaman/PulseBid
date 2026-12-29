package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/umarfarooq/pulsebid/internal/cache"
	"github.com/umarfarooq/pulsebid/internal/handler"
	"golang.org/x/time/rate"
)

type RateLimiter struct {
	redis    *cache.Client
	rps      float64
	burst    int
	mu       sync.Mutex
	limiters map[string]*rate.Limiter
}

func NewRateLimiter(redisClient *cache.Client, rps float64, burst int) *RateLimiter {
	if rps <= 0 {
		rps = 50
	}
	if burst <= 0 {
		burst = 100
	}
	return &RateLimiter{
		redis:    redisClient,
		rps:      rps,
		burst:    burst,
		limiters: make(map[string]*rate.Limiter),
	}
}

func (rl *RateLimiter) getLocalLimiter(ip string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	lim, ok := rl.limiters[ip]
	if !ok {
		lim = rate.NewLimiter(rate.Limit(rl.rps), rl.burst)
		rl.limiters[ip] = lim
	}
	return lim
}

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		// Use Redis distributed rate limiter when enabled.
		if rl.redis != nil && rl.redis.Enabled() {
			allowed, err := rl.redis.AllowRateLimit(r.Context(), ip, rl.burst, time.Second)
			if err == nil && !allowed {
				handler.WriteError(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "too many requests")
				return
			}
			if err == nil {
				next.ServeHTTP(w, r)
				return
			}
		}

		// Fallback to per-instance token bucket when Redis is disabled.
		if !rl.getLocalLimiter(ip).Allow() {
			handler.WriteError(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "too many requests")
			return
		}
		next.ServeHTTP(w, r)
	})
}
