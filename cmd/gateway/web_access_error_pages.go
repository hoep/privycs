package main

// Branded error (404) pages. The HTML itself comes from custom_error_page.go,
// which renders the operator's configuration (or the built-in default). This file
// is the delivery layer: it decides WHO gets the page and wires the three
// surfaces that serve it.
//
//   - Web Access proxy backends -> serveBranded404 (ModifyResponse)
//   - nginx                     -> HandleNginxErrorPage (error_page proxied here)
//   - the in-app SPA            -> reads the config over the settings API and
//                                  renders it natively (see the frontend)

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// clientWantsHTMLDocument reports whether the request is a browser NAVIGATION,
// i.e. a human about to look at a page.
//
// This gate is the whole safety story. An app behind the proxy uses 404 as data:
// the ProCon.IP pool controller's function.js probes paths and branches on the
// status, and handing it a styled HTML page where it expected its own 32-byte
// reply would be a silent behaviour change. Only swap the body when nobody is
// parsing it.
func clientWantsHTMLDocument(r *http.Request) bool {
	if !strings.Contains(r.Header.Get("Accept"), "text/html") {
		return false
	}
	// Fetch-metadata headers are sent by every current browser and are the
	// authoritative signal. Absent (curl, old clients) -> fall back to Accept.
	if mode := r.Header.Get("Sec-Fetch-Mode"); mode != "" && mode != "navigate" {
		return false
	}
	switch dest := r.Header.Get("Sec-Fetch-Dest"); dest {
	case "", "document", "iframe", "frame":
		return true
	default:
		return false
	}
}

// renderCurrentErrorPage loads the stored config and renders it, always returning
// usable HTML. A render failure (which template.Must makes near-impossible) falls
// back to a minimal built-in body so a 404 is never served empty.
func (g *Gateway) renderCurrentErrorPage(ctx context.Context) []byte {
	cfg := loadErrorPageConfig(ctx, g.dbManager.GetDB())
	html, err := renderErrorPage(cfg)
	if err != nil {
		return []byte(errorPageHardFallback)
	}
	return html
}

// errorPageHardFallback is the last resort if template rendering ever fails.
const errorPageHardFallback = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">` +
	`<title>404</title></head><body style="font-family:system-ui;text-align:center;padding:15vh 20px">` +
	`<h1 style="font-size:64px;margin:0">404</h1><p>Nothing more to explore here.</p></body></html>`

// serveBranded404 replaces the backend's 404 body with the configured page.
//
// It deliberately does NOT read the backend body first: there is nothing in it we
// want, and skipping the read also sidesteps backends that terminate an
// EOF-delimited 404 with a RST (see rewriteResponseBody).
func serveBranded404(resp *http.Response, page []byte) {
	if resp.Body != nil {
		_ = resp.Body.Close()
	}
	resp.Body = io.NopCloser(bytes.NewReader(page))
	resp.ContentLength = int64(len(page))
	resp.Header.Set("Content-Length", fmt.Sprintf("%d", len(page)))
	resp.Header.Set("Content-Type", "text/html; charset=utf-8")
	// The stored page is plain UTF-8; any encoding the backend announced for its
	// own body would make the client try to gunzip literal HTML.
	resp.Header.Del("Content-Encoding")
	resp.Header.Del("Content-Range")
	resp.Header.Del("Accept-Ranges")
}

// writeBranded404 renders the configured page and writes it as a 404 response.
// Shared by the nginx error_page target and the Web Access proxy's "unknown host"
// path (a typo'd subdomain that matches no resource).
func (g *Gateway) writeBranded404(w http.ResponseWriter, r *http.Request) {
	page := g.renderCurrentErrorPage(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write(page)
}

// HandleNginxErrorPage renders the configured page for nginx. nginx maps its own
// 404s here via `error_page 404 = @gw_error_page; location @gw_error_page {
// internal; proxy_pass http://127.0.0.1:8090/internal/error/404; }`. No auth: it
// is localhost-only (internal) and reveals nothing a 404 body would not.
func (g *Gateway) HandleNginxErrorPage(w http.ResponseWriter, r *http.Request) {
	g.writeBranded404(w, r)
}
