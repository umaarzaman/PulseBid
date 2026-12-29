# PulseBid — Real-Time Advertising Auction & Bidding Engine

PulseBid is a production-oriented, real-time advertising auction and bidding engine built with **Go**, **PostgreSQL**, **Redis**, **Apache Kafka**, **Prometheus/Grafana**, and a **React + TypeScript** administrative dashboard.

## Key Features
- **Campaign Management**: Full CRUD with integer micro-dollar (`1 USD = 1,000,000 micros`) budget tracking.
- **Real-Time Auction Engine**: Bid validation (floor price, max bid, active status, remaining budget), highest-valid-bid selection, and **deterministic tie-breaking** (highest amount, then lexicographically smallest `campaign_id`).
- **Transactional Budget Integrity**: PostgreSQL `SELECT ... FOR UPDATE` row-level locking inside ACID transactions ensures concurrent auctions never overspend campaign budgets and failed transactions never deduct funds.
- **Idempotency Protection**: `Idempotency-Key` header support backed by PostgreSQL `idempotency_keys` table.
- **Optional Distributed Infrastructure**: Redis caching & distributed rate limiting, Apache Kafka auction event publishing & analytics consumption, Prometheus `/metrics`, and Grafana dashboards—all independently startable via Docker Compose profiles.
- **Dark Admin Dashboard**: Responsive React + TypeScript + Tailwind CSS UI connected directly to the live Go REST API.

## Quick Start (Lightweight 8 GB RAM Dev Setup)
1. Copy `.env.example` to `.env` and configure `ADMIN_USERNAME`, `ADMIN_PASSWORD`, and `JWT_SECRET`.
2. Start PostgreSQL (only required service):
   ```bash
   docker compose up -d postgres
   ```
3. Run the Go backend:
   ```bash
   go run ./cmd/server
   ```
4. Run the React dashboard:
   ```bash
   cd frontend && npm install && npm run dev
   ```

## Documentation
- [Architecture](docs/ARCHITECTURE.md)
- [API Reference](docs/API.md)
- [Development Guide](docs/DEVELOPMENT.md)
- [Testing Guide](docs/TESTING.md)
- [Security](docs/SECURITY.md)
