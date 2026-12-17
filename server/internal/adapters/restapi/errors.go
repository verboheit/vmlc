package restapi

import (
	"encoding/json"
	"net/http"

	"github.com/verboheit/vmlc/server/internal/adapters/restapi/contract"
)

const serverErrorMessage = "The server encountered an unexpected error."

// writeError uses the public API's message envelope and never exposes internal errors.
func (a *API) writeError(w http.ResponseWriter, r *http.Request, status int, message string) {
	if status >= http.StatusInternalServerError {
		message = serverErrorMessage
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(contract.Message{Message: message}); err != nil {
		a.logger.ErrorContext(
			r.Context(),
			"write error response",
			"request_id",
			requestIDFromContext(r.Context()),
			"error",
			err,
		)
	}
}

func (a *API) requestErrorHandler(w http.ResponseWriter, r *http.Request, _ error) {
	a.writeError(w, r, http.StatusBadRequest, "Check your details and try again.")
}

func (a *API) responseErrorHandler(w http.ResponseWriter, r *http.Request, _ error) {
	// Errors may contain submitted values or provider details; log only metadata.
	a.logger.ErrorContext(
		r.Context(),
		"HTTP response failed",
		"request_id",
		requestIDFromContext(r.Context()),
		"method",
		r.Method,
	)
	if recorder, ok := w.(*responseRecorder); ok && recorder.status != 0 {
		panic(http.ErrAbortHandler)
	}
	a.writeError(w, r, http.StatusInternalServerError, serverErrorMessage)
}
