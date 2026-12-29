# PulseBid Architecture

## System Overview
```
+-------------------+       REST / JSON        +-----------------------+
|  React + TS UI    | -----------------------> |   Go HTTP Server      |
|  (Vite/Tailwind)  |                          |   (net/http + mw)     |
+-------------------+                          +-----------+-----------+
                                                           |
                 +---------------------+-------------------+-------------------+
                 |                     |                                       |
                 v                     v                                       v
      +--------------------+  +------------------+                   +-------------------+
      |    PostgreSQL      |  |  Redis (Optional)|                   |  Kafka (Optional) |
      | Authoritative Store|  | Cache & RateLimit|                   |  Auction Events   |
      | (FOR UPDATE Locks) |  +------------------+                   +-------------------+
      +--------------------+
```

## Layering
- `cmd/server`: Application entrypoint, dependency wiring, graceful shutdown.
- `internal/handler`: HTTP request decoding, validation, structured `APIError` responses.
- `internal/middleware`: JWT authentication, rate limiting (Redis-backed or local token bucket), structured JSON logging, CORS, panic recovery.
- `internal/service`: Core auction engine, deterministic tie-breaking, campaign lifecycle, auth, analytics.
- `internal/repository/postgres`: `pgxpool` repositories and `TxManager` (`WithTx`).
- `internal/cache`: Optional Redis client.
- `internal/events`: Optional Kafka producer and analytics consumer.
- `internal/metrics`: Prometheus counters and histograms.

## Known Limitations
- Without Redis enabled, rate limiting falls back to a per-instance in-memory token bucket (not shared across multiple replicas).
- Kafka event publishing is best-effort after PostgreSQL transaction commit so broker outages do not roll back valid auctions.
