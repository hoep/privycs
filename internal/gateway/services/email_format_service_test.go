package services

// Ported from cmd/gateway/email_validation_test.go (the IsValidEmail +
// Convert* leaf tests). The SMTP-config validator tests stay in cmd/gateway.

import (
	"strings"
	"testing"
)

func TestIsValidEmail(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		// Happy paths
		{"a@b.c", true},
		{"alice@example.com", true},
		{"x.y+tag@sub.example.co.uk", true},
		// Length boundaries
		{"a@b.", false}, // 4 chars < 5
		{strings.Repeat("a", 250) + "@b.c", false}, // > 254 chars
		// Structural: @ symbol
		{"no-at-symbol", false},
		{"@nolocal.com", false},
		{"trailing-at@", false},
		// Local part length
		{strings.Repeat("a", 65) + "@b.c", false}, // local > 64
		// Domain length
		{"a@" + strings.Repeat("b", 251) + ".c", false}, // domain >253
		// Domain must contain a dot
		{"a@nodotdomain", false},
		// Empty local
		{"@b.c", false},
		// Empty domain after @
		{"a@", false},
	}
	for _, c := range cases {
		if got := IsValidEmail(c.in); got != c.want {
			t.Errorf("IsValidEmail(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestConvertEncryptionType(t *testing.T) {
	cases := map[string]string{
		"tls":      "STARTTLS",
		"TLS":      "STARTTLS",
		"starttls": "STARTTLS",
		"ssl":      "SSL",
		"SSL":      "SSL",
		"none":     "NONE",
		"NONE":     "NONE",
		"unknown":  "STARTTLS", // default branch
		"":         "STARTTLS",
	}
	for in, want := range cases {
		if got := ConvertEncryptionType(in); got != want {
			t.Errorf("ConvertEncryptionType(%q) = %q want %q", in, got, want)
		}
	}
}

func TestConvertSecurityTypeToFrontend(t *testing.T) {
	// Special case: STARTTLS maps to "TLS" for legacy frontend compatibility.
	if got := ConvertSecurityTypeToFrontend("STARTTLS"); got != "TLS" {
		t.Errorf("STARTTLS should map to TLS, got %q", got)
	}
	// Other types are just lowercased pass-through.
	if got := ConvertSecurityTypeToFrontend("SSL"); got != "ssl" {
		t.Errorf("SSL -> %q want ssl", got)
	}
	if got := ConvertSecurityTypeToFrontend("NONE"); got != "none" {
		t.Errorf("NONE -> %q want none", got)
	}
}
