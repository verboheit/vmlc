package waitlist_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/verboheit/vmlc/server/internal/adapters/restapi"
	api "github.com/verboheit/vmlc/server/internal/application/core/api/waitlist"
	domain "github.com/verboheit/vmlc/server/internal/application/core/domain/waitlist"
	ports "github.com/verboheit/vmlc/server/internal/ports/waitlist"
)

type fakeStore struct {
	entries map[string]domain.WaitlistSignup
	joinErr error
}

var _ ports.WaitlistDB = (*fakeStore)(nil)

func (s *fakeStore) JoinWaitlist(_ context.Context, entry domain.WaitlistSignup) error {
	if s.joinErr != nil {
		return s.joinErr
	}
	if _, ok := s.entries[entry.Email]; !ok {
		s.entries[entry.Email] = entry
	}
	return nil
}

func TestJoinWaitlist(t *testing.T) {
	db := &fakeStore{entries: make(map[string]domain.WaitlistSignup)}
	handler := restapi.New(restapi.Dependencies{UseCases: restapi.UseCases{Waitlist: api.Waitlist{DB: db}}, TrustedOrigins: []string{"https://example.com"}}).
		Handler()
	for _, tc := range []struct {
		body string
		code int
	}{
		{`{"email":"student@example.com","fullName":"  Student Name  ","role":"student"}`, 202},
		{`{"email":"parent@example.com","fullName":"Parent Name","role":"parent_guardian","phone":"0803 123 4567","country":"NG"}`, 202},
		{`{"email":"PARENT@example.com","fullName":"Duplicate Name","role":"student"}`, 202},
		{`{"email":"uk@example.com","fullName":"UK Name","role":"student","phone":"020 7946 0958","country":"GB"}`, 202},
		{`{"email":"bad@example.com","fullName":"Bad Phone","role":"student","phone":"123","country":"NG"}`, 400},
		{`{"email":"student@example.com","fullName":"Student Name"}`, 400},
		{`{"email":"missing@example.com","role":"student"}`, 400},
		{`{"email":"snake@example.com","full_name":"Snake Name","role":"student"}`, 400},
		{`{"email":"blank@example.com","fullName":"   ","role":"student"}`, 400},
		{`{"email":"invalid","fullName":"Invalid Email","role":"student"}`, 400},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/waitlist", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://example.com")
		req.Header.Set("X-VMLC-CSRF", "1")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, req)
		if recorder.Code != tc.code {
			t.Errorf(
				"signup %s: got %d, want %d (%s)",
				tc.body,
				recorder.Code,
				tc.code,
				recorder.Body,
			)
		}
	}
	for email, want := range map[string]struct {
		role        domain.Role
		phone, name string
	}{
		"parent@example.com":  {domain.RoleParentGuardian, "+2348031234567", "Parent Name"},
		"student@example.com": {domain.RoleStudent, "", "Student Name"},
		"uk@example.com":      {domain.RoleStudent, "+442079460958", "UK Name"},
	} {
		entry, ok := db.entries[email]
		if got := (struct {
			role        domain.Role
			phone, name string
		}{entry.Role, entry.Phone, entry.FullName}); !ok || got != want {
			t.Errorf("%s: got %v, want %v", email, got, want)
		}
	}
	if len(db.entries) != 3 {
		t.Fatalf("got %d entries, want 3", len(db.entries))
	}
}

func TestStoreErrors(t *testing.T) {
	store := &fakeStore{
		entries: make(map[string]domain.WaitlistSignup),
		joinErr: errors.New("unavailable"),
	}
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/waitlist",
		strings.NewReader(
			`{"email":"student@example.com","fullName":"  Student Name  ","role":"student"}`,
		),
	)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("X-VMLC-CSRF", "1")
	rec := httptest.NewRecorder()
	restapi.New(restapi.Dependencies{UseCases: restapi.UseCases{Waitlist: api.Waitlist{DB: store}}, TrustedOrigins: []string{"https://example.com"}}).
		Handler().
		ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d, want 503", rec.Code)
	}
}
