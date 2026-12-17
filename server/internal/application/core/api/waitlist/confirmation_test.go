package waitlist

import (
	"context"
	"errors"
	"testing"

	domain "github.com/verboheit/vmlc/server/internal/application/core/domain/waitlist"
	ports "github.com/verboheit/vmlc/server/internal/ports/waitlist"
)

type confirmationStore struct {
	waitlistStore
	confirmation  *domain.Confirmation
	claimed, sent bool
	claimErr      error
}

var _ ports.Database = (*confirmationStore)(nil)

func (s *confirmationStore) ClaimConfirmation(context.Context) (*domain.Confirmation, error) {
	if s.claimErr != nil {
		return nil, s.claimErr
	}
	if s.confirmation == nil || s.claimed || s.sent {
		return nil, nil
	}
	s.claimed = true
	return s.confirmation, nil
}

func (s *confirmationStore) MarkConfirmationSent(_ context.Context, id int64) error {
	if s.confirmation == nil || s.confirmation.ID != id {
		return errors.New("unexpected ID")
	}
	s.sent = true
	return nil
}

type confirmationSender struct {
	err             error
	ids, recipients []string
}

func (s *confirmationSender) SendConfirmation(_ context.Context, id, recipient string) error {
	s.ids = append(s.ids, id)
	s.recipients = append(s.recipients, recipient)
	return s.err
}

func TestConfirmationRetry(t *testing.T) {
	db := &confirmationStore{
		confirmation: &domain.Confirmation{
			ID:             1,
			Email:          "student@example.com",
			ConfirmationID: "stable-id",
		},
	}
	emailSender := &confirmationSender{err: errors.New("provider unavailable")}
	worker := Worker{DB: db, EmailSender: emailSender}
	ctx := context.Background()
	if !worker.DeliverNext(ctx) || worker.DeliverNext(ctx) || db.sent {
		t.Fatal("failed delivery should defer retry")
	}
	db.claimed = false // Simulate the lease expiring.
	emailSender.err = nil
	if !worker.DeliverNext(ctx) || worker.DeliverNext(ctx) || !db.sent {
		t.Fatal("successful delivery should clear the entry from the queue")
	}
	if len(emailSender.ids) != 2 || emailSender.ids[0] != "stable-id" || emailSender.ids[1] != emailSender.ids[0] ||
		emailSender.recipients[0] != "student@example.com" ||
		emailSender.recipients[1] != emailSender.recipients[0] {
		t.Fatal("unexpected recipient or confirmation ID across retries")
	}
}

func TestConfirmationClaimError(t *testing.T) {
	store := &confirmationStore{claimErr: errors.New("unavailable")}
	sender := &confirmationSender{}
	if (Worker{DB: store, EmailSender: sender}).DeliverNext(context.Background()) ||
		len(sender.ids) != 0 {
		t.Fatal("claim error should stop processing")
	}
}
