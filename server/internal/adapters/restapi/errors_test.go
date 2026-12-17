package restapi

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestErrorIsSanitized(t *testing.T) {
	a := New(Dependencies{})
	w := httptest.NewRecorder()
	a.requestErrorHandler(
		w,
		httptest.NewRequest(http.MethodPost, "/api/waitlist", nil),
		errors.New("private input"),
	)
	checkMessage(t, w, http.StatusBadRequest, "Check your details and try again.")
	if strings.Contains(w.Body.String(), "private input") {
		t.Fatal("request details leaked")
	}
}

func TestResponseErrorIsSanitized(t *testing.T) {
	var logs strings.Builder
	a := New(Dependencies{Logger: slog.New(slog.NewTextHandler(&logs, nil))})
	w := httptest.NewRecorder()
	a.responseErrorHandler(
		w,
		httptest.NewRequest(http.MethodPost, "/api/waitlist", nil),
		errors.New("private input"),
	)
	checkMessage(t, w, http.StatusInternalServerError, serverErrorMessage)
	if strings.Contains(w.Body.String(), "private input") ||
		strings.Contains(logs.String(), "private input") {
		t.Fatal("internal details leaked")
	}
}

func TestResponseErrorAfterWriteAborts(t *testing.T) {
	a := New(Dependencies{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	w := &responseRecorder{ResponseWriter: httptest.NewRecorder()}
	w.WriteHeader(http.StatusOK)
	defer func() {
		if got := recover(); got != http.ErrAbortHandler { //nolint:errorlint // Assert the exact panic value.
			t.Fatalf("panic = %v, want abort", got)
		}
	}()
	a.responseErrorHandler(
		w,
		httptest.NewRequest(http.MethodGet, "/", nil),
		errors.New("write failed"),
	)
}
