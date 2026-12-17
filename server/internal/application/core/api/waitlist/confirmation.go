package waitlist

import (
	"context"
	"log"
	"time"

	ports "github.com/verboheit/vmlc/server/internal/ports/waitlist"
)

// Worker delivers claimed confirmations and leaves failures for lease-based retry.
type Worker struct {
	DB          ports.Database
	EmailSender ports.EmailSender
}

// DeliverNext processes one due confirmation and reports whether one was claimed.
func (w Worker) DeliverNext(ctx context.Context) bool {
	c, err := w.DB.ClaimConfirmation(ctx)
	if err != nil {
		log.Print("could not read the confirmation queue")
		return false
	}
	if c == nil {
		return false
	}
	if err := w.EmailSender.SendConfirmation(
		ctx,
		c.ConfirmationID,
		c.Email,
	); err != nil {
		log.Printf("confirmation delivery failed for entry %d", c.ID)
		return true
	}
	if err := w.DB.MarkConfirmationSent(ctx, c.ID); err != nil {
		log.Printf("could not record confirmation delivery for entry %d", c.ID)
	}
	return true
}

// Run polls the queue until ctx is canceled.
func (w Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		for i := 0; i < 25 && ctx.Err() == nil && w.DeliverNext(ctx); i++ {
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
