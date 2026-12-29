package events

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/umarfarooq/pulsebid/internal/config"
	"github.com/umarfarooq/pulsebid/internal/models"
)

// AuctionEvent is published to Kafka whenever an auction completes.
type AuctionEvent struct {
	EventType         string               `json:"event_type"`
	AuctionID         string               `json:"auction_id"`
	SlotID            string               `json:"slot_id"`
	Status            models.AuctionStatus `json:"status"`
	WinningCampaignID *string              `json:"winning_campaign_id,omitempty"`
	WinningAmount     int64                `json:"winning_amount_micros"`
	BidCount          int                  `json:"bid_count"`
	Timestamp         time.Time            `json:"timestamp"`
}

// Publisher abstracts auction event publishing.
type Publisher interface {
	PublishAuction(ctx context.Context, a *models.Auction) error
	Close() error
}

// NoopPublisher is used when Kafka is disabled.
type NoopPublisher struct{}

func (n *NoopPublisher) PublishAuction(_ context.Context, _ *models.Auction) error { return nil }
func (n *NoopPublisher) Close() error                                              { return nil }

// KafkaPublisher publishes auction events to an Apache Kafka topic.
type KafkaPublisher struct {
	writer *kafka.Writer
	logger *slog.Logger
}

// NewPublisher creates a KafkaPublisher if KAFKA_ENABLED=true, otherwise a NoopPublisher.
func NewPublisher(cfg *config.Config, logger *slog.Logger) Publisher {
	if !cfg.KafkaEnabled || len(cfg.KafkaBrokers) == 0 {
		return &NoopPublisher{}
	}
	w := &kafka.Writer{
		Addr:         kafka.TCP(cfg.KafkaBrokers...),
		Topic:        cfg.KafkaTopicAuctions,
		Balancer:     &kafka.LeastBytes{},
		BatchTimeout: 10 * time.Millisecond,
	}
	return &KafkaPublisher{writer: w, logger: logger}
}

func (p *KafkaPublisher) PublishAuction(ctx context.Context, a *models.Auction) error {
	evt := AuctionEvent{
		EventType:         "auction.completed",
		AuctionID:         a.ID,
		SlotID:            a.SlotID,
		Status:            a.Status,
		WinningCampaignID: a.WinningCampaignID,
		WinningAmount:     a.WinningAmount,
		BidCount:          a.BidCount,
		Timestamp:         a.CreatedAt,
	}
	payload, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(a.ID),
		Value: payload,
	})
}

func (p *KafkaPublisher) Close() error {
	if p.writer != nil {
		return p.writer.Close()
	}
	return nil
}
