package waitlist

import (
	"context"

	domain "github.com/verboheit/vmlc/server/internal/application/core/domain/waitlist"
)

// WaitlistDB persists validated signups. Duplicate emails leave the existing entry unchanged.
type WaitlistDB interface {
	JoinWaitlist(ctx context.Context, signup domain.WaitlistSignup) error
}

// Database persists signups and the confirmation queue.
type Database interface {
	WaitlistDB
	// ClaimConfirmation reserves the next due delivery for 15 minutes. A nil
	// confirmation and nil error means the queue has no due entries. Failed
	// deliveries are retried automatically after the reservation expires.
	ClaimConfirmation(ctx context.Context) (*domain.Confirmation, error)
	MarkConfirmationSent(ctx context.Context, id int64) error
}
