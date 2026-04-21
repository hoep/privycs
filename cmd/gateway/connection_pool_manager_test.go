package main

import (
	"os"
	"testing"
)

// TestResolveMaxOpenConns covers the three decision paths in the
// database connection-pool sizing helper introduced in the
// Production-Readiness Iteration 2 rollout (finding P1-3):
//
//   - env var unset      -> returns defaultMaxOpenConns
//   - env var valid int  -> returns that integer
//   - env var malformed  -> returns defaultMaxOpenConns with warning
//
// The env var is the operator's instant knob for tuning the
// Gateway's Postgres connection ceiling without rebuilding. Any
// regression in the parser contract here is a deployment hazard.
func TestResolveMaxOpenConns_Default(t *testing.T) {
	// Save and restore the env var so parallel tests (and the rest of
	// the suite) don't see our mutation.
	orig, had := os.LookupEnv("PRIVYCS_DB_MAX_OPEN_CONNS")
	t.Cleanup(func() {
		if had {
			os.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", orig)
		} else {
			os.Unsetenv("PRIVYCS_DB_MAX_OPEN_CONNS")
		}
	})

	os.Unsetenv("PRIVYCS_DB_MAX_OPEN_CONNS")
	got := resolveMaxOpenConns()
	if got != defaultMaxOpenConns {
		t.Errorf("with env var unset: got %d, want %d", got, defaultMaxOpenConns)
	}
}

func TestResolveMaxOpenConns_ValidOverride(t *testing.T) {
	orig, had := os.LookupEnv("PRIVYCS_DB_MAX_OPEN_CONNS")
	t.Cleanup(func() {
		if had {
			os.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", orig)
		} else {
			os.Unsetenv("PRIVYCS_DB_MAX_OPEN_CONNS")
		}
	})

	cases := []struct {
		in   string
		want int
	}{
		{"1", 1},
		{"25", 25},
		{"100", 100},
		{"500", 500},
	}
	for _, c := range cases {
		os.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", c.in)
		got := resolveMaxOpenConns()
		if got != c.want {
			t.Errorf("with env=%q: got %d, want %d", c.in, got, c.want)
		}
	}
}

func TestResolveMaxOpenConns_MalformedFallsBack(t *testing.T) {
	orig, had := os.LookupEnv("PRIVYCS_DB_MAX_OPEN_CONNS")
	t.Cleanup(func() {
		if had {
			os.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", orig)
		} else {
			os.Unsetenv("PRIVYCS_DB_MAX_OPEN_CONNS")
		}
	})

	// Zero and negative values are treated as malformed (pool sizes
	// <= 0 would deadlock the sql package). Non-numeric strings and
	// whitespace are also rejected.
	malformed := []string{
		"0",
		"-1",
		"abc",
		"50x",
		" ",
		"1.5",
	}
	for _, in := range malformed {
		os.Setenv("PRIVYCS_DB_MAX_OPEN_CONNS", in)
		got := resolveMaxOpenConns()
		if got != defaultMaxOpenConns {
			t.Errorf("with malformed env=%q: got %d, want fallback %d", in, got, defaultMaxOpenConns)
		}
	}
}
