package transaction

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DBQuerierProvider provides a Querier based on contextapp.
// Returns the transaction if one is active, otherwise the connection pool.
type DBQuerierProvider struct {
	pool *pgxpool.Pool
}

// NewDBQuerierProvider creates a Querier provider for the connection pool.
func NewDBQuerierProvider(pool *pgxpool.Pool) *DBQuerierProvider {
	return &DBQuerierProvider{pool: pool}
}

// GetQuerier returns the transaction from contextapp or the connection pool.
func (p *DBQuerierProvider) GetQuerier(ctx context.Context) Querier {
	if tx, ok := TxFromContext(ctx); ok {
		return tx
	}
	return p.pool
}
