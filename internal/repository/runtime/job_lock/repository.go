package joblock

import (
	"context"
	"time"

	"template-service/internal/infrastructure/database/postgres/transaction"
)

type repository struct {
	qp transaction.QuerierProvider
}

func NewRepository(qp transaction.QuerierProvider) Repository {
	return &repository{qp: qp}
}

func (r *repository) Acquire(ctx context.Context, jobType string, ttl time.Duration) (bool, error) {
	tag, err := r.qp.GetQuerier(ctx).Exec(ctx, acquireJobLockQuery, jobType, int64(ttl/time.Second))
	if err != nil {
		return false, err
	}

	return tag.RowsAffected() > 0, nil
}

func (r *repository) IsLocked(ctx context.Context, jobType string) (bool, error) {
	var locked bool
	if err := r.qp.GetQuerier(ctx).QueryRow(ctx, isJobLockedQuery, jobType).Scan(&locked); err != nil {
		return false, err
	}

	return locked, nil
}

func (r *repository) ListActive(ctx context.Context) ([]*Lock, error) {
	rows, err := r.qp.GetQuerier(ctx).Query(ctx, listActiveJobLocksQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	locks := make([]*Lock, 0)
	for rows.Next() {
		var lock Lock
		if err := rows.Scan(&lock.JobType, &lock.LockedUntil); err != nil {
			return nil, err
		}
		locks = append(locks, &lock)
	}

	return locks, rows.Err()
}

func (r *repository) Refresh(ctx context.Context, jobType string, ttl time.Duration) error {
	_, err := r.qp.GetQuerier(ctx).Exec(ctx, refreshJobLockQuery, jobType, int64(ttl/time.Second))
	return err
}

func (r *repository) Release(ctx context.Context, jobType string) error {
	_, err := r.qp.GetQuerier(ctx).Exec(ctx, releaseJobLockQuery, jobType)
	return err
}
