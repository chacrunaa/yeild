package utils

import (
	"context"

	"template-service/internal/infrastructure/database/postgres/transaction"
	"template-service/internal/infrastructure/logger"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"
)

// NopLogger returns a logger that is safe for unit tests.
func NopLogger() *logger.Logger {
	return &logger.Logger{Logger: zap.NewNop()}
}

// ContextWithFakeTx adds a fake transaction to the context.
// This allows testing services with a TxManager without a real DB.
func ContextWithFakeTx(ctx context.Context) context.Context {
	return transaction.ContextWithTx(ctx, fakeTx{})
}

type fakeTx struct{}

func (fakeTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (fakeTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, nil
}

func (fakeTx) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func (fakeTx) Commit(context.Context) error {
	return nil
}

func (fakeTx) Rollback(context.Context) error {
	return nil
}

func (fakeTx) SendBatch(context.Context, *pgx.Batch) pgx.BatchResults {
	return nil
}
