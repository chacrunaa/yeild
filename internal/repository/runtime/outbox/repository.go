package outbox

import (
	"context"
	"time"

	"template-service/internal/infrastructure/database/postgres/transaction"

	"github.com/google/uuid"
)

type repository struct {
	qp transaction.QuerierProvider
}

// NewRepository creates the Repository implementation for runtime.outbox.
func NewRepository(qp transaction.QuerierProvider) Repository {
	return &repository{qp: qp}
}

func (r *repository) Insert(ctx context.Context, event *NewEvent) error {
	if event == nil {
		return nil
	}

	_, err := r.qp.GetQuerier(ctx).Exec(ctx, insertOutboxQuery,
		event.ID,        // $1
		event.EventType, // $2
		event.Channel,   // $3
		event.Target,    // $4
		event.Payload,   // $5
	)
	return err
}

func (r *repository) ListPending(ctx context.Context, limit int) ([]*PendingEvent, error) {
	rows, err := r.qp.GetQuerier(ctx).Query(ctx, listPendingOutboxQuery,
		limit, // $1
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]*PendingEvent, 0, limit)
	for rows.Next() {
		var e PendingEvent
		if err := rows.Scan(
			&e.ID,        // 1
			&e.EventType, // 2
			&e.Payload,   // 3
			&e.Attempt,   // 4
		); err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return events, nil
}

func (r *repository) MarkSent(ctx context.Context, id uuid.UUID) error {
	_, err := r.qp.GetQuerier(ctx).Exec(ctx, markSentOutboxQuery,
		id, // $1
	)
	return err
}

func (r *repository) MarkFailed(ctx context.Context, id uuid.UUID, errMsg string, maxAttempts int) error {
	_, err := r.qp.GetQuerier(ctx).Exec(ctx, markFailedOutboxQuery,
		id,          // $1
		errMsg,      // $2
		maxAttempts, // $3
	)
	return err
}

func (r *repository) DeleteOlderThan(ctx context.Context, status string, before time.Time) (int64, error) {
	tag, err := r.qp.GetQuerier(ctx).Exec(ctx, deleteOutboxOlderThanQuery,
		status, // $1
		before, // $2
	)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
