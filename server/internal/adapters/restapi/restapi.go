// Package restapi adapts HTTP requests to application ports.
package restapi

import (
	"log/slog"
	"net/http"
	"slices"

	"github.com/verboheit/vmlc/server/internal/adapters/restapi/contract"
	waitlisthttp "github.com/verboheit/vmlc/server/internal/adapters/restapi/waitlist"
	ports "github.com/verboheit/vmlc/server/internal/ports/waitlist"
)

// UseCases supplies the application ports used by feature handlers.
type UseCases struct {
	Waitlist ports.WaitlistUseCase
}

// Dependencies supplies the application ports and HTTP configuration.
type Dependencies struct {
	UseCases       UseCases
	TrustedOrigins []string
	Logger         *slog.Logger
	// RateLimiters run in order; overlapping policies may consume earlier quotas before a later rejection.
	RateLimiters []HTTPMiddleware
}

type handlers struct {
	waitlist *waitlisthttp.Handler
}

// API delegates generated operations to their feature handlers.
type API struct {
	logger         *slog.Logger
	handlers       handlers
	trustedOrigins []string
	rateLimiters   []HTTPMiddleware
}

// New constructs the REST API with its application dependencies.
func New(deps Dependencies) *API {
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &API{
		logger: logger,
		handlers: handlers{
			waitlist: waitlisthttp.New(deps.UseCases.Waitlist, logger),
		},
		rateLimiters:   append([]HTTPMiddleware(nil), deps.RateLimiters...),
		trustedOrigins: append([]string(nil), deps.TrustedOrigins...),
	}
}

var _ contract.StrictServerInterface = (*API)(nil)

// Handler constructs the API-only HTTP handler.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	strict := contract.NewStrictHandlerWithOptions(a, nil, contract.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  a.requestErrorHandler,
		ResponseErrorHandlerFunc: a.responseErrorHandler,
	})
	contract.HandlerWithOptions(strict, contract.StdHTTPServerOptions{
		BaseRouter:       mux,
		Middlewares:      []contract.MiddlewareFunc{a.validateWaitlistRequest},
		ErrorHandlerFunc: a.requestErrorHandler,
	})
	var handler = a.CSRF(mux)
	for _, v := range slices.Backward(a.rateLimiters) {
		if v != nil {
			handler = v(handler)
		}
	}
	return RequestID(a.recoverPanics(CORS(a.trustedOrigins)(handler)))
}
