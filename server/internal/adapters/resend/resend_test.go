package resend

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSendConfirmation(t *testing.T) {
	calls := 0
	hc := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != http.MethodPost || r.URL.String() != endpoint {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		for key, want := range map[string]string{"Authorization": "Bearer secret", "Content-Type": "application/json", "Idempotency-Key": "vmlc-waitlist-confirmation/abc"} {
			if got := r.Header.Get(key); got != want {
				t.Errorf("%s = %q, want %q", key, got, want)
			}
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		want := map[string]string{
			"from":    "Verboheit <hello@example.com>",
			"to":      "person@example.com",
			"subject": "You're on the Verboheit waitlist",
			"text":    "You're on the waitlist for the Verboheit Mathematics Competition 4.0.\n\nRegistration opens on 4 January 2027. Visit https://github.com/verboheit/ for updates.\n\nIf you didn't request this, you can ignore this email.",
		}
		if len(body) != len(want) {
			t.Errorf("unexpected body: %#v", body)
		}
		for k, v := range want {
			if body[k] != v {
				t.Errorf("body[%q] = %q, want %q", k, body[k], v)
			}
		}
		return &http.Response{
			StatusCode: http.StatusAccepted,
			Body:       io.NopCloser(strings.NewReader("")),
			Header:     make(http.Header),
		}, nil
	})}
	c, err := NewClient(Config{APIKey: "secret", From: "Verboheit <hello@example.com>"}, hc)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := c.SendConfirmation(
			context.Background(),
			"abc",
			"person@example.com",
		); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 2 {
		t.Fatalf("calls = %d", calls)
	}
}

func TestConfig(t *testing.T) {
	for _, cfg := range []Config{{}, {APIKey: "key"}, {From: "a@example.com"}, {APIKey: "key", From: "bad"}} {
		if _, err := NewClient(cfg, nil); err == nil {
			t.Errorf("expected error for %#v", cfg)
		}
	}
	c, err := NewClient(Config{APIKey: "key", From: "a@example.com"}, nil)
	if err != nil || c.http.Timeout != 10*time.Second {
		t.Fatalf("client = %#v, error = %v", c, err)
	}
}

func TestFailureAndRedirect(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusInternalServerError, http.StatusTemporaryRedirect} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			calls := 0
			hc := &http.Client{
				Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					calls++
					return &http.Response{
						StatusCode: status,
						Header:     http.Header{"Location": []string{"https://example.com/"}},
						Body:       io.NopCloser(strings.NewReader("private provider detail")),
						Request:    r,
					}, nil
				}),
			}
			c, err := NewClient(Config{APIKey: "key", From: "a@example.com"}, hc)
			if err != nil {
				t.Fatal(err)
			}
			err = c.SendConfirmation(context.Background(), "id", "a@example.com")
			if err == nil || strings.Contains(err.Error(), "private provider detail") {
				t.Fatalf("unexpected error: %v", err)
			}
			if calls != 1 {
				t.Fatalf("redirect followed: %d calls", calls)
			}
		})
	}
}

func TestCanceledContext(t *testing.T) {
	c, err := NewClient(Config{APIKey: "key", From: "a@example.com"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.SendConfirmation(ctx, "id", "a@example.com"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
