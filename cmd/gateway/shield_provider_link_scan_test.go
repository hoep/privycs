package main

// Coverage tests for pqStringArray.Scan (Phase F-194).
//
// Hand-rolled scanner for PostgreSQL TEXT[] columns. Used by the
// shield-provider-link query rows. Drift would silently corrupt
// the array columns at every row scan.

import (
	"strings"
	"testing"
)

// CONTRACT PIN: nil source -> nil slice, no error. PostgreSQL
// returns NULL for empty TEXT[] columns; the scanner must accept
// it as a valid "no array" value.
func TestPqStringArray_ScanNil(t *testing.T) {
	t.Parallel()
	var a pqStringArray
	if err := a.Scan(nil); err != nil {
		t.Errorf("nil src must yield nil error, got %v", err)
	}
	if a != nil {
		t.Errorf("nil src must yield nil slice, got %v", a)
	}
}

// CONTRACT PIN: empty array "{}" and empty string yield nil slice
// (not empty slice). Downstream code distinguishes "no entries"
// from "empty array intentionally" via this nil sentinel.
func TestPqStringArray_ScanEmptyArray(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"{}", ""} {
		var a pqStringArray
		if err := a.Scan([]byte(in)); err != nil {
			t.Errorf("input %q: unexpected error: %v", in, err)
		}
		if a != nil {
			t.Errorf("input %q: empty array must yield nil slice, got %v", in, a)
		}
	}
}

// CONTRACT PIN: standard PostgreSQL TEXT[] format "{val1,val2}"
// splits on commas after stripping the curly braces.
func TestPqStringArray_ScanArray(t *testing.T) {
	t.Parallel()
	var a pqStringArray
	if err := a.Scan([]byte("{val1,val2,val3}")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(a) != 3 {
		t.Errorf("want 3 entries, got %d (%v)", len(a), a)
	}
	if a[0] != "val1" || a[1] != "val2" || a[2] != "val3" {
		t.Errorf("entries wrong: %v", a)
	}
}

// CONTRACT PIN: unsupported source types yield a descriptive
// error so the developer can see the type mismatch at the call
// site (e.g., when a sql.NullString is misused).
func TestPqStringArray_ScanUnsupportedType(t *testing.T) {
	t.Parallel()
	var a pqStringArray
	err := a.Scan(42) // int isn't []byte
	if err == nil {
		t.Fatal("expected error for unsupported type")
	}
	if !strings.Contains(err.Error(), "cannot scan") {
		t.Errorf("error wording is part of contract: %v", err)
	}
}
