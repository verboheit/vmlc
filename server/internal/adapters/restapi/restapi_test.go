package restapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/nyaruka/phonenumbers"
	domain "github.com/verboheit/vmlc/server/internal/application/core/domain/waitlist"
)

type waitlistFake struct {
	calls int
	input domain.WaitlistInput
	ctx   context.Context
	err   error
}

func (f *waitlistFake) JoinWaitlist(ctx context.Context, input domain.WaitlistInput) error {
	f.calls++
	f.ctx = ctx
	f.input = input
	return f.err
}

func checkMessage(t *testing.T, w *httptest.ResponseRecorder, status int, message string) {
	t.Helper()
	if w.Code != status {
		t.Errorf("status = %d, want %d; body: %s", w.Code, status, w.Body.String())
	}
	if got := w.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q", got)
	}
	var got struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	if got.Message != message {
		t.Errorf("message = %q, want %q", got.Message, message)
	}
}

func TestJoinWaitlistMapsInput(t *testing.T) {
	tests := []struct {
		name, body, contentType string
		want                    domain.WaitlistInput
	}{
		{
			"all fields",
			`{"email":" User@example.com ","fullName":" Ada Lovelace ","role":"student","phone":" 123 ","country":"GB"}`,
			"application/json; charset=utf-8",
			domain.WaitlistInput{
				Email:    " User@example.com ",
				FullName: " Ada Lovelace ",
				Role:     domain.RoleStudent,
				Phone:    " 123 ",
				Country:  "GB",
			},
		},
		{
			"optional fields omitted",
			`{"email":"a@example.com","fullName":"Ada Lovelace","role":"parent_guardian"}`,
			"application/json",
			domain.WaitlistInput{
				Email:    "a@example.com",
				FullName: "Ada Lovelace",
				Role:     domain.RoleParentGuardian,
			},
		},
		{
			"optional fields null",
			`{"email":"a@example.com","fullName":"Ada Lovelace","role":"student","phone":null,"country":null}`,
			"application/json",
			domain.WaitlistInput{
				Email:    "a@example.com",
				FullName: "Ada Lovelace",
				Role:     domain.RoleStudent,
			},
		},
		{"top-level null", `null`, "application/json", domain.WaitlistInput{}},
		{
			"body at limit",
			`{}` + strings.Repeat(" ", 4094),
			"application/json",
			domain.WaitlistInput{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &waitlistFake{}
			type contextKey struct{}
			ctx := context.WithValue(context.Background(), contextKey{}, "request marker")
			req := httptest.NewRequest(http.MethodPost, "/api/waitlist", strings.NewReader(tt.body)).
				WithContext(ctx)
			req.Header.Set("Content-Type", tt.contentType)
			req.Header.Set("Origin", "https://example.com")
			req.Header.Set("X-VMLC-CSRF", "1")
			w := httptest.NewRecorder()
			New(
				Dependencies{
					UseCases:       UseCases{Waitlist: fake},
					TrustedOrigins: []string{"https://example.com"},
				},
			).Handler().
				ServeHTTP(w, req)
			checkMessage(t, w, http.StatusAccepted, "You’re on the waitlist.")
			if fake.calls != 1 || fake.input != tt.want {
				t.Errorf("calls = %d, input = %+v; want 1, %+v", fake.calls, fake.input, tt.want)
			}
			if fake.ctx == nil || fake.ctx.Value(contextKey{}) != "request marker" {
				t.Error("request context not passed to waitlist port")
			}
		})
	}
}

func TestJoinWaitlistRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name, contentType, body string
		status                  int
		message                 string
	}{
		{
			"missing content type",
			"",
			`{}`,
			http.StatusForbidden,
			"This request is not allowed. Reload the page and try again.",
		},
		{
			"wrong content type",
			"text/plain",
			`{}`,
			http.StatusForbidden,
			"This request is not allowed. Reload the page and try again.",
		},
		{
			"malformed content type",
			"application/json; charset",
			`{}`,
			http.StatusForbidden,
			"This request is not allowed. Reload the page and try again.",
		},
		{
			"empty body",
			"application/json",
			"",
			http.StatusBadRequest,
			"Check your details and try again.",
		},
		{
			"malformed JSON",
			"application/json",
			`{"email":`,
			http.StatusBadRequest,
			"Check your details and try again.",
		},
		{
			"unknown field",
			"application/json",
			`{"extra":true}`,
			http.StatusBadRequest,
			"Check your details and try again.",
		},
		{
			"wrong type",
			"application/json",
			`{"email":42}`,
			http.StatusBadRequest,
			"Check your details and try again.",
		},
		{
			"multiple values",
			"application/json",
			`{} {}`,
			http.StatusBadRequest,
			"Check your details and try again.",
		},
		{
			"trailing garbage",
			"application/json",
			`{} garbage`,
			http.StatusBadRequest,
			"Check your details and try again.",
		},
		{
			"oversized body",
			"application/json",
			`{"email":"` + strings.Repeat("a", 4096) + `"}`,
			http.StatusBadRequest,
			"Check your details and try again.",
		},
		{
			"oversized trailing whitespace",
			"application/json",
			`{}` + strings.Repeat(" ", 4095),
			http.StatusBadRequest,
			"Check your details and try again.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &waitlistFake{}
			req := httptest.NewRequest(http.MethodPost, "/api/waitlist", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			req.Header.Set("Origin", "https://example.com")
			req.Header.Set("X-VMLC-CSRF", "1")
			w := httptest.NewRecorder()
			New(
				Dependencies{
					UseCases:       UseCases{Waitlist: fake},
					TrustedOrigins: []string{"https://example.com"},
				},
			).Handler().
				ServeHTTP(w, req)
			checkMessage(t, w, tt.status, tt.message)
			if fake.calls != 0 {
				t.Errorf("port called %d times, want 0", fake.calls)
			}
		})
	}
}

func TestValidateWaitlistRequestContentType(t *testing.T) {
	for _, contentType := range []string{"", "text/plain", "application/json; charset"} {
		t.Run(contentType, func(t *testing.T) {
			called := false
			handler := New(
				Dependencies{},
			).validateWaitlistRequest(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
			req := httptest.NewRequest(http.MethodPost, "/api/waitlist", strings.NewReader(`{}`))
			req.Header.Set("Content-Type", contentType)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			checkMessage(t, w, http.StatusUnsupportedMediaType, "Send signup details as JSON.")
			if called {
				t.Error("next handler called")
			}
		})
	}
}

func TestHandlerRejectsCSRFBeforeWaitlist(t *testing.T) {
	for _, tt := range []struct {
		name, origin, token string
	}{
		{"missing origin", "", "1"},
		{"untrusted origin", "https://evil.example", "1"},
		{"missing token", "https://example.com", ""},
		{"invalid token", "https://example.com", "invalid"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := &waitlistFake{}
			req := httptest.NewRequest(
				http.MethodPost,
				"/api/waitlist",
				strings.NewReader(`{"email":"a@example.com","role":"student"}`),
			)
			req.Header.Set("Content-Type", "application/json")
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.token != "" {
				req.Header.Set("X-VMLC-CSRF", tt.token)
			}
			w := httptest.NewRecorder()
			New(
				Dependencies{
					UseCases:       UseCases{Waitlist: fake},
					TrustedOrigins: []string{"https://example.com"},
				},
			).Handler().
				ServeHTTP(w, req)
			checkMessage(
				t,
				w,
				http.StatusForbidden,
				"This request is not allowed. Reload the page and try again.",
			)
			if fake.calls != 0 {
				t.Errorf("port called %d times, want 0", fake.calls)
			}
		})
	}
}

