package waitlist

import (
	"context"
	"log"
	"time"

	email "github.com/verboheit/vmlc/server/internal/ports/email"
	ports "github.com/verboheit/vmlc/server/internal/ports/waitlist"
)

// Worker sends claimed welcome emails and leaves failures for lease-based retry.
type Worker struct {
	DB          ports.WelcomeEmailDB
	EmailSender email.Sender
}

// DeliverNext processes one due welcome email and reports whether one was claimed.
func (w Worker) DeliverNext(ctx context.Context) bool {
	c, err := w.DB.ClaimWelcomeEmail(ctx)
	if err != nil {
		log.Print("could not read the welcome email queue")
		return false
	}
	if c == nil {
		return false
	}
	if sendErr := w.EmailSender.SendEmail(ctx, renderWelcomeEmail(*c)); sendErr != nil {
		log.Printf("welcome email submission failed for entry %d", c.ID)
		return true
	}
	if markErr := w.DB.MarkWelcomeEmailSent(ctx, c.ID); markErr != nil {
		log.Printf("could not record welcome email submission for entry %d", c.ID)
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
