// Package trace provides utilities for generating, injecting, and retrieving Trace IDs from a context.
package trace

import (
	"context"
	"github.com/google/uuid"
)

// TraceHeader is the standard key used for tracing IDs in HTTP headers.
const TraceHeader = "X-Request-ID"

// TraceIDKey is the recommended key for storing the trace ID in various contexts.
const TraceIDKey = "traceID"

// TraceNotFoundFromGoContext is the string returned when a trace ID cannot be found in a Go context.
const TraceNotFoundFromGoContext = "trace-id-not-found-from-go-context"

// traceIDKey is the private key type used for storing the trace ID in a context.Context
// to avoid key collisions.
type traceIDKey struct{}

var goContextKey = traceIDKey{}

// New generates a new v4 UUID string to be used as a Trace ID.
func New() string {
	return uuid.New().String()
}

// FromContext retrieves the Trace ID from a standard Go context.Context.
// It returns a fallback string if the ID is not found.
func FromContext(ctx context.Context) string {
	if id, ok := ctx.Value(goContextKey).(string); ok {
		return id
	}
	return TraceNotFoundFromGoContext
}

// WithContext sets the Trace ID into a standard Go context.Context and returns the new context.
// Use this to propagate the ID across function calls and goroutines.
func WithContext(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, goContextKey, traceID)
}
