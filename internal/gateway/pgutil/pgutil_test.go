package pgutil

import (
	"strings"
	"testing"
)

func TestIsValidTableName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		input string
		want  bool
	}{
		// Valid identifiers
		{"simple", "events", true},
		{"schema_qualified", "public.events", true},
		{"underscore_and_digit", "my_table_1", true},
		{"schema_table", "schema.table_name", true},
		{"single_char", "a", true},
		{"all_digits", "12345", true},
		{"mixed_case", "MyTable", true},
		{"leading_underscore", "_hidden", true},
		{"max_len_127", strings.Repeat("a", 127), true},

		// Invalid identifiers
		{"empty", "", false},
		{"semicolon_injection", "events; DROP TABLE users", false},
		{"quote_injection", "events'; --", false},
		{"space", "events OR 1=1", false},
		{"dash", "events--", false},
		{"double_quote", "events\"", false},
		{"slash", "events/*", false},
		{"len_128_boundary", strings.Repeat("a", 128), false},
		{"len_200_too_long", strings.Repeat("a", 200), false},
		{"non_ascii", "очень_длинное_имя", false},
		{"parenthesis", "func()", false},
		{"tab", "tab\tname", false},
		{"newline", "line\nname", false},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := IsValidTableName(c.input); got != c.want {
				t.Errorf("IsValidTableName(%q) = %v, want %v", c.input, got, c.want)
			}
		})
	}
}

func TestExtractPgVersion(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"full_banner", "PostgreSQL 17.0 on x86_64-pc-linux-gnu, compiled by gcc", "17.0"},
		{"two_tokens", "PostgreSQL 16.2", "16.2"},
		{"extra_whitespace", "  PostgreSQL   15.4   on linux", "15.4"},
		{"tab_separated", "PostgreSQL\t14.9\ton", "14.9"},
		{"empty", "", "unknown"},
		{"single_token", "GarbageNoSpace", "unknown"},
		{"only_whitespace", "   ", "unknown"},
		{"leading_space_two_tokens", " PostgreSQL 13.1", "13.1"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := ExtractPgVersion(c.input); got != c.want {
				t.Errorf("ExtractPgVersion(%q) = %q, want %q", c.input, got, c.want)
			}
		})
	}
}

func TestExtractMajorVersion(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"dotted", "17.0", "17"},
		{"already_major", "17", "17"},
		{"three_part", "16.2.1", "16"},
		{"beta_suffix_after_dot", "15.4beta", "15"},
		{"no_dot_with_dash", "15-alpine", "15-alpine"},
		// strings.Split("", ".") returns [""] (len 1), so parts[0] is "".
		{"empty_returns_first_part", "", ""},
		{"leading_dot", ".5", ""},
		{"single_dot", ".", ""},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := ExtractMajorVersion(c.input); got != c.want {
				t.Errorf("ExtractMajorVersion(%q) = %q, want %q", c.input, got, c.want)
			}
		})
	}
}
