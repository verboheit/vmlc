// Package postgres configures the PostgreSQL persistence adapter.
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/verboheit/vmlc/server/internal/adapters/postgres/waitlist"
	"github.com/verboheit/vmlc/server/internal/ports"
	waitlistports "github.com/verboheit/vmlc/server/internal/ports/waitlist"
)

// Adapter owns the shared PostgreSQL connection pool and its feature adapters.
type Adapter struct {
	pool     *pgxpool.Pool
	waitlist *waitlist.Adapter
}

var _ ports.Database = (*Adapter)(nil)

// Waitlist exposes persistence for waitlist signups and welcome emails.
func (a *Adapter) Waitlist() waitlistports.DB { return a.waitlist }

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
		waitlist: waitlist.NewAdapter(pool),
	}, nil
}

// Close releases the adapter's PostgreSQL connection pool.
func (a *Adapter) Close() { a.pool.Close() }
