package services

import (
	"errors"
	"fmt"
	"testing"
)

func TestSentinelErrors_Error(t *testing.T) {
	if got := (&ValidationError{Msg: "bad input"}).Error(); got != "bad input" {
		t.Errorf("ValidationError.Error() = %q", got)
	}
	if got := (&ConflictError{Msg: "already exists"}).Error(); got != "already exists" {
		t.Errorf("ConflictError.Error() = %q", got)
	}
	if got := (&NotFoundError{Msg: "missing"}).Error(); got != "missing" {
		t.Errorf("NotFoundError.Error() = %q", got)
	}
}

func TestValidationError_Unwrap(t *testing.T) {
	inner := errors.New("parser detail")
	ve := &ValidationError{Msg: "validation failed", Err: inner}
	if !errors.Is(ve, inner) {
		t.Errorf("errors.Is should find the wrapped inner error")
	}
	if errors.Unwrap(ve) != inner {
		t.Errorf("Unwrap should return the inner error")
	}
	// nil Err -> Unwrap returns nil (no detail).
	if errors.Unwrap(&ValidationError{Msg: "x"}) != nil {
		t.Errorf("Unwrap with nil Err should be nil")
	}
}

// Handlers map these via errors.As -> status code; verify the type assertions
// the handlers rely on actually work through a wrapped chain.
func TestSentinelErrors_AsMapping(t *testing.T) {
	wrapped := fmt.Errorf("context: %w", &ConflictError{Msg: "dup"})
	var ce *ConflictError
	if !errors.As(wrapped, &ce) || ce.Msg != "dup" {
		t.Errorf("errors.As should extract *ConflictError from a wrapped chain")
	}
	var nfe *NotFoundError
	if errors.As(wrapped, &nfe) {
		t.Errorf("a ConflictError chain must NOT match *NotFoundError")
	}
}
