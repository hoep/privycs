package main

// Tests for security_rotation_api_utils.go + the one remaining func in
// network_access_repository_helpers.go (stringArrayToIntArray). Three
// functions 0%% -> 100%%.
//
// isValidPostgreSQLIdentifier validates the username format that gets
// concatenated into rotation SQL statements (`CREATE ROLE %s ...`), so
// its rules are security-load-bearing -- they prevent injection by
// rejecting anything with quotes, spaces, or special characters. Pin
// the rule set against silent loosening.
//
// stringArrayToIntArray is used by ListUserNetworkAccess and similar
// helpers to parse pq.StringArray columns containing integer lists.
// The Sscanf path silently drops un-parseable strings (G104 from the
// 786-cache; safe because we explicitly want best-effort parsing of
// historical column data with mixed types).

import (
	"errors"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/lib/pq"
)

// ============================================================================
// isValidPostgreSQLIdentifier -- character validation
// ============================================================================

func TestIsValidPostgreSQLIdentifier_TableDriven(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		input string
		want  bool
	}{
		// Valid forms
		{"plain_lowercase", "rotation_user", true},
		{"plain_uppercase", "ROTATION_USER", true},
		{"mixed_case", "RotationUser", true},
		{"underscore_first", "_internal", true},
		{"digits_after_first", "user123", true},
		{"single_letter", "a", true},
		{"single_underscore", "_", true},
		{"max_length_63", "a" + repeatStr("b", 62), true},

		// Invalid forms
		{"empty", "", false},
		{"too_long_64", "a" + repeatStr("b", 63), false},
		{"starts_with_digit", "1user", false},
		{"starts_with_dash", "-user", false},
		{"contains_dash", "user-name", false},
		{"contains_space", "user name", false},
		{"contains_quote", `user"name`, false},
		{"contains_single_quote", "user'name", false},
		{"contains_semicolon", "user;DROP", false},
		{"contains_dot", "user.name", false},
		{"contains_at", "user@host", false},
		{"contains_slash", "user/name", false},
		{"non_ascii_letter", "über", false}, // 'ü' fails first-char check
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := isValidPostgreSQLIdentifier(c.input); got != c.want {
				t.Errorf("isValidPostgreSQLIdentifier(%q) = %v, want %v", c.input, got, c.want)
			}
		})
	}
}

// REGRESSION GUARD -- 63-char cap matches PostgreSQL's NAMEDATALEN-1 limit.
// If anyone ever increases the local cap above PG's hard limit, identifiers
// would be silently truncated server-side and the rotation flow would
// fail in confusing ways. Pin the exact boundary.
func TestIsValidPostgreSQLIdentifier_LengthBoundary(t *testing.T) {
	t.Parallel()
	id63 := "a" + repeatStr("x", 62)
	id64 := "a" + repeatStr("x", 63)
	if !isValidPostgreSQLIdentifier(id63) {
		t.Errorf("expected 63-char identifier to pass: %q", id63)
	}
	if isValidPostgreSQLIdentifier(id64) {
		t.Errorf("expected 64-char identifier to fail (PG NAMEDATALEN=64): %q", id64)
	}
}

// ============================================================================
// logPasswordRotationFailure -- struct-receiver smoke
// ============================================================================

// The method only calls logger.Info; no struct fields are read. A
// zero-value SecurityRotationAPI is sufficient. Pin that the method
// returns cleanly (no panic) -- a future refactor could accidentally
// dereference api.db or api.gateway and break observability of
// rotation failures during incidents.
func TestSecurityRotationAPI_logPasswordRotationFailure_NoPanic(t *testing.T) {
	t.Parallel()
	api := &SecurityRotationAPI{}
	api.logPasswordRotationFailure("svc_rotation", errors.New("auth failed"))
	// Reaching here = no panic = pass.
}

// ============================================================================
// stringArrayToIntArray -- best-effort parser
// ============================================================================

// REGRESSION GUARD -- un-parseable entries silently drop. This is the
// design intent for legacy mixed-content arrays; pin so a future
// "stricter" refactor doesn't accidentally error the whole list.
func TestStringArrayToIntArray_HappyMixed(t *testing.T) {
	t.Parallel()
	in := pq.StringArray{"42", "100", "0", "-5", "999999"}
	got := repository.StringArrayToIntArray(in)
	want := []int{42, 100, 0, -5, 999999}
	if !intSliceEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestStringArrayToIntArray_DropsInvalid(t *testing.T) {
	t.Parallel()
	in := pq.StringArray{"42", "abc", "100", "", "  ", "0xFF"}
	got := repository.StringArrayToIntArray(in)
	// "42" + "100" parse; "abc" "  " "0xFF" rejected by %d; "" yields 0 reads
	// (Sscanf returns err on empty input, so dropped).
	// Sscanf("0xFF", "%d", &n) parses "0" and stops at "x", returning n=1,
	// no error -- so 0 gets ADDED. Pin this exact behaviour.
	want := []int{42, 100, 0}
	if !intSliceEqual(got, want) {
		t.Errorf("got %v, want %v -- note 0xFF parses as 0 via Sscanf's prefix-match behaviour", got, want)
	}
}

func TestStringArrayToIntArray_EmptyInput(t *testing.T) {
	t.Parallel()
	got := repository.StringArrayToIntArray(pq.StringArray{})
	if len(got) != 0 {
		t.Errorf("empty input: want []int{}, got %v", got)
	}
}

// ============================================================================
// Local helpers (kept short to not pollute coverage of production code)
// ============================================================================

func repeatStr(s string, n int) string {
	out := make([]byte, 0, len(s)*n)
	for i := 0; i < n; i++ {
		out = append(out, s...)
	}
	return string(out)
}

func intSliceEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
