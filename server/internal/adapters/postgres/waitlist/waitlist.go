// Package waitlist persists waitlist signups and confirmations in PostgreSQL.
package waitlist

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	sqlc "github.com/verboheit/vmlc/server/internal/adapters/postgres/internal/sqlc"
	domain "github.com/verboheit/vmlc/server/internal/application/core/domain/waitlist"
	ports "github.com/verboheit/vmlc/server/internal/ports/waitlist"
)

// Store persists waitlist signups and the confirmation queue through PostgreSQL.
type Store struct {
	DB      *pgxpool.Pool
	Queries *sqlc.Queries
}

var _ ports.Database = (*Store)(nil)

// NewStore creates a waitlist store backed by the supplied connection pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{DB: pool, Queries: sqlc.New(pool)}
}

// JoinWaitlist inserts a validated signup unless its email is already registered.
func (s *Store) JoinWaitlist(ctx context.Context, ws domain.WaitlistSignup) error {
	err := s.Queries.JoinWaitlist(ctx, sqlc.JoinWaitlistParams{
		Email:          ws.Email,
		FullName:       ws.FullName,
		Role:           string(ws.Role),
		Phone:          ws.Phone,
		ConfirmationID: uuid.NewV7(),
	})
	if err != nil {
		return fmt.Errorf("join waitlist: %w", err)
	}
	return nil
}

// ClaimConfirmation reserves the next due confirmation and returns nil when none are due.
func (s *Store) ClaimConfirmation(ctx context.Context) (*domain.Confirmation, error) {
	row, err := s.Queries.ClaimConfirmation(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("claim confirmation: %w", err)
	}
	return &domain.Confirmation{
		ID:             row.ID,
		Email:          row.Email,
		ConfirmationID: row.ConfirmationID.String(),
	}, nil
}

// MarkConfirmationSent records that the claimed confirmation was delivered.
func (s *Store) MarkConfirmationSent(ctx context.Context, id int64) error {
	err := s.Queries.MarkConfirmationSent(ctx, id)
	if err != nil {
		return fmt.Errorf("mark confirmation sent: %w", err)
	}
	return nil
}
