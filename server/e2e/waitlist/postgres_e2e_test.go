//go:build e2e

package waitlist_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	postgrescontainer "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/verboheit/vmlc/server/internal/adapters/postgres"
	"github.com/verboheit/vmlc/server/internal/adapters/resend"
	"github.com/verboheit/vmlc/server/internal/adapters/restapi"
	api "github.com/verboheit/vmlc/server/internal/application/core/api/waitlist"
)

const origin = "https://example.com"

func TestPostgresHTTPAndConfirmation(t *testing.T) {
	ctx := context.Background()
	container, err := postgrescontainer.Run(ctx, "postgres:16-alpine", postgrescontainer.WithDatabase("waitlist"), postgrescontainer.WithUsername("waitlist"), postgrescontainer.WithPassword("waitlist"), postgrescontainer.BasicWaitStrategies())
	if err != nil {
		t.Fatal(err)
	}
	testcontainers.CleanupContainer(t, container)
	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate migrations")
	}
	migrations, err := filepath.Glob(filepath.Join(filepath.Dir(file), "../../migrations/*.up.sql"))
	if err != nil || len(migrations) == 0 {
		t.Fatalf("find migrations: %v", err)
	}
	for _, path := range migrations {
		sql, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = pool.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("apply %s: %v", path, err)
		}
	}
	db, err := postgres.NewAdapter(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	handler := func(limit int) http.Handler {
		limiter, err := restapi.NewWaitlistRateLimiter(restapi.RateLimitPolicy{Limit: limit, Window: time.Hour, MaxClients: 10})
		if err != nil {
			t.Fatal(err)
		}
		return restapi.New(restapi.Dependencies{UseCases: restapi.UseCases{Waitlist: api.Waitlist{DB: db.Waitlist()}}, TrustedOrigins: []string{origin}, RateLimiters: []restapi.HTTPMiddleware{limiter}}).Handler()
	}
	server := httptest.NewServer(handler(100))
	defer server.Close()
	request := func(method, body, requestOrigin, csrf string, extra http.Header) *http.Response {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+"/api/waitlist", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if requestOrigin != "" {
			req.Header.Set("Origin", requestOrigin)
		}
		if csrf != "" {
			req.Header.Set("X-VMLC-CSRF", csrf)
		}
		for k, values := range extra {
			req.Header[k] = values
		}
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		return resp
	}
	signup := `{"email":"PARENT@example.com","fullName":"  Parent Name  ","role":"parent_guardian","phone":"0803 123 4567","country":"NG"}`
	for _, tc := range []struct {
		body, origin, csrf string
		status             int
	}{
		{signup, origin, "1", 202},
		{`{"email":"parent@example.com","fullName":"Changed","role":"student"}`, origin, "1", 202},
		{`{"email":"invalid","fullName":"Bad","role":"student"}`, origin, "1", 400},
		{signup, origin, "", 403},
		{signup, "https://evil.example", "1", 403},
	} {
		resp := request("POST", tc.body, tc.origin, tc.csrf, nil)
		if resp.StatusCode != tc.status {
			t.Errorf("POST %s: status %d, want %d", tc.body, resp.StatusCode, tc.status)
		}
		if tc.origin == origin && resp.Header.Get("Access-Control-Allow-Origin") != origin {
			t.Error("missing trusted CORS origin")
		}
		if tc.origin != origin && resp.Header.Get("Access-Control-Allow-Origin") != "" {
			t.Error("untrusted CORS origin allowed")
		}
	}
	preflight := http.Header{"Access-Control-Request-Method": {"POST"}, "Access-Control-Request-Headers": {"content-type, x-vmlc-csrf"}}
	if resp := request("OPTIONS", "", origin, "", preflight); resp.StatusCode != 204 || resp.Header.Get("Access-Control-Allow-Origin") != origin {
		t.Errorf("trusted preflight: %d %v", resp.StatusCode, resp.Header)
	}
	if resp := request("OPTIONS", "", "https://evil.example", "", preflight); resp.StatusCode != 403 || resp.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("untrusted preflight: %d %v", resp.StatusCode, resp.Header)
	}
	var count int
	var email, name, role, phone, confirmationID string
	if err := pool.QueryRow(ctx, `SELECT count(*), min(w.email), min(w.full_name), min(w.role), min(w.phone), min(d.delivery_id::text) FROM waitlist w JOIN waitlist_welcome_email_delivery d ON d.waitlist_id = w.id`).Scan(&count, &email, &name, &role, &phone, &confirmationID); err != nil {
		t.Fatal(err)
	}
	if count != 1 || email != "parent@example.com" || name != "Parent Name" || role != "parent_guardian" || phone != "+2348031234567" {
		t.Fatalf("persisted: %d %q %q %q %q %q", count, email, name, role, phone, confirmationID)
	}

	if _, err := uuid.Parse(confirmationID); err != nil {
		t.Fatalf("invalid confirmation UUID %q: %v", confirmationID, err)
	}

	t.Run("rate limit", func(t *testing.T) {
		limited := httptest.NewServer(handler(1))
		defer limited.Close()
		for i, want := range []int{202, 429} {
			req, _ := http.NewRequest("POST", limited.URL+"/api/waitlist", strings.NewReader(signup))
			req.Header.Set("Origin", origin)
			req.Header.Set("X-VMLC-CSRF", "1")
			req.Header.Set("Content-Type", "application/json")
			resp, err := limited.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != want || (i == 1 && resp.Header.Get("Retry-After") == "") {
				t.Fatalf("request %d: %d, headers %v", i, resp.StatusCode, resp.Header)
			}
		}
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM waitlist").Scan(&count); err != nil || count != 1 {
			t.Fatalf("count after rate limit: %d, %v", count, err)
		}
	})

	t.Run("confirmation retry", func(t *testing.T) {
		type call struct {
			key, authorization, method, path string
			payload                          map[string]string
		}
		var calls []call
		fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := call{key: r.Header.Get("Idempotency-Key"), authorization: r.Header.Get("Authorization"), method: r.Method, path: r.URL.Path}
			if err := json.NewDecoder(r.Body).Decode(&c.payload); err != nil {
				t.Errorf("decode email: %v", err)
			}
			calls = append(calls, c)
			if len(calls) == 1 {
				w.WriteHeader(500)
				return
			}
			w.WriteHeader(200)
		}))
		defer fake.Close()
		target, err := url.Parse(fake.URL)
		if err != nil {
			t.Fatal(err)
		}
		sender, err := resend.NewClient(resend.Config{APIKey: "test-key", From: "test@example.com"}, &http.Client{Transport: rewriteTransport{target: target, base: http.DefaultTransport}})
		if err != nil {
			t.Fatal(err)
		}
		worker := api.Worker{DB: db.Waitlist(), EmailSender: sender}
		if !worker.DeliverNext(ctx) {
			t.Fatal("expected first claim")
		}
		var sent, leased bool
		if err := pool.QueryRow(ctx, "SELECT sent_at IS NOT NULL, next_attempt_at > CURRENT_TIMESTAMP FROM waitlist_welcome_email_delivery").Scan(&sent, &leased); err != nil || sent || !leased {
			t.Fatalf("after failure: sent=%v leased=%v err=%v", sent, leased, err)
		}
		if worker.DeliverNext(ctx) {
			t.Fatal("leased confirmation immediately retried")
		}
		if _, err := pool.Exec(ctx, "UPDATE waitlist_welcome_email_delivery SET next_attempt_at = CURRENT_TIMESTAMP"); err != nil {
			t.Fatal(err)
		}
		if !worker.DeliverNext(ctx) {
			t.Fatal("expected retry")
		}
		if err := pool.QueryRow(ctx, "SELECT sent_at IS NOT NULL FROM waitlist_welcome_email_delivery").Scan(&sent); err != nil || !sent {
			t.Fatalf("after success: sent=%v err=%v", sent, err)
		}
		if _, err := pool.Exec(ctx, "UPDATE waitlist_welcome_email_delivery SET next_attempt_at = CURRENT_TIMESTAMP"); err != nil {
			t.Fatal(err)
		}
		if worker.DeliverNext(ctx) {
			t.Fatal("sent confirmation claimed again")
		}
		if len(calls) != 2 {
			t.Fatalf("got %d email calls", len(calls))
		}
		for _, c := range calls {
			if c.key != "vmlc-waitlist-confirmation/"+confirmationID || c.authorization != "Bearer test-key" || c.method != "POST" || c.path != "/emails" || c.payload["to"] != email || c.payload["from"] != "test@example.com" || c.payload["subject"] == "" || c.payload["text"] == "" {
				t.Errorf("unexpected email request: %+v", c)
			}
			if !strings.HasPrefix(c.payload["text"], "Dear Parent Name,\n\n") ||
				!strings.Contains(c.payload["text"], "Thank you for supporting a student's interest in mathematics.") {
				t.Error("confirmation did not use the original signup's name and role")
			}
		}
		if calls[0].payload["text"] != calls[1].payload["text"] || calls[0].payload["subject"] != calls[1].payload["subject"] {
			t.Error("retry changed message")
		}
	})
}

type rewriteTransport struct {
	target *url.URL
	base   http.RoundTripper
}

func (t rewriteTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	clone := r.Clone(r.Context())
	u := *r.URL
	u.Scheme, u.Host = t.target.Scheme, t.target.Host
	clone.URL = &u
	clone.Host = t.target.Host
	return t.base.RoundTrip(clone)
}
