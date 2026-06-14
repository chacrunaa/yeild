package transaction

import (
	"context"
)

// txKey is used as a unique key for storing the transaction in contextapp.
// The unexported type guarantees there are no collisions with keys from other packages.
type txKey struct{}

// ContextWithTx returns a new contextapp with the transaction embedded in it.
// Used by TxManager to propagate the transaction down the call stack.
// All repositories can extract the transaction from contextapp and automatically
// run their queries within a single transaction.
func ContextWithTx(ctx context.Context, tx Tx) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

// TxFromContext extracts the transaction from contextapp if it is present there.
//
// Returns the transaction and true if the code is running inside a transaction.
// If there is no transaction, returns nil and false, meaning execution outside a transaction.
func TxFromContext(ctx context.Context) (Tx, bool) {
	tx, ok := ctx.Value(txKey{}).(Tx)
	return tx, ok
}
