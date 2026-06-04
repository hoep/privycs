package services

import "testing"

func TestSanitizeAgentID(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"already safe", "agent-01", "agent-01"},
		{"uppercased to lower", "MyHost", "myhost"},
		{"dot to hyphen", "host.example.com", "host-example-com"},
		{"underscore to hyphen", "my_host", "my-host"},
		{"space to hyphen", "my host", "my-host"},
		{"trims leading/trailing hyphens", ".host.", "host"},
		{"collapses nothing -- consecutive separators kept", "a..b", "a--b"},
		{"drops disallowed punctuation", "a@b!c", "abc"},
		{"empty falls back to unknown", "", "unknown"},
		{"all-separators trims to empty -> unknown", "...", "unknown"},
		{"only disallowed chars -> unknown", "@@@", "unknown"},
		// Multi-byte UTF-8: ToLower keeps the rune, but the byte-wise loop
		// drops each continuation byte -> the rune vanishes entirely.
		{"utf8 runes dropped byte-wise", "café", "caf"},
		{"mixed digits and case", "Server2.LAN", "server2-lan"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := SanitizeAgentID(c.in); got != c.want {
				t.Errorf("SanitizeAgentID(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestSanitizeChainName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"alice", "alice"},
		{"user-123", "user_123"}, // hyphen -> underscore
		{"a.b@c", "a_b_c"},       // dots/at -> underscore
		{"UUID-with-DASHES-99", "UUID_with_DASHES_99"},
		{"", ""},
		// 30 chars -> truncated to 28
		{"abcdefghijklmnopqrstuvwxyz0123456789", "abcdefghijklmnopqrstuvwxyz01"},
	}
	for _, c := range cases {
		if got := SanitizeChainName(c.in); got != c.want {
			t.Errorf("SanitizeChainName(%q) = %q, want %q (len %d)", c.in, got, c.want, len(got))
		}
	}
}

// Golden values captured from the original cmd/gateway sanitizeFilename before
// extraction. RUNE-wise: empty -> "privycs-vpn"; multi-byte rune collapses to a
// single '-'; space and any other unsafe rune -> '-'; [a-zA-Z0-9-_.] preserved.
func TestSanitizeFilename(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", "privycs-vpn"},                  // empty fallback
		{"VPN Connection", "VPN-Connection"}, // space -> hyphen, case preserved
		{"my.cert_name-1", "my.cert_name-1"}, // dot/underscore/hyphen preserved
		{"a/b\\c:d*e", "a-b-c-d-e"},          // path/glob chars -> hyphen
		{"café", "caf-"},                     // rune-wise: é is ONE rune -> ONE hyphen
		{"  ", "--"},                         // each space -> hyphen
		{"!!!", "---"},                       // each punct -> hyphen
	}
	for _, c := range cases {
		if got := SanitizeFilename(c.in); got != c.want {
			t.Errorf("SanitizeFilename(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// Golden values captured from the original cmd/gateway sanitizeCertName (==
// sanitizeCertNameForPath) before extraction. BYTE-wise: empty -> "cert"; each
// byte of a multi-byte rune becomes its own '_'; space and any other unsafe byte
// -> '_'; [a-zA-Z0-9-_.] preserved. Contrast café below with the rune-wise
// SanitizeFilename above -- this is the deliberate behavioral difference.
func TestSanitizeCertName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", "cert"},                         // empty fallback
		{"VPN Connection", "VPN_Connection"}, // space -> underscore
		{"my.cert_name-1", "my.cert_name-1"}, // dot/underscore/hyphen preserved
		{"a/b\\c:d*e", "a_b_c_d_e"},          // path/glob chars -> underscore
		{"café", "caf__"},                    // byte-wise: é is TWO bytes -> TWO underscores
		{"  ", "__"},                         // each space -> underscore
		{"!!!", "___"},                       // each punct -> underscore
	}
	for _, c := range cases {
		if got := SanitizeCertName(c.in); got != c.want {
			t.Errorf("SanitizeCertName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
