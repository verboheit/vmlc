package restapi

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/verboheit/vmlc/server/internal/application/core/domain"
)

func TestRequestID(t *testing.T) {
	const valid = "123e4567-e89b-42d3-a456-426614174000"
	tests := []struct {
		name     string
		values   []string
		preserve bool
	}{
		{"missing", nil, false},
		{"valid", []string{valid}, true},
		{"empty", []string{""}, false},
		{"pii", []string{"person@example.com"}, false},
		{"whitespace", []string{" " + valid}, false},
		{"uppercase", []string{strings.ToUpper(valid)}, false},
		{"comma separated", []string{valid + "," + valid}, false},
		{"multiple", []string{valid, valid}, false},
		{"invalid hex", []string{"123e4567-e89b-42d3-a456-42661417400z"}, false},
	}
	seen := map[string]bool{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var contextID string
			h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				contextID = domain.RequestIDFromContext(r.Context())
				w.WriteHeader(http.StatusBadRequest)
			}))
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			for _, value := range tt.values {
				r.Header.Add("X-Request-ID", value)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			id := w.Header().Get("X-Request-ID")
			if !validRequestID(id) || id != contextID || w.Code != http.StatusBadRequest {
				t.Fatalf("id %q, context %q, status %d", id, contextID, w.Code)
			}
			if tt.preserve && id != valid {
				t.Fatalf("ID not preserved: %q", id)
			}
			if !tt.preserve &&
				(id == valid || seen[id] || id[14] != '4' || !strings.ContainsRune("89ab", rune(id[19]))) {
				t.Fatalf("invalid generated ID: %q", id)
			}
			seen[id] = true
		})
	}
}

func TestRequestIDOutsideRecovery(t *testing.T) {
	var logs bytes.Buffer
	api := New(Dependencies{Logger: slog.New(slog.NewTextHandler(&logs, nil))})
	h := RequestID(api.recoverPanics(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("private panic details")
	})))
	r := httptest.NewRequest(http.MethodGet, "/?email=person@example.com", nil)
	r.Header.Set("X-Request-ID", "person@example.com")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	id := w.Header().Get("X-Request-ID")
	if w.Code != http.StatusInternalServerError || !validRequestID(id) ||
		!strings.Contains(logs.String(), id) {
		t.Fatalf("status %d, id %q, logs %q", w.Code, id, logs.String())
	}
	if strings.Contains(logs.String(), "person@example.com") ||
		strings.Contains(logs.String(), "private panic details") {
		t.Fatalf("sensitive data logged: %s", logs.String())
	}
}

func TestRecoverPanics(t *testing.T) {
	api := New(Dependencies{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	w := httptest.NewRecorder()
	api.recoverPanics(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("sensitive detail")
	})).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusInternalServerError ||
		strings.Contains(w.Body.String(), "sensitive detail") ||
		!strings.Contains(w.Body.String(), "unexpected error") {
		t.Fatalf("unexpected response: %d %s", w.Code, w.Body.String())
	}
}

func TestRecoverPanicsAfterWriteAborts(t *testing.T) {
	api := New(Dependencies{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	defer func() {
		if got := recover(); got != http.ErrAbortHandler { //nolint:errorlint // Assert the exact panic value.
			t.Fatalf("panic = %v, want http.ErrAbortHandler", got)
		}
	}()
	api.recoverPanics(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("partial"))
		panic("failure")
	})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}

func TestRecoverPanicsPreservesAbort(t *testing.T) {
	api := New(Dependencies{})
	defer func() {
		if got := recover(); got != http.ErrAbortHandler { //nolint:errorlint // Assert the exact panic value.
			t.Fatalf("panic = %v, want http.ErrAbortHandler", got)
		}
	}()
	api.recoverPanics(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}
