package services

// Tests for passkey_session_service.go (extracted from cmd/gateway) -- single func 0%% -> 100%%.
//
// GeneratePasskeySession is a tiny crypto-helper. The contract worth
// pinning:
//   1. output length matches the requested length param exactly
//      (it's used to size cookie/session-ID slots downstream)
//   2. output uses URL-safe base64 alphabet only (no `+`, `/`, `=`
//      that would need escaping in URLs/headers)
//   3. entropy is real -- two calls produce different output
//      (regression guard against any future refactor that
//      accidentally drops the rand.Read or seeds it with time())

import (
	"regexp"
	"testing"
)

// REGRESSION GUARD -- length param is the exact output length.
// Common sizes for session/challenge values.
func TestGeneratePasskeySession_LengthMatchesInput(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 8, 16, 24, 32, 48, 64, 128} {
		got := GeneratePasskeySession(n)
		if len(got) != n {
			t.Errorf("len=%d: got len(out)=%d, want %d  (out=%q)", n, len(got), n, got)
		}
	}
}

// REGRESSION GUARD -- output uses URL-safe base64 alphabet only.
// crypto/rand + base64.URLEncoding guarantees [A-Za-z0-9_-]; any
// future swap to StdEncoding (which uses + and /) would break URLs
// and break this test.
func TestGeneratePasskeySession_URLSafeAlphabet(t *testing.T) {
	t.Parallel()
	urlSafe := regexp.MustCompile(`^[A-Za-z0-9_-]*$`)
	for i := 0; i < 50; i++ {
		got := GeneratePasskeySession(32)
		if !urlSafe.MatchString(got) {
			t.Fatalf("iter %d: output contains non-URL-safe char: %q", i, got)
		}
	}
}

// REGRESSION GUARD -- two consecutive calls produce different output.
// Crude entropy check; would fail if rand.Read ever got replaced with
// math/rand without a seed, or if a refactor cached the result.
func TestGeneratePasskeySession_EntropyAcrossCalls(t *testing.T) {
	t.Parallel()
	seen := make(map[string]struct{}, 50)
	for i := 0; i < 50; i++ {
		got := GeneratePasskeySession(32)
		if _, dup := seen[got]; dup {
			t.Fatalf("iter %d: produced a duplicate session id %q -- entropy is broken", i, got)
		}
		seen[got] = struct{}{}
	}
}

// REGRESSION GUARD -- length=0 returns "" cleanly (no panic).
// Edge case that the implementation handles trivially via make([]byte, 0)
// + slicing []byte to [:0]; pin so a future refactor doesn't accidentally
// re-introduce a panic on this boundary.
func TestGeneratePasskeySession_ZeroLength(t *testing.T) {
	t.Parallel()
	got := GeneratePasskeySession(0)
	if got != "" {
		t.Errorf("length=0: want empty string, got %q", got)
	}
}