func TestJoinWaitlistPortErrors(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{
			"validation",
			&domain.ValidationError{Code: domain.InvalidEmail},
			http.StatusBadRequest,
			"Enter a valid email address.",
		},
		{
			"wrapped validation",
			fmt.Errorf("validate: %w", &domain.ValidationError{Code: domain.InvalidPhoneRegion}),
			http.StatusBadRequest,
			"Enter a valid phone number for the country you selected.",
		},
		{
			"persistence",
			errors.New("database secret"),
			http.StatusServiceUnavailable,
			"We couldn’t save your signup. Please try again.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &waitlistFake{err: tt.err}
			req := httptest.NewRequest(
				http.MethodPost,
				"/api/waitlist",
				strings.NewReader(`{"email":"a@example.com","role":"student"}`),
			)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", "https://example.com")
			req.Header.Set("X-VMLC-CSRF", "1")
			w := httptest.NewRecorder()
			New(
				Dependencies{
					UseCases:       UseCases{Waitlist: fake},
					TrustedOrigins: []string{"https://example.com"},
				},
			).Handler().
				ServeHTTP(w, req)
			checkMessage(t, w, tt.status, tt.message)
			if fake.calls != 1 {
				t.Errorf("port called %d times, want 1", fake.calls)
			}
		})
	}
}

func TestCountries(t *testing.T) {
	fake := &waitlistFake{}
	w := httptest.NewRecorder()
	New(
		Dependencies{
			UseCases:       UseCases{Waitlist: fake},
			TrustedOrigins: []string{"https://example.com"},
		},
	).Handler().
		ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/waitlist/countries", nil))
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := w.Header().Get("Cache-Control"); got != "public, max-age=86400" {
		t.Errorf("Cache-Control = %q", got)
	}
	var got map[string]int
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid countries JSON: %v", err)
	}
	want := make(map[string]int)
	for region := range phonenumbers.GetSupportedRegions() {
		want[region] = phonenumbers.GetCountryCodeForRegion(region)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("countries do not match supported regions")
	}
	if got["GB"] != 44 || got["US"] != 1 {
		t.Errorf("unexpected calling codes: GB=%d US=%d", got["GB"], got["US"])
	}
	if fake.calls != 0 {
		t.Errorf("port called %d times, want 0", fake.calls)
	}
}

func TestAPIOnlyAndCORS(t *testing.T) {
	handler := New(
		Dependencies{
			UseCases:       UseCases{Waitlist: &waitlistFake{}},
			TrustedOrigins: []string{"https://example.com"},
		},
	).Handler()
	for _, path := range []string{"/", "/waitlist", "/register"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", path, rec.Code)
		}
	}
	req := httptest.NewRequest(http.MethodOptions, "/api/waitlist", nil)
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "content-type")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent ||
		rec.Header().Get("Access-Control-Allow-Origin") != "https://example.com" {
		t.Fatalf("preflight: %d %v", rec.Code, rec.Header())
	}
}

func TestRateLimitThroughAPI(t *testing.T) {
	limiter, err := NewWaitlistRateLimiter(
		RateLimitPolicy{Limit: 1, Window: time.Minute, MaxClients: 10},
	)
	if err != nil {
		t.Fatal(err)
	}
	fake := &waitlistFake{}
	handler := New(
		Dependencies{
			UseCases:       UseCases{Waitlist: fake},
			TrustedOrigins: []string{"https://example.com"},
			RateLimiters:   []HTTPMiddleware{limiter},
		},
	).Handler()
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(
			http.MethodPost,
			"/api/waitlist",
			strings.NewReader(`{"email":"a@example.com","fullName":"Ada","role":"student"}`),
		)
		req.Header.Set("Origin", "https://example.com")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-VMLC-CSRF", "1")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if i == 1 &&
			(rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" || rec.Header().Get("Access-Control-Allow-Origin") != "https://example.com" || rec.Header().Get("X-Request-ID") == "") {
			t.Fatalf("rate-limited response: %d %v", rec.Code, rec.Header())
		}
	}
	if fake.calls != 1 {
		t.Fatalf("use case called %d times", fake.calls)
	}
}
