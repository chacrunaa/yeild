package idempotency_key

import (
	"context"
	"errors"
	"time"

	"template-service/internal/infrastructure/database/postgres/transaction"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type repository struct {
	qp transaction.QuerierProvider
}

// NewRepository creates the idempotency key store repository.
func NewRepository(qp transaction.QuerierProvider) Repository {
	return &repository{qp: qp}
}

func (r *repository) Get(ctx context.Context, scope, key string) (*Entry, error) {
	row := r.qp.GetQuerier(ctx).QueryRow(ctx, getIdempotencyKeyQuery, scope, key)

	entry := &Entry{}
	err := row.Scan(
		&entry.Scope,
		&entry.Key,
		&entry.ActorID,
		&entry.ResourceID,
		&entry.RequestHash,
		&entry.CreatedAt,
		&entry.ExpiresAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return entry, nil
}

func (r *repository) Insert(ctx context.Context, entry *Entry) error {
	_, err := r.qp.GetQuerier(ctx).Exec(ctx, insertIdempotencyKeyQuery,
		entry.Scope,
		entry.Key,
		entry.ActorID,
		entry.ResourceID,
		entry.RequestHash,
		entry.ExpiresAt,
	)
	return err
}

func (r *repository) SetResource(ctx context.Context, scope, key string, resourceID uuid.UUID) error {
	_, err := r.qp.GetQuerier(ctx).Exec(ctx, setIdempotencyResourceQuery, scope, key, resourceID)
	return err
}

func (r *repository) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	tag, err := r.qp.GetQuerier(ctx).Exec(ctx, deleteExpiredIdempotencyKeyQuery, before)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
