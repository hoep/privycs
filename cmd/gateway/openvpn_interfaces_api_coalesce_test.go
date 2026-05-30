package main

// Coverage tests for the coalesce* / ptrToString pure helpers in
// openvpn_interfaces_api.go (Phase F-183).
//
// These are used heavily by HandleUpdateOpenVPNInterface to merge
// PATCH-style partial updates with the existing DB row. Pin every
// branch -- mis-merging would silently overwrite operator-set
// values with empty defaults.

import (
	"testing"
)

// ============================================================================
// coalesceString
// ============================================================================

func TestCoalesceString(t *testing.T) {
	t.Parallel()
	if got := coalesceString("new", "old"); got != "new" {
		t.Errorf("non-empty new wins: got %q", got)
	}
	if got := coalesceString("", "old"); got != "old" {
		t.Errorf("empty new falls back: got %q", got)
	}
	if got := coalesceString("", ""); got != "" {
		t.Errorf("both empty: got %q", got)
	}
}

// ============================================================================
// coalesceStringPtr / coalesceStringPtrFromString (identical bodies)
// ============================================================================

func TestCoalesceStringPtr(t *testing.T) {
	t.Parallel()
	existing := "old"
	if got := coalesceStringPtr("new", &existing); got == nil || *got != "new" {
		t.Errorf("non-empty new wins: %v", got)
	}
	if got := coalesceStringPtr("", &existing); got != &existing {
		t.Errorf("empty new falls back to existing pointer")
	}
	if got := coalesceStringPtr("", nil); got != nil {
		t.Errorf("empty + nil yields nil")
	}
}

func TestCoalesceStringPtrFromString(t *testing.T) {
	t.Parallel()
	existing := "old"
	if got := coalesceStringPtrFromString("new", &existing); got == nil || *got != "new" {
		t.Errorf("non-empty new wins: %v", got)
	}
	if got := coalesceStringPtrFromString("", &existing); got != &existing {
		t.Errorf("empty new falls back")
	}
}

// ============================================================================
// coalesceInt
// ============================================================================

// CONTRACT PIN: int coalesce treats 0 as "unset". A legitimate 0
// value can't be distinguished from absence; the caller must use
// coalesceIntPtr if 0 is a valid value.
func TestCoalesceInt(t *testing.T) {
	t.Parallel()
	if got := coalesceInt(42, 7); got != 42 {
		t.Errorf("non-zero new wins: %d", got)
	}
	if got := coalesceInt(0, 7); got != 7 {
		t.Errorf("zero new falls back: %d", got)
	}
}

// ============================================================================
// coalesceIntPtr
// ============================================================================

// CONTRACT PIN: pointer form distinguishes nil (unset) from
// pointing-to-0. The fallback is used ONLY when the pointer is nil.
func TestCoalesceIntPtr(t *testing.T) {
	t.Parallel()
	val := 0
	if got := coalesceIntPtr(&val, 99); got != 0 {
		t.Errorf("non-nil pointer to 0 must use 0, not fallback: got %d", got)
	}
	if got := coalesceIntPtr(nil, 99); got != 99 {
		t.Errorf("nil pointer must use fallback: got %d", got)
	}
}

// ============================================================================
// coalesceBool
// ============================================================================

// CONTRACT PIN: bool coalesce is logical OR -- a false in newVal
// cannot override a true in existing. The doc-comment in the source
// acknowledges this limitation: bool fields can't distinguish
// "explicitly set to false" from "not set".
func TestCoalesceBool(t *testing.T) {
	t.Parallel()
	if !coalesceBool(true, false) {
		t.Error("true wins regardless")
	}
	if !coalesceBool(false, true) {
		t.Error("existing true survives")
	}
	if coalesceBool(false, false) {
		t.Error("both false yields false")
	}
}

// ============================================================================
// coalesceStringSlice
// ============================================================================

func TestCoalesceStringSlice(t *testing.T) {
	t.Parallel()
	got := coalesceStringSlice([]string{"a"}, []string{"b"})
	if len(got) != 1 || got[0] != "a" {
		t.Errorf("non-empty new wins: %v", got)
	}
	got = coalesceStringSlice(nil, []string{"b"})
	if len(got) != 1 || got[0] != "b" {
		t.Errorf("empty new falls back: %v", got)
	}
	got = coalesceStringSlice([]string{}, []string{"b"})
	if len(got) != 1 || got[0] != "b" {
		t.Errorf("empty (not nil) new falls back: %v", got)
	}
}

// ============================================================================
// ptrToString
// ============================================================================

func TestPtrToString(t *testing.T) {
	t.Parallel()
	s := "hello"
	if got := ptrToString(&s); got != "hello" {
		t.Errorf("non-nil deref: got %q", got)
	}
	if got := ptrToString(nil); got != "" {
		t.Errorf("nil yields empty: got %q", got)
	}
}
