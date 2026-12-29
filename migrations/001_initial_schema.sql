-- PulseBid Initial PostgreSQL Schema
-- All monetary values are stored in integer micro-dollars (1 USD = 1,000,000 micros)

CREATE TABLE IF NOT EXISTS campaigns (
    id                      VARCHAR(64) PRIMARY KEY,
    name                    VARCHAR(255) NOT NULL,
    advertiser_id           VARCHAR(64) NOT NULL,
    total_budget_micros     BIGINT NOT NULL CHECK (total_budget_micros >= 0),
    remaining_budget_micros BIGINT NOT NULL CHECK (remaining_budget_micros >= 0),
    max_bid_micros          BIGINT NOT NULL CHECK (max_bid_micros > 0),
    status                  VARCHAR(32) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'paused', 'exhausted')),
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_campaigns_status ON campaigns(status);
CREATE INDEX IF NOT EXISTS idx_campaigns_advertiser ON campaigns(advertiser_id);

CREATE TABLE IF NOT EXISTS auctions (
    id                   VARCHAR(64) PRIMARY KEY,
    slot_id              VARCHAR(128) NOT NULL,
    floor_price_micros   BIGINT NOT NULL CHECK (floor_price_micros >= 0),
    winning_bid_id       VARCHAR(64),
    winning_campaign_id  VARCHAR(64) REFERENCES campaigns(id) ON DELETE SET NULL,
    winning_amount_micros BIGINT NOT NULL DEFAULT 0,
    bid_count            INT NOT NULL DEFAULT 0,
    status               VARCHAR(32) NOT NULL CHECK (status IN ('completed', 'no_winner')),
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_auctions_created_at ON auctions(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_auctions_slot_id ON auctions(slot_id);

CREATE TABLE IF NOT EXISTS bids (
    id            VARCHAR(64) PRIMARY KEY,
    auction_id    VARCHAR(64) NOT NULL REFERENCES auctions(id) ON DELETE CASCADE,
    campaign_id   VARCHAR(64) NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    amount_micros BIGINT NOT NULL CHECK (amount_micros > 0),
    status        VARCHAR(32) NOT NULL CHECK (status IN ('accepted', 'won', 'lost', 'rejected')),
    reason        TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bids_auction_id ON bids(auction_id);
CREATE INDEX IF NOT EXISTS idx_bids_campaign_id ON bids(campaign_id);

CREATE TABLE IF NOT EXISTS idempotency_keys (
    key           VARCHAR(128) PRIMARY KEY,
    response_code INT NOT NULL,
    response_body JSONB NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_idempotency_created_at ON idempotency_keys(created_at);
