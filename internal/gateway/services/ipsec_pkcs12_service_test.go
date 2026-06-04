package services

import (
	"strings"
	"testing"
)

// RandomPKCS12Password is non-deterministic; pin its invariants: length 12,
// every char drawn from the ambiguity-free alphabet (no I/O/0/1/l), and
// uniqueness across calls.
func TestRandomPKCS12Password(t *testing.T) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghjkmnpqrstuvwxyz23456789"

	pw, err := RandomPKCS12Password()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pw) != 12 {
		t.Errorf("length = %d, want 12", len(pw))
	}
	for i, c := range pw {
		if !strings.ContainsRune(alphabet, c) {
			t.Errorf("char %d = %q not in ambiguity-free alphabet", i, c)
		}
	}
	// Ambiguous chars must never appear.
	for _, bad := range []string{"I", "O", "0", "1", "l"} {
		if strings.Contains(pw, bad) {
			t.Errorf("password %q contains ambiguous char %q", pw, bad)
		}
	}

	// Uniqueness across calls.
	seen := map[string]struct{}{pw: {}}
	for i := 0; i < 50; i++ {
		p, err := RandomPKCS12Password()
		if err != nil {
			t.Fatalf("iteration %d: %v", i, err)
		}
		if _, dup := seen[p]; dup {
			t.Errorf("duplicate password generated: %q", p)
		}
		seen[p] = struct{}{}
	}
}
