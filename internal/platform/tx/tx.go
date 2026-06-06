package tx

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Manager struct {
	pool *pgxpool.Pool
}

// NewManager creates a transaction helper around the PostgreSQL pool.
func NewManager(pool *pgxpool.Pool) Manager {
	return Manager{pool: pool}
}

// Run executes fn inside a database transaction. If fn returns an error, the
// transaction rolls back. If fn succeeds, the transaction commits.
func (m Manager) Run(ctx context.Context, fn func(pgx.Tx) error) error {
	transaction, err := m.pool.Begin(ctx)
	if err != nil {
		return err
	}

	if err := fn(transaction); err != nil {
		_ = transaction.Rollback(ctx)
		return err
	}
	return transaction.Commit(ctx)
}
