package waitlist

import (
	"context"

	domain "github.com/verboheit/vmlc/server/internal/application/core/domain/waitlist"
)

// SignupDB persists validated signups. Duplicate emails leave the existing entry unchanged.
type SignupDB interface {
	JoinWaitlist(ctx context.Context, signup domain.WaitlistSignup) error
}

// WelcomeEmailDB manages the waitlist welcome email queue.
type WelcomeEmailDB interface {
	// ClaimWelcomeEmail reserves the next due email for 15 minutes. A nil
	// email and nil error means the queue has no due entries. Failed
	// deliveries are retried automatically after the reservation expires.
	ClaimWelcomeEmail(ctx context.Context) (*domain.PendingWelcomeEmail, error)
	MarkWelcomeEmailSent(ctx context.Context, id int64) error
}

// DB provides persistence for signups and their welcome emails.
type DB interface {
	SignupDB
	WelcomeEmailDB
}
