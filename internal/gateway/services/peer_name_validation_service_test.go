package services

import "testing"

// Pins the peer-name char validator: no-space charset, placeholder, plain
// messages, empty -> nil (callers guard required). Captured from the two
// original cmd/gateway handlers.
func TestValidatePeerNameChars(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		wantMsg string // "" => valid (nil)
	}{
		{"valid", "laptop-alice", ""},
		{"empty -> nil (caller guards required)", "", ""},
		// A SPACE is allowed for peer names (unlike OpenVPN names) -- the charset
		// has no space. Pin that so a future "unify with OpenVPN" doesn't change it.
		{"space is allowed", "my peer", ""},
		{"shell meta -> invalid", "a;b", "peer_name contains invalid characters"},
		{"bracket -> invalid", "name[1]", "peer_name contains invalid characters"},
		{"placeholder", "example", "peer_name appears to be a placeholder - please provide a meaningful name"},
		// No alnum check: a dot is fine for peer names (unlike OpenVPN).
		{"dot allowed (no alnum check)", "host.local", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidatePeerNameChars(c.in)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidatePeerNameChars(%q) msg = %q, want %q", c.in, got, c.wantMsg)
			}
		})
	}
}
