// Package waitlist defines the ports for waitlist signups, confirmation
// storage, and confirmation email delivery.
package waitlist

import (
	"context"

	domain "github.com/verboheit/vmlc/server/internal/application/core/domain/waitlist"
)

// WaitlistUseCase is the input port for joining the waitlist.
type WaitlistUseCase interface {
	JoinWaitlist(ctx context.Context, input domain.WaitlistInput) error
}
