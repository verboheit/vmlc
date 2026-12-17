//go:build e2e

package waitlist

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	postgrescontainer "github.com/testcontainers/testcontainers-go/modules/postgres"
	domain "github.com/verboheit/vmlc/server/internal/application/core/domain/waitlist"
)

func testAdapter(t *testing.T) (*Adapter, *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	container, err := postgrescontainer.Run(ctx, "postgres:16-alpine",
		postgrescontainer.WithDatabase("waitlist"),
		postgrescontainer.WithUsername("waitlist"),
		postgrescontainer.WithPassword("waitlist"),
		postgrescontainer.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	url, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate migration")
	}
	migrations, err := filepath.Glob(filepath.Join(filepath.Dir(file), "../../../../migrations/*.up.sql"))
	if err != nil || len(migrations) == 0 {
		t.Fatalf("find migrations: %v", err)
	}
	for _, path := range migrations {
		migration, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(migration)); err != nil {
			t.Fatalf("apply migration %s: %v", path, err)
		}

	}

	return NewAdapter(pool), pool
}

func TestWaitlistQueue(t *testing.T) {
	s, pool := testAdapter(t)
	ctx := context.Background()
	signup := domain.WaitlistSignup{Email: "student@example.com", FullName: "Ada Lovelace", Role: "student"}
	if err := s.JoinWaitlist(ctx, signup); err != nil {
		t.Fatal(err)
	}
	if err := s.JoinWaitlist(ctx, domain.WaitlistSignup{Email: signup.Email, FullName: "Changed Name", Role: "parent_guardian", Phone: "changed"}); err != nil {
		t.Fatal(err)
	}
	var count int
	var fullName, role, phone string
	if err := pool.QueryRow(ctx, "SELECT count(*), min(full_name), min(role), min(phone) FROM waitlist").Scan(&count, &fullName, &role, &phone); err != nil {
		t.Fatal(err)
	}
	if count != 1 || fullName != signup.FullName || role != "student" || phone != "" {
		t.Fatalf("duplicate changed signup: %d %q %q %q", count, fullName, role, phone)
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM waitlist_welcome_email_delivery").Scan(&count); err != nil || count != 1 {
		t.Fatalf("duplicate created additional welcome email: count=%d err=%v", count, err)
	}
	// A failed delivery insert must roll back the associated signup.
	if _, err := pool.Exec(ctx, "ALTER TABLE waitlist_welcome_email_delivery ADD CONSTRAINT reject_delivery CHECK (false) NOT VALID"); err != nil {
		t.Fatal(err)
	}
	if err := s.JoinWaitlist(ctx, domain.WaitlistSignup{Email: "rollback@example.com", FullName: "Rollback", Role: domain.RoleStudent}); err == nil {
		t.Fatal("expected delivery insertion failure")
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM waitlist WHERE email = $1", "rollback@example.com").Scan(&count); err != nil || count != 0 {
		t.Fatalf("signup was not rolled back: count=%d err=%v", count, err)
	}
	if _, err := pool.Exec(ctx, "ALTER TABLE waitlist_welcome_email_delivery DROP CONSTRAINT reject_delivery"); err != nil {
		t.Fatal(err)
	}
	if err := s.JoinWaitlist(ctx, domain.WaitlistSignup{Email: "delete@example.com", FullName: "Delete", Role: domain.RoleStudent}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM waitlist WHERE email = $1", "delete@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM waitlist_welcome_email_delivery").Scan(&count); err != nil || count != 1 {
		t.Fatalf("deleting signup did not remove its delivery: count=%d err=%v", count, err)
	}

	// Simultaneous workers must not claim the same due entry.
	const workers = 12
	results := make(chan *domain.PendingWelcomeEmail, workers)
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); c, err := s.ClaimWelcomeEmail(ctx); results <- c; errs <- err }()
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var first *domain.PendingWelcomeEmail
	for c := range results {
		if c != nil {
			if first != nil {
				t.Fatal("entry claimed more than once")
			}
			first = c
		}
	}
	if first == nil || first.Email != signup.Email || first.FullName != signup.FullName || first.Role != signup.Role {
		t.Fatalf("unexpected claim: %+v", first)
	}
	if _, err := uuid.Parse(first.DeliveryID); err != nil {
		t.Fatalf("invalid delivery UUID %q: %v", first.DeliveryID, err)
	}
	if _, err := pool.Exec(ctx, "UPDATE waitlist_welcome_email_delivery SET next_attempt_at = CURRENT_TIMESTAMP"); err != nil {
		t.Fatal(err)
	}
	retry, err := s.ClaimWelcomeEmail(ctx)
	if err != nil || retry == nil || *retry != *first {
		t.Fatalf("retry = %+v, error = %v; want %+v", retry, err, first)
	}
	if err := s.MarkWelcomeEmailSent(ctx, retry.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "UPDATE waitlist_welcome_email_delivery SET next_attempt_at = CURRENT_TIMESTAMP"); err != nil {
		t.Fatal(err)
	}
	if c, err := s.ClaimWelcomeEmail(ctx); err != nil || c != nil {
		t.Fatalf("sent entry claimed: %+v, %v", c, err)
	}
}
