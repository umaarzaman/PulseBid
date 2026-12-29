# PulseBid REST API (v1)

## Operational Endpoints
- `GET /healthz` — Liveness probe (`200 OK`)
- `GET /readyz` — Readiness probe checking PostgreSQL and optional Redis (`200 OK` / `503 Service Unavailable`)
- `GET /metrics` — Prometheus metrics

## Authentication
- `POST /api/v1/auth/login`
  ```json
  { "username": "admin", "password": "your-password" }
  ```
  Returns `{ "access_token": "...", "token_type": "Bearer", "expires_at": "..." }`.

## Campaigns
- `GET /api/v1/campaigns?limit=50&offset=0`
- `GET /api/v1/campaigns/{id}`
- `POST /api/v1/campaigns` *(Requires `Authorization: Bearer <token>`)*
- `PUT /api/v1/campaigns/{id}` *(Requires `Authorization: Bearer <token>`)*
- `DELETE /api/v1/campaigns/{id}` *(Requires `Authorization: Bearer <token>`)*

## Auctions & Bids
- `POST /api/v1/auctions/execute` *(Supports `Idempotency-Key` header)*
  ```json
  {
    "slot_id": "homepage-leaderboard",
    "floor_price_micros": 500000,
    "bids": [
      { "campaign_id": "cmp_123", "amount_micros": 1500000 }
    ]
  }
  ```
- `POST /api/v1/bids` — Single-bid convenience endpoint
- `GET /api/v1/auctions?limit=50&offset=0`
- `GET /api/v1/auctions/{id}`

## Analytics
- `GET /api/v1/analytics/overview`
- `GET /api/v1/analytics/campaigns/{id}`

## Structured Error Format
```json
{
  "error": {
    "code": "UNAUTHORIZED",
    "message": "missing or invalid Authorization header",
    "request_id": "..."
  }
}
```
