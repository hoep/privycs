package main

import (
	"encoding/json"
	"testing"
)

func TestPasskeyOriginInScope(t *testing.T) {
	cases := map[string]bool{
		"https://zerotrust.privycs.org":   true,
		"https://zerotrust.privycs.org/":  true,
		"https://privycs.org":             true,
		"http://zerotrust.privycs.org":    false, // not https
		"https://privycs.org.evil.com":    false, // other domain
		"https://evilprivycs.org":         false, // suffix without dot
		"https://zerotrust.privycs.org/x": false, // not a bare origin
		"not a url":                       false,
	}
	for in, want := range cases {
		if got := passkeyOriginInScope(in, "privycs.org"); got != want {
			t.Errorf("passkeyOriginInScope(%q) = %v, want %v", in, got, want)
		}
	}
}

// A console under its own name must be an allowed origin; origins outside the
// RP ID domain from the same config must not.
func TestNewPasskeyService_AcceptsConfiguredConsoleOrigin(t *testing.T) {
	svc, err := NewPasskeyService(nil, "privycs.org", "http://localhost:8090",
		"https://zerotrust.privycs.org", "https://other.example.com", "http://localhost:3000")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, o := range svc.webAuthn.Config.RPOrigins {
		got[o] = true
	}
	if !got["https://zerotrust.privycs.org"] {
		t.Errorf("console origin missing: %v", svc.webAuthn.Config.RPOrigins)
	}
	if got["https://other.example.com"] || got["http://localhost:3000"] {
		t.Errorf("out-of-scope origin accepted: %v", svc.webAuthn.Config.RPOrigins)
	}
}

func TestConsoleOriginsFromConfig(t *testing.T) {
	var cfg map[string]interface{}
	if err := json.Unmarshal([]byte(`{"gateway":{"cors_origins":["https://vpn.example.com",""]},"frontend":{"api_base_url":"https://vpn.example.com"}}`), &cfg); err != nil {
		t.Fatal(err)
	}
	got := consoleOriginsFromConfig(cfg)
	if len(got) != 2 || got[0] != "https://vpn.example.com" || got[1] != "https://vpn.example.com" {
		t.Fatalf("got %v", got)
	}
}
