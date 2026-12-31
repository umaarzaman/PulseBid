# PulseBid — Real-Time Advertising Auction & Bidding Engine

PulseBid is a real-time advertising auction and bidding engine built with **Go**, **PostgreSQL**, and a **React + TypeScript** administrative dashboard, with optional **Redis**, **Apache Kafka**, **Prometheus**, and **Grafana** integrations.

## Features Implemented
- **Campaign Management**: Full CRUD with integer micro-dollar (`1 USD = 1,000,000 micros`) budget tracking.
- **Real-Time Auction Engine**: Bid validation (floor price, max bid, active status, remaining budget), highest-valid-bid selection, and deterministic tie-breaking (highest amount, then lexicographically smallest `campaign_id`).
- **Transactional Budget Integrity**: PostgreSQL `SELECT ... FOR UPDATE` row-level locking inside ACID transactions ensures concurrent auctions do not overspend campaign budgets and failed transactions do not deduct funds.
- **Idempotency Protection**: `Idempotency-Key` header support backed by the PostgreSQL `idempotency_keys` table.
- **Authentication & Rate Limiting**: JWT-based admin authentication (`ADMIN_USERNAME`, `ADMIN_PASSWORD`, `JWT_SECRET`) and configurable request rate limiting (`RATE_LIMIT_RPS`, `RATE_LIMIT_BURST`).
- **Optional Distributed Infrastructure**: Redis caching and distributed rate limiting (`REDIS_ENABLED`), Apache Kafka auction event publishing and analytics consumption (`KAFKA_ENABLED`), Prometheus `/metrics`, and Grafana dashboards via Docker Compose profiles.
- **Admin Dashboard**: React + TypeScript + Tailwind CSS UI connected to the Go REST API.

## Architecture & Technology Stack
- **Backend**: Go 1.24 (`cmd/server`, `internal/config`, `internal/server`, `internal/handler`, `internal/service`, `internal/repository/postgres`, `internal/cache`, `internal/events`, `internal/metrics`)
- **Primary Database**: PostgreSQL 16 (authoritative data store and SQL migrations in `migrations/`)
- **Frontend**: React 19, TypeScript, Vite, Tailwind CSS (`frontend/`)
- **Optional Services** (`docker-compose.yml` profiles):
  - `redis` (Redis 7)
  - `kafka` (Apache Kafka 3.9.0)
  - `monitoring` (Prometheus v3.2.1 & Grafana 11.5.2)

## Prerequisites
- **Go** 1.24+
- **Node.js** & **npm** (for the React dashboard)
- **Docker** & **Docker Compose** (for PostgreSQL and optional services)

## Local Setup & Configuration

> **Important:** The Go backend (`internal/config/config.go`) reads configuration **exclusively from process environment variables** via `os.LookupEnv`. It does **not** automatically load a `.env` file.

1. **Start PostgreSQL** (the only required external service):
   ```bash
   docker compose up -d postgres
   ```

2. **Set environment variables** (see `.env.example` for all supported variables and defaults):

   - **Windows PowerShell:**
     ```powershell
     $env:APP_ENV = "development"
     $env:ADMIN_USERNAME = "admin"
     $env:ADMIN_PASSWORD = "change-me-in-production"
     $env:JWT_SECRET = "change-me-to-a-long-random-secret-key-min-32-chars"
     $env:DATABASE_URL = "postgres://pulsebid:pulsebid@localhost:5432/pulsebid?sslmode=disable"
     ```

   - **Linux / macOS (bash/zsh):**
     ```bash
     export APP_ENV="development"
     export ADMIN_USERNAME="admin"
     export ADMIN_PASSWORD="change-me-in-production"
     export JWT_SECRET="change-me-to-a-long-random-secret-key-min-32-chars"
     export DATABASE_URL="postgres://pulsebid:pulsebid@localhost:5432/pulsebid?sslmode=disable"
     ```
     *(Alternatively, you can copy `.env.example` to `.env` and `source` it in your shell before running the server, e.g. `set -a; source .env; set +a`.)*

   - **Defaults:** In `development` mode, `SERVER_HOST` defaults to `0.0.0.0`, `SERVER_PORT` to `8080`, `REDIS_ENABLED` to `false`, and `KAFKA_ENABLED` to `false`. In `production` mode (`APP_ENV=production`), `ADMIN_USERNAME`, `ADMIN_PASSWORD`, and a `JWT_SECRET` of at least 32 characters are required.

## Running the Application

- **Backend (Go):**
  ```bash
  go run ./cmd/server
  ```
  The server runs database migrations from `migrations/` on startup and listens on `SERVER_HOST:SERVER_PORT` (default `0.0.0.0:8080`).

- **Frontend (React + Vite):**
  ```bash
  cd frontend
  npm install
  npm run dev
  ```

## Running Tests

- **Backend tests:**
  ```bash
  go test ./...
  ```
- **Frontend tests & build:**
  ```bash
  cd frontend
  npm test
  npm run build
  ```

## Known Limitations & Unverified Integrations
- **No automatic `.env` loading**: Environment variables must be exported in the shell or passed by the process manager.
- **Optional infrastructure**: Redis, Kafka, Prometheus, and Grafana integrations are disabled by default (`REDIS_ENABLED=false`, `KAFKA_ENABLED=false`) and have not been end-to-end verified in a full multi-container production deployment.
- **Production readiness**: Intended as a v1.0 release candidate / reference implementation; review `docs/SECURITY.md` and harden credentials, TLS, and infrastructure before production use.

## Documentation
- [Architecture](docs/ARCHITECTURE.md)
- [API Reference](docs/API.md)
- [Development Guide](docs/DEVELOPMENT.md)
- [Testing Guide](docs/TESTING.md)
- [Security](docs/SECURITY.md)

## License
This project is licensed under the MIT License — see the [LICENSE](LICENSE) file for details.
