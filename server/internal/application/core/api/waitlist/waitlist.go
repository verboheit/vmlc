// Package waitlist implements the waitlist use cases: signup validation and
// confirmation delivery.
package waitlist

import (
	"context"

	domain "github.com/verboheit/vmlc/server/internal/application/core/domain/waitlist"
	ports "github.com/verboheit/vmlc/server/internal/ports/waitlist"
)

// Waitlist implements the waitlist input port.
type Waitlist struct {
	DB ports.WaitlistDB
}

var _ ports.WaitlistUseCase = (*Waitlist)(nil)

// JoinWaitlist validates and normalizes the input before persisting it.
func (w Waitlist) JoinWaitlist(ctx context.Context, i domain.WaitlistInput) error {
	signup, err := domain.NormalizeWaitlistSignup(i)
	if err != nil {
		return err
	}
	return w.DB.JoinWaitlist(ctx, signup)
}
