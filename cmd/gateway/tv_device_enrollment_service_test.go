package main

import (
	"regexp"
	"strings"
	"testing"
)

func TestGenerateTVUserCode_FormatAndCharset(t *testing.T) {
	re := regexp.MustCompile(`^[` + tvUserCodeCharset + `]{4}-[` + tvUserCodeCharset + `]{4}$`)
	for i := 0; i < 200; i++ {
		code, err := generateTVUserCode()
		if err != nil {
			t.Fatalf("generateTVUserCode: %v", err)
		}
		if !re.MatchString(code) {
			t.Fatalf("code %q does not match XXXX-XXXX over the unambiguous charset", code)
		}
		// No visually ambiguous characters anywhere.
		for _, bad := range []string{"0", "O", "1", "I", "L"} {
			if strings.Contains(code, bad) {
				t.Errorf("code %q contains ambiguous character %q", code, bad)
			}
		}
	}
}

func TestGenerateTVDeviceCode_256BitHex(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		dc, err := generateTVDeviceCode()
		if err != nil {
			t.Fatalf("generateTVDeviceCode: %v", err)
		}
		if len(dc) != 64 { // 32 bytes -> 64 hex chars -> 256 bit
			t.Fatalf("device code length = %d, want 64", len(dc))
		}
		if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(dc) {
			t.Fatalf("device code %q is not lowercase hex", dc)
		}
		if seen[dc] {
			t.Fatalf("device code collision: %q", dc)
		}
		seen[dc] = true
	}
}

func TestNormalizeTVUserCode(t *testing.T) {
	cases := []struct{ in, want string }{
		{"WDJB-MJHT", "WDJBMJHT"},
		{"wdjb-mjht", "WDJBMJHT"},
		{"  wdjb-mjht ", "WDJBMJHT"},
		{"WDJB MJHT", "WDJBMJHT"},
		{"wdjbmjht", "WDJBMJHT"},
	}
	for _, c := range cases {
		if got := normalizeTVUserCode(c.in); got != c.want {
			t.Errorf("normalizeTVUserCode(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestHumanizeTVClient(t *testing.T) {
	cases := []struct{ in, want string }{
		{"appletv", "Apple TV"},
		{"androidtv", "Android TV"},
		{"unknown", "TV"},
	}
	for _, c := range cases {
		if got := humanizeTVClient(c.in); got != c.want {
			t.Errorf("humanizeTVClient(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
