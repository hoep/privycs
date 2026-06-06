package services

import (
	"strings"
	"testing"
)

func TestValidateOpenVPNCAName(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		wantMsg string // "" => valid (nil)
	}{
		{"valid simple", "my-ca", ""},
		{"empty -> required", "", "name is required"},
		{"exactly 64 chars -> valid (boundary)", strings.Repeat("a", 64), ""},
		{"65 chars -> too long", strings.Repeat("a", 65), "name must be 64 characters or less"},
		// Doc-bug pin: the comment claims a charset rule, but only length is
		// enforced -> names with dots/spaces are ACCEPTED.
		{"dotted name ACCEPTED (no charset check)", "ca.example.com", ""},
		{"spaced name ACCEPTED (no charset check)", "my ca", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ve := ValidateOpenVPNCAName(c.in)
			got := ""
			if ve != nil {
				got = ve.Msg
			}
			if got != c.wantMsg {
				t.Errorf("ValidateOpenVPNCAName(%q) = %q, want %q", c.in, got, c.wantMsg)
			}
		})
	}
}
