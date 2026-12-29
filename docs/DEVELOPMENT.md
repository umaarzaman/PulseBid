# Development Guide

## Prerequisites
- Go 1.24+
- Node.js 20+
- Docker Desktop (optional, for PostgreSQL/Redis/Kafka/Prometheus/Grafana)

## Lightweight Local Setup (8 GB RAM Friendly)
Start only PostgreSQL:
```bash
docker compose up -d postgres
```

Optional profiles can be started independently:
```bash
docker compose --profile redis up -d
docker compose --profile kafka up -d
docker compose --profile monitoring up -d
```

Stop all services:
```bash
docker compose --profile full down
```
