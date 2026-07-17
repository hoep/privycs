package main

// The branded 404 has two ways to go wrong, and both are silent:
//   1. serving it to a machine that was parsing the status/body itself
//   2. shipping a page the CSP then refuses to render
// Both are pinned here.

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// clientWantsHTMLDocument -- the gate that keeps proxied apps working
// ---------------------------------------------------------------------------

func TestWaepOnlyRealNavigationsGetTheBrandedPage(t *testing.T) {
	cases := []struct {
		name   string
		accept string
		mode   string
		dest   string
		want   bool
		why    string
	}{
		{"browser navigation", "text/html,application/xhtml+xml", "navigate", "document", true,
			"a human typing a URL is exactly who the page is for"},
		{"frame navigation", "text/html", "navigate", "frame", true,
			"the ProCon.IP frameset loads its pages as frames -- still a human looking at it"},
		{"curl / old client", "text/html", "", "", true,
			"no fetch-metadata -> Accept is all we have, and it asked for html"},
		{"XHR expecting data", "*/*", "cors", "empty", false,
			"function.js branches on the 404 status; a styled page would be a silent behaviour change"},
		{"XHR that tolerates html", "text/html", "cors", "empty", false,
			"Accept alone must not win: fetch-metadata says nobody is looking at this"},
		{"script tag", "*/*", "no-cors", "script", false, "an asset fetch is not a navigation"},
		{"stylesheet", "text/css,*/*", "no-cors", "style", false, "an asset fetch is not a navigation"},
		{"image", "image/webp,*/*", "no-cors", "image", false, "an asset fetch is not a navigation"},
		{"JSON API call", "application/json", "cors", "empty", false, "a client parsing JSON must not get html"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/nope", nil)
			r.Header.Set("Accept", c.accept)
			if c.mode != "" {
				r.Header.Set("Sec-Fetch-Mode", c.mode)
			}
			if c.dest != "" {
				r.Header.Set("Sec-Fetch-Dest", c.dest)
			}
			if got := clientWantsHTMLDocument(r); got != c.want {
				t.Errorf("clientWantsHTMLDocument = %v, want %v -- %s", got, c.want, c.why)
			}
		})
	}
}

// writeBranded404 must emit a 404 with the rendered page -- the path a typo'd
// subdomain (no matching resource) and the nginx error_page target both take.
func TestWaepWriteBranded404Emits404WithPage(t *testing.T) {
	// No sqlmock expectation queued -> the system_config read errors ->
	// loadErrorPageConfig falls back to defaults, which is exactly the path an
	// unconfigured box takes.
	g, _ := t12SvcNewGateway(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/whatever", nil)

	g.writeBranded404(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("want html, got %q", ct)
	}
	if !strings.Contains(rec.Body.String(), "end of the Internet") {
		t.Error("the branded page must be written for an unknown host")
	}
}

// defaultRenderedPage is the built-in page as bytes -- the source the page-content
// assertions grep, now that the page is rendered from a template rather than a
// static embed.
func defaultRenderedPage(t *testing.T) string {
	t.Helper()
	b, err := renderErrorPage(defaultErrorPageConfig())
	if err != nil {
		t.Fatalf("default page must render: %v", err)
	}
	return string(b)
}

// ---------------------------------------------------------------------------
// serveBranded404
// ---------------------------------------------------------------------------

// waepClosingBody records whether the backend body was closed. Leaking it would
// hold the upstream connection open for the life of the process.
type waepClosingBody struct {
	*strings.Reader
	closed bool
}

func (b *waepClosingBody) Close() error { b.closed = true; return nil }

func TestWaepServeBranded404ReplacesBodyAndHeaders(t *testing.T) {
	backendBody := &waepClosingBody{Reader: strings.NewReader("File open fault/gui/login.html")}
	resp := &http.Response{
		StatusCode: http.StatusNotFound,
		Header: http.Header{
			"Content-Type":     []string{"text/html"},
			"Content-Encoding": []string{"gzip"},
			"Content-Length":   []string{"29"},
		},
		Body: backendBody,
	}

	page := []byte(defaultRenderedPage(t))
	serveBranded404(resp, page)

	if !backendBody.closed {
		t.Error("the backend body must be closed, otherwise the upstream connection leaks")
	}

	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("branded body must be readable: %v", err)
	}
	if !strings.Contains(string(got), "end of the Internet") {
		t.Errorf("the branded page must be served, got %d bytes", len(got))
	}
	if strings.Contains(string(got), "File open fault") {
		t.Error("the backend's raw 404 body must not survive")
	}
	// A stale Content-Encoding makes the client try to gunzip literal HTML.
	if enc := resp.Header.Get("Content-Encoding"); enc != "" {
		t.Errorf("Content-Encoding must be dropped, got %q", enc)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type must announce html, got %q", ct)
	}
	// A Content-Length inherited from the backend truncates the page.
	if resp.Header.Get("Content-Length") != strconv.Itoa(len(got)) {
		t.Errorf("Content-Length must match the page: header %q, actual %d",
			resp.Header.Get("Content-Length"), len(got))
	}
	if resp.ContentLength != int64(len(got)) {
		t.Errorf("resp.ContentLength = %d, want %d", resp.ContentLength, len(got))
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("the status must stay 404, got %d", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------------
// the page itself
// ---------------------------------------------------------------------------

// The app site sends `script-src 'self'` with NO 'unsafe-inline'. An inline
// <script> would be silently refused by the browser -- the page would still
// render, just with whatever the script was supposed to do missing. Nothing at
// runtime would tell us. So: no script tags, ever.
func TestWaepPageCarriesNoInlineScript(t *testing.T) {
	if strings.Contains(strings.ToLower(defaultRenderedPage(t)), "<script") {
		t.Error("the 404 page must not contain a <script> tag: the app site's CSP is " +
			"script-src 'self' (no unsafe-inline), so it would be blocked. Theme via CSS " +
			"prefers-color-scheme instead.")
	}
}

// The page is served from arbitrary proxy origins with no CDN/font allowance. A
// 404 page whose own assets 404 is not a page, it is an apology. Outbound LINKS
// are fine (the user clicks those); what must not exist is anything the page
// FETCHES to render itself.
func TestWaepPageIsSelfContained(t *testing.T) {
	lower := strings.ToLower(defaultRenderedPage(t))
	for _, forbidden := range []string{
		"<script",                // no JS at all, external or otherwise
		"<link rel=\"stylesheet", // no external CSS
		"@import",                // no CSS-level fetch
		"fonts.googleapis",       // no webfonts: system stack only
		"fonts.gstatic",
		"cdn.",
	} {
		if strings.Contains(lower, forbidden) {
			t.Errorf("the page must render with zero external requests: found %q", forbidden)
		}
	}
}

// Both themes must actually be described, and motion must be optional.
func TestWaepPageSupportsBothThemesAndReducedMotion(t *testing.T) {
	for _, want := range []string{
		"prefers-color-scheme:dark",
		"prefers-reduced-motion:reduce",
	} {
		if !strings.Contains(strings.ReplaceAll(defaultRenderedPage(t), " ", ""), want) {
			t.Errorf("the page must honour %q", want)
		}
	}
}

// The copy the owner asked for, pinned so a future edit cannot quietly lose it.
func TestWaepPageCarriesTheRequestedCopy(t *testing.T) {
	for _, want := range []string{
		"end of the Internet",
		"nothing more to explore",
		"read a book",
	} {
		if !strings.Contains(defaultRenderedPage(t), want) {
			t.Errorf("the 404 copy must contain %q", want)
		}
	}
}
