package services

import "testing"

// Golden values captured from the two byte-identical cmd/gateway originals
// (looksLikePlaintextPEM / ipsecLooksLikePEM) before consolidation. Pins the
// TrimSpace-then-prefix semantics, the case sensitivity, and the binary-envelope
// negative -- the last is the one that matters: a real AES-GCM envelope must
// report false so the tolerant accessor actually decrypts it.
func TestLooksLikePEM(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"", false},
		{"-----BEGIN CERTIFICATE-----", true},
		{"  \n\t-----BEGIN RSA PRIVATE KEY-----", true}, // leading whitespace trimmed
		{"not pem at all", false},
		{"garbage-----BEGIN", false},                 // marker not at start after trim
		{"\t-----BEGIN EC PRIVATE KEY-----\n", true}, // trailing whitespace ok
		{"-----begin lowercase", false},              // case-sensitive
		{"\x00\x01\x02binary", false},                // envelope-like binary -> must decrypt
	}
	for _, c := range cases {
		if got := LooksLikePEM(c.in); got != c.want {
			t.Errorf("LooksLikePEM(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
