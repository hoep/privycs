package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeLoginURLConfig(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "privycs.json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// The console URL from the installer wins: a demo on zerotrust.example.org
// must not send users to app.example.org or to the bare hostname.
func TestBuildLoginURL_UsesConfiguredConsoleURL(t *testing.T) {
	t.Setenv("PRIVYCS_CONFIG", writeLoginURLConfig(t, `{"frontend":{"api_base_url":"https://zerotrust.example.org/"}}`))
	h := &WebAccessProxyHandler{gateway: &Gateway{}}
	got := h.buildLoginURL("https://wiki.zerotrust.example.org/")
	want := "https://zerotrust.example.org/login?redirect=https%3A%2F%2Fwiki.zerotrust.example.org%2F"
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestConsoleBaseURLFromConfig(t *testing.T) {
	cases := map[string]string{
		`{"frontend":{"api_base_url":"https://console.example.org"}}`:      "https://console.example.org",
		`{"frontend":{"api_base_url":"https://console.example.org/x/y"}}`:  "https://console.example.org",
		`{"frontend":{"api_base_url":"http://console.example.org"}}`:       "",
		`{"frontend":{"api_base_url":""}}`:                                 "",
		`{"frontend":{}}`:                                                  "",
		`not json`:                                                         "",
		`{"frontend":{"api_base_url":"https://console.example.org:8443"}}`: "https://console.example.org:8443",
	}
	for body, want := range cases {
		if got := consoleBaseURLFromConfig(writeLoginURLConfig(t, body)); got != want {
			t.Errorf("%s: got %q, want %q", body, got, want)
		}
	}
	if got := consoleBaseURLFromConfig(filepath.Join(t.TempDir(), "missing.json")); got != "" {
		t.Errorf("missing file: got %q", got)
	}
}

// Without a configured console URL the old fallback (hostname) still applies.
func TestBuildLoginURL_FallsBackWithoutConfig(t *testing.T) {
	t.Setenv("PRIVYCS_CONFIG", writeLoginURLConfig(t, `{}`))
	h := &WebAccessProxyHandler{gateway: &Gateway{}}
	got := h.buildLoginURL("https://wiki.example.org/")
	if !strings.HasPrefix(got, "https://") || !strings.Contains(got, "/login?redirect=") {
		t.Fatalf("got %s", got)
	}
}
