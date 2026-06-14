package postgres

import "strings"

// LockMode defines the locking mode for SELECT queries.
type LockMode int

const (
	// LockNone - a plain SELECT
	LockNone LockMode = iota
	// LockForUpdate - locks rows for update (FOR UPDATE).
	LockForUpdate
	// LockForUpdateSkipLocked - locks rows, skipping those already locked (FOR UPDATE SKIP LOCKED).
	LockForUpdateSkipLocked
	// LockForUpdateNoWait - locks rows, returning an error immediately on conflict (FOR UPDATE NOWAIT).
	LockForUpdateNoWait
)

// QueryBuilder simplifies building SQL queries with various locking modes.
type QueryBuilder struct {
	query    string
	lockMode LockMode
}

// NewQueryBuilder creates a new query builder with the base SQL.
func NewQueryBuilder(baseQuery string) *QueryBuilder {
	return &QueryBuilder{
		query:    strings.TrimSpace(baseQuery),
		lockMode: LockNone,
	}
}

// WithLock sets the locking mode for the query.
func (qb *QueryBuilder) WithLock(mode LockMode) *QueryBuilder {
	qb.lockMode = mode
	return qb
}

// Build returns the final SQL query with the applied modifiers.
func (qb *QueryBuilder) Build() string {
	if qb.lockMode == LockNone {
		return qb.query
	}

	var lockClause string
	switch qb.lockMode {
	case LockForUpdate:
		lockClause = "FOR UPDATE"
	case LockForUpdateSkipLocked:
		lockClause = "FOR UPDATE SKIP LOCKED"
	case LockForUpdateNoWait:
		lockClause = "FOR UPDATE NOWAIT"
	default:
		return qb.query
	}

	return qb.query + "\n" + lockClause
}

// BuildWithLockIf is a switch method for conditionally appending FOR UPDATE.
func BuildWithLockIf(baseQuery string, forUpdate bool) string {
	if !forUpdate {
		return baseQuery
	}
	return NewQueryBuilder(baseQuery).WithLock(LockForUpdate).Build()
}
