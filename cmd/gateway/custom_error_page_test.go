package main

// The render engine has three jobs and each has a way to go wrong silently:
//   1. inject operator text WITHOUT letting it break out into markup/script
//   2. reject an invalid accent / oversized image instead of shipping a broken page
//   3. serve raw-HTML mode verbatim, fields mode from the template
// All three are pinned here.

import (
	"strings"
	"testing"
)

func mustRender(t *testing.T, cfg ErrorPageConfig) string {
	t.Helper()
	b, err := renderErrorPage(cfg)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	return string(b)
}

// The default config must render the familiar page -- "disabled" and "never
// configured" both land here, so it has to be complete.
func TestCepDefaultRendersTheBuiltInPage(t *testing.T) {
	out := mustRender(t, defaultErrorPageConfig())
	for _, want := range []string{
		"end of the Internet",
		"read a book now",
		"<h1>404</h1>",
		"drifted past the edge",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("default page missing %q", want)
		}
	}
}

// THE injection test: operator text is data, never markup. A title with a script
// tag must arrive escaped, not live.
func TestCepFieldTextIsEscapedNotInjected(t *testing.T) {
	cfg := defaultErrorPageConfig()
	cfg.Enabled = true
	cfg.Title = `Pwned <script>alert(1)</script>`
	cfg.Line1 = `x" onload="evil()`
	out := mustRender(t, cfg)

	if strings.Contains(out, "<script>alert(1)</script>") {
		t.Error("a script tag in the title rendered LIVE -- operator text must be escaped")
	}
	if !strings.Contains(out, "&lt;script&gt;") {
		t.Error("the title should appear escaped in the output")
	}
}

// A bogus accent must never reach the CSS -- it falls back to the default colour.
func TestCepInvalidAccentFallsBackNotInjected(t *testing.T) {
	cfg := defaultErrorPageConfig()
	cfg.Enabled = true
	cfg.Accent = "red;} body{display:none} /*"
	out := mustRender(t, cfg)

	if strings.Contains(out, "display:none") {
		t.Error("a malicious accent broke into the stylesheet")
	}
	if !strings.Contains(out, "--teal:#00cdab") {
		t.Error("an invalid accent must fall back to the default colour")
	}
}

// A valid accent flows through to the CSS variable.
func TestCepValidAccentIsApplied(t *testing.T) {
	cfg := defaultErrorPageConfig()
	cfg.Enabled = true
	cfg.Accent = "#ff8800"
	out := mustRender(t, cfg)
	if !strings.Contains(out, "--teal:#ff8800") {
		t.Errorf("valid accent not applied; got stylesheet without it")
	}
}

// A valid embedded image replaces the SVG scene; a bogus one is dropped.
func TestCepImageEmbeddingAndRejection(t *testing.T) {
	cfg := defaultErrorPageConfig()
	cfg.Enabled = true
	cfg.ImageDataURI = "data:image/png;base64,iVBORw0KGgo="
	out := mustRender(t, cfg)
	if !strings.Contains(out, `src="data:image/png;base64,iVBORw0KGgo="`) {
		t.Error("a valid data-URI image must be embedded")
	}

	cfg.ImageDataURI = "https://evil.example/x.png"
	out = mustRender(t, cfg)
	if strings.Contains(out, "evil.example") {
		t.Error("a non-data image URL must never be embedded")
	}
}

// Raw-HTML mode serves the operator's document verbatim.
func TestCepHTMLModeServesVerbatim(t *testing.T) {
	cfg := defaultErrorPageConfig()
	cfg.Enabled = true
	cfg.Mode = "html"
	cfg.CustomHTML = "<!DOCTYPE html><title>mine</title><h1>Custom</h1>"
	out := mustRender(t, cfg)
	if out != cfg.CustomHTML {
		t.Errorf("html mode must serve the document verbatim, got: %s", out)
	}
}

// html mode with an empty document falls back to the template, not a blank page.
func TestCepHTMLModeEmptyFallsBackToTemplate(t *testing.T) {
	cfg := defaultErrorPageConfig()
	cfg.Enabled = true
	cfg.Mode = "html"
	cfg.CustomHTML = "   "
	out := mustRender(t, cfg)
	if !strings.Contains(out, "<h1>404</h1>") {
		t.Error("empty custom HTML must fall back to the rendered template")
	}
}

// Disabled config ignores custom fields entirely -> the default page.
func TestCepDisabledIgnoresCustomImageAndHTML(t *testing.T) {
	cfg := defaultErrorPageConfig()
	cfg.Enabled = false
	cfg.Mode = "html"
	cfg.CustomHTML = "<h1>should not appear</h1>"
	cfg.ImageDataURI = "data:image/png;base64,iVBORw0KGgo="
	out := mustRender(t, cfg)
	if strings.Contains(out, "should not appear") {
		t.Error("disabled config must not serve custom HTML")
	}
	if strings.Contains(out, "iVBORw0KGgo") {
		t.Error("disabled config must not embed the custom image")
	}
	if !strings.Contains(out, "<h1>404</h1>") {
		t.Error("disabled config must render the default page")
	}
}

// validateErrorPageConfig is the write-time gate.
func TestCepValidateRejectsBadInput(t *testing.T) {
	base := defaultErrorPageConfig()

	if err := validateErrorPageConfig(base); err != nil {
		t.Fatalf("the default config must validate: %v", err)
	}

	bad := base
	bad.Mode = "wat"
	if err := validateErrorPageConfig(bad); err == nil {
		t.Error("an unknown mode must be rejected")
	}

	bad = base
	bad.Accent = "notacolor"
	if err := validateErrorPageConfig(bad); err == nil {
		t.Error("a non-hex accent must be rejected")
	}

	bad = base
	bad.ImageDataURI = "data:text/html;base64,PHNjcmlwdD4="
	if err := validateErrorPageConfig(bad); err == nil {
		t.Error("a non-image data URI must be rejected")
	}

	bad = base
	bad.ImageDataURI = "data:image/png;base64," + strings.Repeat("A", maxImageBytes*2)
	if err := validateErrorPageConfig(bad); err == nil {
		t.Error("an oversized image must be rejected")
	}
}

// The image MIME sniffer accepts the supported set by magic bytes and rejects the
// rest -- a caller must not be able to smuggle a non-image through the filename.
func TestCepImageMIMESniffing(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n....")
	if got := imageMIMEFromFilenameAndBytes("x.png", png); got != "image/png" {
		t.Errorf("PNG magic -> %q, want image/png", got)
	}
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0}
	if got := imageMIMEFromFilenameAndBytes("x.jpg", jpeg); got != "image/jpeg" {
		t.Errorf("JPEG magic -> %q, want image/jpeg", got)
	}
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)
	if got := imageMIMEFromFilenameAndBytes("x.svg", svg); got != "image/svg+xml" {
		t.Errorf("SVG -> %q, want image/svg+xml", got)
	}
	// A PDF renamed to .png must be rejected: magic bytes win.
	pdf := []byte("%PDF-1.7 ....")
	if got := imageMIMEFromFilenameAndBytes("x.png", pdf); got != "" {
		t.Errorf("a PDF renamed .png must be rejected, got %q", got)
	}
	// An HTML file renamed .svg without an <svg> tag must be rejected.
	if got := imageMIMEFromFilenameAndBytes("x.svg", []byte("<html>nope</html>")); got != "" {
		t.Errorf("non-SVG content with .svg name must be rejected, got %q", got)
	}
}
