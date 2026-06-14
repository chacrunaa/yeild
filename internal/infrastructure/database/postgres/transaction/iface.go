package transaction

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Querier describes the minimal contract for executing SQL queries.
// Implemented by both the connection pool and a transaction.
// Used by repositories without any knowledge of whether a transaction is present.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults
}

// Tx describes the transaction abstraction.
// Extends Querier with commit and rollback operations.
// Used for working with transactions transparently via context.
type Tx interface {
	Querier
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

// QuerierProvider provides a Querier for the current context.
// Returns the transaction if one is active, otherwise the connection pool.
type QuerierProvider interface {
	GetQuerier(ctx context.Context) Querier
}
