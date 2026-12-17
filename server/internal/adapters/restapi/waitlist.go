package restapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"

	"github.com/verboheit/vmlc/server/internal/adapters/restapi/contract"
)

// validateWaitlistRequest preserves decoding rules before the generated strict handler reads the body.
func (a *API) validateWaitlistRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/waitlist" {
			next.ServeHTTP(w, r)
			return
		}
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			a.writeError(w, r, http.StatusUnsupportedMediaType, "Send signup details as JSON.")
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
		if err == nil {
			decoder := json.NewDecoder(bytes.NewReader(body))
			decoder.DisallowUnknownFields()
			var entry contract.WaitlistSignup
			if decoder.Decode(&entry) == nil && decoder.Decode(new(any)) == io.EOF {
				r.Body = io.NopCloser(bytes.NewReader(body))
				next.ServeHTTP(w, r)
				return
			}
		}
		a.writeError(w, r, http.StatusBadRequest, "Check your details and try again.")
	})
}

// JoinWaitlist delegates the generated request to the waitlist feature handler.
func (a *API) JoinWaitlist(
	ctx context.Context,
	request contract.JoinWaitlistRequestObject,
) (contract.JoinWaitlistResponseObject, error) {
	return a.handlers.waitlist.JoinWaitlist(ctx, request)
}

// GetWaitlistCountries delegates the generated request to the waitlist feature handler.
func (a *API) GetWaitlistCountries(
	ctx context.Context,
	request contract.GetWaitlistCountriesRequestObject,
) (contract.GetWaitlistCountriesResponseObject, error) {
	return a.handlers.waitlist.GetWaitlistCountries(ctx, request)
}
