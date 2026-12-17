package restapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"reflect"

	"github.com/verboheit/vmlc/server/internal/application/core/domain"
)

// HTTPMiddleware wraps an HTTP handler. Rate limiters use this shape so they can
// be composed in order around the API handler.
type HTTPMiddleware = func(http.Handler) http.HandlerFunc

type responseRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *responseRecorder) WriteHeader(status int) {
	if r.status != 0 {
		return
	}
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *responseRecorder) Write(payload []byte) (int, error) {
	if r.status == 0 {
		r.WriteHeader(http.StatusOK)
	}
	n, err := r.ResponseWriter.Write(payload)
	r.bytes += n
	return n, err
}

func (r *responseRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func requestIDFromContext(ctx context.Context) string {
	return domain.RequestIDFromContext(ctx)
}

// RequestID attaches a request ID to the context and response. Incoming IDs must
// be canonical UUIDs; arbitrary client-supplied text is never reflected or logged.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		values := r.Header.Values("X-Request-ID")
		id := ""
		if len(values) == 1 && validRequestID(values[0]) {
			id = values[0]
		} else {
			var b [16]byte
			if _, err := rand.Read(b[:]); err != nil {
				http.Error(w, "unexpected error", http.StatusInternalServerError)
				return
			}
			b[6] = (b[6] & 0x0f) | 0x40
			b[8] = (b[8] & 0x3f) | 0x80
			var encoded [32]byte
			hex.Encode(encoded[:], b[:])
			id = string(
				encoded[:8],
			) + "-" + string(
				encoded[8:12],
			) + "-" + string(
				encoded[12:16],
			) + "-" + string(
				encoded[16:20],
			) + "-" + string(
				encoded[20:],
			)
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(domain.WithRequestID(r.Context(), id)))
	})
}

func validRequestID(id string) bool {
	if len(id) != 36 {
		return false
	}
	for i := range id {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if id[i] != '-' {
				return false
			}
		} else if ('0' > id[i] || id[i] > '9') && ('a' > id[i] || id[i] > 'f') {
			return false
		}
	}
	return true
}

// recoverPanics handles panics in the request goroutine before headers are sent.
// A partially written response is aborted rather than returned as a successful response.
func (a *API) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder := &responseRecorder{ResponseWriter: w}
		defer func() {
			if recovered := recover(); recovered != nil {
				// Only the exact sentinel requests an abort; wrapped errors must be handled normally.
				if reflect.TypeOf(recovered).Comparable() && recovered == http.ErrAbortHandler { //nolint:errorlint
					panic(recovered)
				}
				a.logger.ErrorContext(r.Context(), "http handler panic",
					"request_id", requestIDFromContext(r.Context()),
					"reason", "handler_panic",
				)
				if recorder.status != 0 {
					panic(http.ErrAbortHandler)
				}
				a.writeError(w, r, http.StatusInternalServerError, serverErrorMessage)
			}
		}()
		next.ServeHTTP(recorder, r)
	})
}
