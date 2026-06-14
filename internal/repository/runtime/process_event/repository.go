package process_event

import (
	"context"
	"template-service/internal/infrastructure/database/postgres/transaction"

	"github.com/google/uuid"
)

type repository struct {
	qp transaction.QuerierProvider
}

func NewRepository(qp transaction.QuerierProvider) Repository {
	return &repository{
		qp: qp,
	}
}

func (r *repository) TryInsert(ctx context.Context, consumerName string, eventID uuid.UUID) (bool, error) {
	cmd, err := r.qp.GetQuerier(ctx).Exec(ctx, tryInsertProcessedEventQuery, consumerName, eventID)
	if err != nil {
		return false, err
	}

	return cmd.RowsAffected() > 0, nil
}
