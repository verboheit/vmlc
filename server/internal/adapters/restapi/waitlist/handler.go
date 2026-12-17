// Package waitlist implements the waitlist HTTP API.
package waitlist

import (
	"context"
	"encoding/json"
	"errors"

	"log/slog"

	"net/http"

	"github.com/nyaruka/phonenumbers"
	"github.com/verboheit/vmlc/server/internal/adapters/restapi/contract"
	"github.com/verboheit/vmlc/server/internal/application/core/domain"
	domainwaitlist "github.com/verboheit/vmlc/server/internal/application/core/domain/waitlist"
	ports "github.com/verboheit/vmlc/server/internal/ports/waitlist"
)

// Handler implements the generated strict waitlist server interface.
type Handler struct {
	application ports.WaitlistUseCase
	logger      *slog.Logger
}

// New creates a waitlist handler backed by the supplied use case.
func New(w ports.WaitlistUseCase, l *slog.Logger) *Handler {
	return &Handler{
		application: w,
		logger:      l,
	}
}

var _ contract.StrictServerInterface = (*Handler)(nil)

// messageResponse carries the status and message used by the waitlist response envelope.
type messageResponse struct {
	status  int
	message string
}

// VisitJoinWaitlistResponse writes the waitlist response envelope.
func (response messageResponse) VisitJoinWaitlistResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(response.status)
	return json.NewEncoder(w).Encode(contract.Message{Message: response.message})
}

// JoinWaitlist validates a signup request and maps domain errors to API responses.
func (h *Handler) JoinWaitlist(
	ctx context.Context, request contract.JoinWaitlistRequestObject,
) (contract.JoinWaitlistResponseObject, error) {
	entry := request.Body
	if entry == nil {
		return messageResponse{http.StatusBadRequest, "Check your details and try again."}, nil
	}
	input := domainwaitlist.WaitlistInput{
		Email:    entry.Email,
		FullName: entry.FullName,
		Role:     domainwaitlist.Role(entry.Role),
	}
	if entry.Phone != nil {
		input.Phone = *entry.Phone
	}
	if entry.Country != nil {
		input.Country = *entry.Country
	}
	if err := h.application.JoinWaitlist(ctx, input); err != nil {
		if invalidErr, ok := errors.AsType[*domainwaitlist.ValidationError](err); ok {
			return messageResponse{http.StatusBadRequest, invalidErr.Error()}, nil
		}
		h.logger.ErrorContext(
			ctx,
			"waitlist insert failed",
			"request_id",
			domain.RequestIDFromContext(ctx),
		)
		return messageResponse{
			http.StatusServiceUnavailable,
			"We couldn’t save your signup. Please try again.",
		}, nil
	}
	return messageResponse{http.StatusAccepted, "You’re on the waitlist."}, nil
}

// countriesResponse adds a cache header to the generated countries response.
type countriesResponse contract.GetWaitlistCountries200JSONResponse

// VisitGetWaitlistCountriesResponse writes the country list with a one-day cache lifetime.
func (response countriesResponse) VisitGetWaitlistCountriesResponse(w http.ResponseWriter) error {
	w.Header().Set("Cache-Control", "public, max-age=86400")
	return contract.GetWaitlistCountries200JSONResponse(response).
		VisitGetWaitlistCountriesResponse(w)
}

// GetWaitlistCountries returns supported ISO region codes mapped to dialing codes.
func (h *Handler) GetWaitlistCountries(
	_ context.Context,
	_ contract.GetWaitlistCountriesRequestObject,
) (contract.GetWaitlistCountriesResponseObject, error) {
	countries := make(countriesResponse)
	for region := range phonenumbers.GetSupportedRegions() {
		countries[region] = phonenumbers.GetCountryCodeForRegion(region)
	}
	return countries, nil
}
