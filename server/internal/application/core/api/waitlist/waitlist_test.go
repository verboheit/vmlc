package waitlist

import (
	"context"
	"errors"
	"testing"

	domain "github.com/verboheit/vmlc/server/internal/application/core/domain/waitlist"
	ports "github.com/verboheit/vmlc/server/internal/ports/waitlist"
)

type waitlistStore struct {
	ctx    context.Context
	signup domain.WaitlistSignup
	calls  int
	err    error
}

func (s *waitlistStore) JoinWaitlist(ctx context.Context, signup domain.WaitlistSignup) error {
	s.ctx, s.signup = ctx, signup
	s.calls++
	return s.err
}

var _ ports.WaitlistDB = (*waitlistStore)(nil)

func TestWaitlistJoin(t *testing.T) {
	store := &waitlistStore{}
	var service ports.WaitlistUseCase = Waitlist{DB: store}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	input := domain.WaitlistInput{
		Email:    " TEST@EXAMPLE.COM ",
		FullName: "  Ada Lovelace  ",
		Role:     domain.RoleStudent,
		Phone:    "020 7946 0958",
		Country:  "GB",
	}
	if err := service.JoinWaitlist(ctx, input); err != nil {
		t.Fatal(err)
	}
	if store.calls != 1 || store.ctx != ctx ||
		store.signup != (domain.WaitlistSignup{Email: "test@example.com", FullName: "Ada Lovelace", Role: domain.RoleStudent, Phone: "+442079460958"}) {
		t.Fatalf("unexpected store call: %+v", store)
	}
	input.Email = "bad"
	var validation *domain.ValidationError
	if err := service.JoinWaitlist(
		ctx,
		input,
	); !errors.As(err, &validation) ||
		validation.Code != domain.InvalidEmail {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if store.calls != 1 {
		t.Fatal("invalid signup reached store")
	}
	input.Email = "test@example.com"
	input.FullName = "  "
	if err := service.JoinWaitlist(
		ctx,
		input,
	); !errors.As(err, &validation) ||
		validation.Code != domain.InvalidFullName {
		t.Fatalf("unexpected name validation error: %v", err)
	}
	if store.calls != 1 {
		t.Fatal("invalid name reached store")
	}
	input.FullName = "Ada Lovelace"
	store.err = errors.New("store unavailable")
	input.Email = "test@example.com"
	if err := service.JoinWaitlist(ctx, input); !errors.Is(err, store.err) {
		t.Fatalf("store error lost: %v", err)
	}
}
