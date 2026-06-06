package services

import (
	"strings"
	"testing"
)

// Ported from cmd/gateway/security_rotation_api_utils_test.go. The username is
// concatenated into rotation SQL, so these rules are security-load-bearing --
// pinned against silent loosening.
func TestIsValidPostgreSQLIdentifier_TableDriven(t *testing.T) {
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
		{"max_length_63", "a" + strings.Repeat("b", 62), true},

		// Invalid forms
		{"empty", "", false},
		{"too_long_64", "a" + strings.Repeat("b", 63), false},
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
		t.Run(c.name, func(t *testing.T) {
			if got := IsValidPostgreSQLIdentifier(c.input); got != c.want {
				t.Errorf("IsValidPostgreSQLIdentifier(%q) = %v, want %v", c.input, got, c.want)
			}
		})
	}
}

// REGRESSION GUARD -- 63-char cap matches PostgreSQL's NAMEDATALEN-1 limit.
func TestIsValidPostgreSQLIdentifier_LengthBoundary(t *testing.T) {
	id63 := "a" + strings.Repeat("x", 62)
	id64 := "a" + strings.Repeat("x", 63)
	if !IsValidPostgreSQLIdentifier(id63) {
		t.Errorf("expected 63-char identifier to pass: %q", id63)
	}
	if IsValidPostgreSQLIdentifier(id64) {
		t.Errorf("expected 64-char identifier to fail (PG NAMEDATALEN=64): %q", id64)
	}
}
