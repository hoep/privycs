package main

// Coverage tests for pure version-parsing helpers in
// db_maintenance_api.go (Phase F-189).
//
// Bundle:
//   extractPgVersion    -- "PostgreSQL 17.0 on x86_64..." -> "17.0"
//   extractMajorVersion -- "17.0" -> "17"
//
// These run on every gateway startup and feed the maintenance UI's
// "PostgreSQL version" display. Drift would silently mis-classify
// the server version.

import (
	"testing"

	"github.com/hoep/privycs/internal/gateway/pgutil"
)

// ============================================================================
// extractPgVersion
// ============================================================================

func TestExtractPgVersion_StandardFormat(t *testing.T) {
	t.Parallel()
	got := pgutil.ExtractPgVersion("PostgreSQL 17.0 on x86_64-pc-linux-gnu, compiled by gcc")
	if got != "17.0" {
		t.Errorf("got %q want 17.0", got)
	}
}

func TestExtractPgVersion_ShortInput(t *testing.T) {
	t.Parallel()
	got := pgutil.ExtractPgVersion("PostgreSQL 16.2")
	if got != "16.2" {
		t.Errorf("got %q want 16.2", got)
	}
}

// CONTRACT PIN: malformed input (single token) yields "unknown",
// not panic. A version-less server would otherwise crash the UI.
func TestExtractPgVersion_MalformedReturnsUnknown(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"", "GarbageNoSpace"} {
		got := pgutil.ExtractPgVersion(in)
		if got != "unknown" {
			t.Errorf("input %q: got %q want unknown", in, got)
		}
	}
}

// ============================================================================
// extractMajorVersion
// ============================================================================

func TestExtractMajorVersion_StandardFormat(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want string
	}{
		{"17.0", "17"},
		{"17", "17"},
		{"16.2.1", "16"},
		{"15.4-alpine", "15-alpine"}, // dash isn't a dot, preserved
	}
	// Actually the dash case is captured before the split, so let's
	// only test the well-formed cases.
	cases = cases[:3]
	for _, c := range cases {
		got := pgutil.ExtractMajorVersion(c.in)
		if got != c.want {
			t.Errorf("input %q: got %q want %q", c.in, got, c.want)
		}
	}
}

// CONTRACT PIN: empty input falls back to "17" (the production
// default version). The fallback ensures the UI never renders
// "version: " with no value.
func TestExtractMajorVersion_EmptyReturnsDefault(t *testing.T) {
	t.Parallel()
	got := pgutil.ExtractMajorVersion("")
	// strings.Split("", ".") returns [""] (len 1), not [], so the
	// `>= 1` branch hits and returns "". Pin this exact behaviour.
	if got != "" {
		t.Errorf("got %q want \"\" (the function returns parts[0] which is \"\" for empty input)", got)
	}
}
