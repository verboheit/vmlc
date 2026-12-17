package waitlist

import (
	"context"
	"errors"
	"strings"
	"testing"

	domain "github.com/verboheit/vmlc/server/internal/application/core/domain/waitlist"
	"github.com/verboheit/vmlc/server/internal/ports/email"
	ports "github.com/verboheit/vmlc/server/internal/ports/waitlist"
)

type welcomeEmailStore struct {
	pending       *domain.PendingWelcomeEmail
	claimed, sent bool
	claimErr      error
}

var _ ports.WelcomeEmailDB = (*welcomeEmailStore)(nil)

func (s *welcomeEmailStore) ClaimWelcomeEmail(
	context.Context,
) (*domain.PendingWelcomeEmail, error) {
	if s.claimErr != nil {
		return nil, s.claimErr
	}
	if s.pending == nil || s.claimed || s.sent {
		return nil, nil
	}
	s.claimed = true
	return s.pending, nil
}

func (s *welcomeEmailStore) MarkWelcomeEmailSent(_ context.Context, id int64) error {
	if s.pending == nil || s.pending.ID != id {
		return errors.New("unexpected ID")
	}
	s.sent = true
	return nil
}

type welcomeEmailSender struct {
	err      error
	messages []email.Message
}

func (s *welcomeEmailSender) SendEmail(_ context.Context, message email.Message) error {
	s.messages = append(s.messages, message)
	return s.err
}

func TestWelcomeEmailRetry(t *testing.T) {
	db := &welcomeEmailStore{
		pending: &domain.PendingWelcomeEmail{
			ID:         1,
			Email:      "student@example.com",
			FullName:   "Ada Example",
			Role:       domain.RoleStudent,
			DeliveryID: "stable-id",
		},
	}
	emailSender := &welcomeEmailSender{err: errors.New("provider unavailable")}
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
	if len(emailSender.messages) != 2 ||
		emailSender.messages[0] != emailSender.messages[1] ||
		emailSender.messages[0].To != "student@example.com" ||
		emailSender.messages[0].SendKey != "vmlc-waitlist-confirmation/stable-id" {
		t.Fatal("unexpected message or send key across retries")
	}
}

func TestWelcomeEmailClaimError(t *testing.T) {
	store := &welcomeEmailStore{claimErr: errors.New("unavailable")}
	sender := &welcomeEmailSender{}
	if (Worker{DB: store, EmailSender: sender}).DeliverNext(context.Background()) ||
		len(sender.messages) != 0 {
		t.Fatal("claim error should stop processing")
	}
}

func TestRenderWelcomeEmail(t *testing.T) {
	for _, tc := range []struct {
		name string
		role domain.Role
		want string
	}{
		{"student", domain.RoleStudent, "We're excited that you're interested in taking part."},
		{"parent guardian", domain.RoleParentGuardian, "Thank you for supporting a student's interest in mathematics."},
		{"unknown", domain.Role("unknown"), "We're glad you're interested in the competition."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			message := renderWelcomeEmail(domain.PendingWelcomeEmail{
				DeliveryID: "id", Email: "a@example.com", FullName: "Chidi Okafor", Role: tc.role,
			})
			if message.To != "a@example.com" || message.Subject != "You're on the Verboheit waitlist" ||
				message.SendKey != "vmlc-waitlist-confirmation/id" ||
				!strings.HasPrefix(message.Text, "Dear Chidi Okafor,\n\n") ||
				!strings.Contains(message.Text, tc.want) ||
				!strings.Contains(message.Text, "https://verboheit.org/") {
				t.Errorf("unexpected welcome email message: %+v", message)
			}
		})
	}
}
