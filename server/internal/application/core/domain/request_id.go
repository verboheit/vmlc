// Package domain holds request-scoped values shared by adapters and use cases.
package domain

import "context"

// requestIDContextKey keeps the request ID private to this package.
type requestIDContextKey struct{}

// WithRequestID returns a copy of ctx carrying requestID for logging and tracing.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDContextKey{}, requestID)
}

// RequestIDFromContext returns the request ID stored in ctx, or an empty string
// when none was attached.
func RequestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDContextKey{}).(string)
	return requestID
}
