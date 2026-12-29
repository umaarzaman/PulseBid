package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/umarfarooq/pulsebid/internal/config"
	"github.com/umarfarooq/pulsebid/internal/models"
)

// Client wraps an optional Redis connection for caching and distributed rate limiting.
type Client struct {
	rdb     *redis.Client
	enabled bool
}

// NewClient initializes a Redis client if REDIS_ENABLED=true.
func NewClient(ctx context.Context, cfg *config.Config) (*Client, error) {
	if !cfg.RedisEnabled {
		return &Client{enabled: false}, nil
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("redis ping: %w", err)
	}
	return &Client{rdb: rdb, enabled: true}, nil
}

func (c *Client) Enabled() bool {
	return c != nil && c.enabled
}

func (c *Client) Ping(ctx context.Context) error {
	if !c.Enabled() {
		return nil
	}
	return c.rdb.Ping(ctx).Err()
}

func (c *Client) Close() error {
	if c.Enabled() && c.rdb != nil {
		return c.rdb.Close()
	}
	return nil
}

// GetCampaign retrieves a cached campaign by ID. Returns (nil, nil) on cache miss or if disabled.
func (c *Client) GetCampaign(ctx context.Context, id string) (*models.Campaign, error) {
	if !c.Enabled() {
		return nil, nil
	}
	val, err := c.rdb.Get(ctx, "campaign:"+id).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var camp models.Campaign
	if err := json.Unmarshal(val, &camp); err != nil {
		return nil, err
	}
	return &camp, nil
}

// SetCampaign caches a campaign with a short TTL.
func (c *Client) SetCampaign(ctx context.Context, camp *models.Campaign, ttl time.Duration) error {
	if !c.Enabled() || camp == nil {
		return nil
	}
	data, err := json.Marshal(camp)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, "campaign:"+camp.ID, data, ttl).Err()
}

// InvalidateCampaign removes a campaign from cache after mutation.
func (c *Client) InvalidateCampaign(ctx context.Context, id string) error {
	if !c.Enabled() {
		return nil
	}
	return c.rdb.Del(ctx, "campaign:"+id).Err()
}

// AllowRateLimit implements a fixed-window distributed rate limiter in Redis.
// Returns true if the request is within limit, false if rate-limited.
func (c *Client) AllowRateLimit(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	if !c.Enabled() {
		return true, nil
	}
	pipe := c.rdb.TxPipeline()
	incr := pipe.Incr(ctx, "rl:"+key)
	pipe.Expire(ctx, "rl:"+key, window)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, err
	}
	return incr.Val() <= int64(limit), nil
}
