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

func testStore(t *testing.T) *Store {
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
	s := NewStore(pool)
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
		if _, err := s.DB.Exec(ctx, string(migration)); err != nil {
			t.Fatalf("apply migration %s: %v", path, err)
		}

	}

	return s
}

func TestWaitlistQueue(t *testing.T) {
	s := testStore(t)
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
	if err := s.DB.QueryRow(ctx, "SELECT count(*), min(full_name), min(role), min(phone) FROM waitlist").Scan(&count, &fullName, &role, &phone); err != nil {
		t.Fatal(err)
	}
	if count != 1 || fullName != signup.FullName || role != "student" || phone != "" {
		t.Fatalf("duplicate changed signup: %d %q %q %q", count, fullName, role, phone)
	}

	// Simultaneous workers must not claim the same due entry.
	const workers = 12
	results := make(chan *domain.Confirmation, workers)
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); c, err := s.ClaimConfirmation(ctx); results <- c; errs <- err }()
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var first *domain.Confirmation
	for c := range results {
		if c != nil {
			if first != nil {
				t.Fatal("entry claimed more than once")
			}
			first = c
		}
	}
	if first == nil || first.Email != signup.Email {
		t.Fatalf("unexpected claim: %+v", first)
	}
	if _, err := uuid.Parse(first.ConfirmationID); err != nil {
		t.Fatalf("invalid confirmation UUID %q: %v", first.ConfirmationID, err)
	}
	if _, err := s.DB.Exec(ctx, "UPDATE waitlist SET next_confirmation_at = CURRENT_TIMESTAMP"); err != nil {
		t.Fatal(err)
	}
	retry, err := s.ClaimConfirmation(ctx)
	if err != nil || retry == nil || *retry != *first {
		t.Fatalf("retry = %+v, error = %v; want %+v", retry, err, first)
	}
	if err := s.MarkConfirmationSent(ctx, retry.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(ctx, "UPDATE waitlist SET next_confirmation_at = CURRENT_TIMESTAMP"); err != nil {
		t.Fatal(err)
	}
	if c, err := s.ClaimConfirmation(ctx); err != nil || c != nil {
		t.Fatalf("sent entry claimed: %+v, %v", c, err)
	}
}
