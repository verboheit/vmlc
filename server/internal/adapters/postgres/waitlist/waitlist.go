// Package waitlist persists waitlist signups and welcome email state in PostgreSQL.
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

// Adapter persists waitlist signups and welcome email state through PostgreSQL.
type Adapter struct {
	queries *sqlc.Queries
}

var _ ports.DB = (*Adapter)(nil)

// NewAdapter creates a waitlist adapter backed by the supplied connection pool.
func NewAdapter(pool *pgxpool.Pool) *Adapter {
	return &Adapter{queries: sqlc.New(pool)}
}

// JoinWaitlist inserts a validated signup unless its email is already registered.
func (a *Adapter) JoinWaitlist(ctx context.Context, ws domain.WaitlistSignup) error {
	err := a.queries.JoinWaitlist(ctx, sqlc.JoinWaitlistParams{
		Email:      ws.Email,
		FullName:   ws.FullName,
		Role:       string(ws.Role),
		Phone:      ws.Phone,
		DeliveryID: uuid.NewV7(),
	})
	if err != nil {
		return fmt.Errorf("join waitlist: %w", err)
	}
	return nil
}

// ClaimWelcomeEmail reserves the next due email and returns nil when none are due.
func (a *Adapter) ClaimWelcomeEmail(ctx context.Context) (*domain.PendingWelcomeEmail, error) {
	row, err := a.queries.ClaimWelcomeEmail(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("claim welcome email: %w", err)
	}
	return &domain.PendingWelcomeEmail{
		ID:         row.ID,
		Email:      row.Email,
		FullName:   row.FullName,
		Role:       domain.Role(row.Role),
		DeliveryID: row.DeliveryID.String(),
	}, nil
}

// MarkWelcomeEmailSent records that the claimed email was accepted by the provider.
func (a *Adapter) MarkWelcomeEmailSent(ctx context.Context, id int64) error {
	err := a.queries.MarkWelcomeEmailSent(ctx, id)
	if err != nil {
		return fmt.Errorf("mark welcome email sent: %w", err)
	}
	return nil
}
