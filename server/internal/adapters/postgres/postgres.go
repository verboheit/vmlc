// Package postgres configures the PostgreSQL persistence adapter.
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/verboheit/vmlc/server/internal/adapters/postgres/waitlist"
)

// Adapter owns the shared PostgreSQL connection pool and its feature stores.
type Adapter struct {
	pool     *pgxpool.Pool
	Waitlist *waitlist.Store
}

// NewAdapter creates and verifies a connection pool. The caller must Close it.
func NewAdapter(ctx context.Context, dbURL string) (*Adapter, error) {
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}
	return &Adapter{
		pool:     pool,
		Waitlist: waitlist.NewStore(pool),
	}, nil
}

// Close releases the adapter's PostgreSQL connection pool.
func (a *Adapter) Close() { a.pool.Close() }
