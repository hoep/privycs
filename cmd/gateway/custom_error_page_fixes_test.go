package main

import (
	"strings"
	"testing"
)

// Off means the built-in page on every surface, as in the app.
func TestRenderErrorPage_DisabledIgnoresSavedTexts(t *testing.T) {
	cfg := defaultErrorPageConfig()
	cfg.Enabled = false
	cfg.Title = "Draft title not yet live"
	cfg.Mode = "html"
	cfg.CustomHTML = "<html><body>draft</body></html>"
	out, err := renderErrorPage(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "Draft title") || strings.Contains(string(out), "draft</body>") {
		t.Fatal("a disabled config must render the built-in page")
	}
	if !strings.Contains(string(out), "end of the Internet") {
		t.Error("built-in page expected")
	}
	cfg.Enabled = true
	cfg.Mode = "fields"
	out, _ = renderErrorPage(cfg)
	if !strings.Contains(string(out), "Draft title not yet live") {
		t.Error("an enabled config must render its texts")
	}
}

func TestValidErrorPageTarget(t *testing.T) {
	for _, ok := range []string{"", "/", "/dashboard", "/a/b?c=d", "https://app.example.com/dashboard", "http://example.com"} {
		if !validErrorPageTarget(ok) {
			t.Errorf("%q rejected", ok)
		}
	}
	for _, bad := range []string{"javascript:alert(1)", "JavaScript:alert(1)", "data:text/html,x", "//evil.example", "/\\evil.example",
		"https://", "ftp://example.com", "dashboard", "/a b", "vbscript:x"} {
		if validErrorPageTarget(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
	cfg := defaultErrorPageConfig()
	cfg.SecondaryTarget = "javascript:alert(1)"
	if err := validateErrorPageConfig(cfg); err == nil || !strings.Contains(err.Error(), "secondary_target") {
		t.Errorf("save must refuse a javascript: target, got %v", err)
	}
}
