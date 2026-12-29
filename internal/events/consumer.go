package events

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync/atomic"

	"github.com/segmentio/kafka-go"
	"github.com/umarfarooq/pulsebid/internal/config"
)

// AnalyticsConsumer consumes auction events from Kafka for asynchronous analytics processing.
type AnalyticsConsumer struct {
	reader    *kafka.Reader
	logger    *slog.Logger
	processed atomic.Int64
}

// NewAnalyticsConsumer creates a Kafka consumer when KAFKA_ENABLED=true.
func NewAnalyticsConsumer(cfg *config.Config, logger *slog.Logger) *AnalyticsConsumer {
	if !cfg.KafkaEnabled || len(cfg.KafkaBrokers) == 0 {
		return nil
	}
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: cfg.KafkaBrokers,
		Topic:   cfg.KafkaTopicAuctions,
		GroupID: cfg.KafkaGroupID,
	})
	return &AnalyticsConsumer{reader: r, logger: logger}
}

// Run blocks until ctx is cancelled, consuming and logging auction events.
func (c *AnalyticsConsumer) Run(ctx context.Context) {
	if c == nil || c.reader == nil {
		return
	}
	c.logger.Info("kafka analytics consumer started")
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			c.logger.Error("kafka read error", "error", err)
			continue
		}
		var evt AuctionEvent
		if err := json.Unmarshal(msg.Value, &evt); err != nil {
			c.logger.Warn("invalid auction event payload", "error", err)
			continue
		}
		c.processed.Add(1)
		c.logger.Debug("consumed auction event",
			"auction_id", evt.AuctionID,
			"status", evt.Status,
			"winning_amount_micros", evt.WinningAmount,
		)
	}
}

func (c *AnalyticsConsumer) ProcessedCount() int64 {
	if c == nil {
		return 0
	}
	return c.processed.Load()
}

func (c *AnalyticsConsumer) Close() error {
	if c != nil && c.reader != nil {
		return c.reader.Close()
	}
	return nil
}
