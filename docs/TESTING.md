# Testing Guide

## Backend Unit & Concurrency Tests
```bash
go test -race -v ./...
```
Integration tests in `internal/repository/postgres/integration_test.go` automatically skip when `TEST_DATABASE_URL` or `TEST_REDIS_ADDR` are not set.

## Running Integration Tests
```bash
TEST_DATABASE_URL="postgres://pulsebid:pulsebid@localhost:5432/pulsebid?sslmode=disable" \
TEST_REDIS_ADDR="localhost:6379" \
go test -v ./internal/repository/postgres/...
```

## Frontend Tests & Build
```bash
cd frontend
npm test
npm run build
```
