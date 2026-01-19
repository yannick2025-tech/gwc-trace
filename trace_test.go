package trace

import (
	"context"
	"strings"
	"testing"
)

func TestNewTraceID(t *testing.T) {
	id := New()
	if id == "" {
		t.Errorf("New() should return a non-empty string")
	}
	if len(id) != 36 { // UUIDs are 36 characters long (e.g., xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx)
		t.Errorf("New() returned ID with unexpected length: %d, got: %s", len(id), id)
	}
	if !strings.Contains(id, "-") {
		t.Errorf("New() returned ID without hyphens, expected UUID format")
	}
}

func TestFromContextWithoutID(t *testing.T) {
	ctx := context.Background()
	id := FromContext(ctx)
	if id != TraceNotFoundFromGoContext {
		t.Errorf("FromContext(empty context) should return TraceNotFoundFromGoContext, got: %s", id)
	}
}

func TestWithContextAndFromContext(t *testing.T) {
	originalID := New()
	ctx := context.Background()
	ctxWithID := WithContext(ctx, originalID)

	retrievedID := FromContext(ctxWithID)

	if retrievedID != originalID {
		t.Errorf("Retrieved ID does not match original ID. Expected: %s, Got: %s", originalID, retrievedID)
	}

	// Test if the original context is unchanged
	idFromOriginalCtx := FromContext(ctx)
	if idFromOriginalCtx != TraceNotFoundFromGoContext {
		t.Errorf("Original context should not be modified. Got: %s", idFromOriginalCtx)
	}

	// Test nested contexts
	nestedID := New()
	nestedCtx := WithContext(ctxWithID, nestedID)
	retrievedNestedID := FromContext(nestedCtx)

	if retrievedNestedID != nestedID {
		t.Errorf("Retrieved ID from nested context does not match. Expected: %s, Got: %s", nestedID, retrievedNestedID)
	}
	// Ensure the parent context's ID is still accessible from the parent context
	if FromContext(ctxWithID) != originalID {
		t.Errorf("Parent context's ID should remain accessible from parent context.")
	}
}

func TestEmptyTraceID(t *testing.T) {
	ctx := context.Background()
	ctxWithEmptyID := WithContext(ctx, "")
	retrievedID := FromContext(ctxWithEmptyID)
	if retrievedID != "" { // An empty string is a valid ID if explicitly set
		t.Errorf("FromContext(context with empty ID) should return empty string, got: %s", retrievedID)
	}
}
