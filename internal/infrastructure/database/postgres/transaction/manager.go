package transaction

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TxManager manages running code within a PostgreSQL transaction.
// Supports nested transactions via contextapp.
type TxManager struct {
	db *pgxpool.Pool
}

// NewTxManager creates a transaction manager for the given connection pool.
func NewTxManager(db *pgxpool.Pool) *TxManager {
	return &TxManager{db: db}
}

// WithTx runs the function within a transaction.
// If a transaction is already active, reuses it.
func (m *TxManager) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return m.withTx(ctx, pgx.TxOptions{}, fn)
}

// WithTxOptions runs the function within a transaction using the given options.
func (m *TxManager) WithTxOptions(ctx context.Context, opts pgx.TxOptions, fn func(ctx context.Context) error) error {
	return m.withTx(ctx, opts, fn)
}

// withTx runs the function within a transaction using the given options.
// Used as the internal implementation for the public TxManager methods.
func (m *TxManager) withTx(ctx context.Context, opts pgx.TxOptions, fn func(ctx context.Context) error) error {

	if _, ok := TxFromContext(ctx); ok {
		return fn(ctx)
	}

	tx, err := m.db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}

	ctx = ContextWithTx(ctx, tx)

	if err := fn(ctx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	return tx.Commit(ctx)
}
