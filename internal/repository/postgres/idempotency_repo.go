package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/umarfarooq/pulsebid/internal/repository"
)

// IdempotencyRepo implements repository.IdempotencyRepository using PostgreSQL.
type IdempotencyRepo struct {
	store *Store
}

func NewIdempotencyRepo(store *Store) *IdempotencyRepo {
	return &IdempotencyRepo{store: store}
}

func (r *IdempotencyRepo) Get(ctx context.Context, key string) (*repository.IdempotencyRecord, error) {
	var rec repository.IdempotencyRecord
	err := r.store.Conn(ctx).QueryRow(ctx,
		`SELECT key, response_code, response_body FROM idempotency_keys WHERE key = $1`, key,
	).Scan(&rec.Key, &rec.ResponseCode, &rec.ResponseBody)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get idempotency key: %w", err)
	}
	return &rec, nil
}

func (r *IdempotencyRepo) Save(ctx context.Context, rec *repository.IdempotencyRecord) error {
	_, err := r.store.Conn(ctx).Exec(ctx, `
		INSERT INTO idempotency_keys (key, response_code, response_body)
		VALUES ($1, $2, $3)
		ON CONFLICT (key) DO NOTHING`,
		rec.Key, rec.ResponseCode, rec.ResponseBody,
	)
	if err != nil {
		return fmt.Errorf("save idempotency key: %w", err)
	}
	return nil
}
