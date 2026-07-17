package main

// REST endpoints for the configurable error (404) page.
//
//   Admin (RequireAdmin):
//     GET  /api/v1/admin/branding/error-page          -- read config
//     PUT  /api/v1/admin/branding/error-page          -- write config (validated)
//     POST /api/v1/admin/branding/error-page/image    -- upload image -> data URI
//     POST /api/v1/admin/branding/error-page/preview  -- render a posted config
//   Public:
//     GET  /api/v1/branding/error-page                -- config for the SPA to
//                                                        render (404s happen
//                                                        pre-login too)
//   Internal (nginx error_page proxy target):
//     GET  /internal/error/404                         -- rendered page, 404 status
//
// The image endpoint is stateless: it validates and base64-encodes the upload
// into a data: URI and hands it back. The URI only becomes persistent when the
// client includes it in a subsequent PUT -- so an upload alone changes nothing.

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// handleGetErrorPageConfig returns the stored config (or defaults) as JSON.
func (g *Gateway) handleGetErrorPageConfig(w http.ResponseWriter, r *http.Request) {
	cfg := loadErrorPageConfig(r.Context(), g.dbManager.GetDB())
	respondWithJSON(w, http.StatusOK, cfg)
}

// handleUpdateErrorPageConfig validates and persists a full config document.
func (g *Gateway) handleUpdateErrorPageConfig(w http.ResponseWriter, r *http.Request) {
	var cfg ErrorPageConfig
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&cfg); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	if err := saveErrorPageConfig(r.Context(), g.dbManager.GetDB(), cfg); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]any{"status": "success"})
}

// handlePreviewErrorPage renders a posted config to HTML WITHOUT saving it, so the
// settings page can show the exact server render (including raw-HTML mode) in a
// sandboxed iframe.
func (g *Gateway) handlePreviewErrorPage(w http.ResponseWriter, r *http.Request) {
	var cfg ErrorPageConfig
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&cfg); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	// Preview honours the current input even if the operator has not ticked
	// Enabled yet -- they are looking AT the thing they are about to enable.
	cfg.Enabled = true
	html, err := renderErrorPage(cfg)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Render failed", err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(html)
}

// handleUploadErrorPageImage accepts a single image and returns it as a validated
// data: URI. It never touches the DB.
func (g *Gateway) handleUploadErrorPageImage(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(int64(maxImageBytes) + 4096); err != nil {
		respondWithError(w, http.StatusBadRequest, "Failed to parse upload", err)
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "No image provided (field name: image)", err)
		return
	}
	defer func() { _ = file.Close() }()

	// Read at most maxImageBytes+1 so we can tell "exactly at the cap" from "over".
	data, err := io.ReadAll(io.LimitReader(file, int64(maxImageBytes)+1))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Failed to read image", err)
		return
	}
	if len(data) > maxImageBytes {
		respondWithError(w, http.StatusBadRequest,
			fmt.Sprintf("Image exceeds %d KB", maxImageBytes/1024), nil)
		return
	}

	mime := imageMIMEFromFilenameAndBytes(header.Filename, data)
	if mime == "" {
		respondWithError(w, http.StatusBadRequest,
			"Unsupported image type (png, jpeg, webp, gif, svg only)", nil)
		return
	}

	uri := fmt.Sprintf("data:%s;base64,%s", mime, base64.StdEncoding.EncodeToString(data))
	respondWithJSON(w, http.StatusOK, map[string]any{"image_data_uri": uri})
}

// handlePublicErrorPageConfig exposes the config to the SPA. A 404 page has
// nothing to hide, and it must render before login too.
func (g *Gateway) handlePublicErrorPageConfig(w http.ResponseWriter, r *http.Request) {
	cfg := loadErrorPageConfig(r.Context(), g.dbManager.GetDB())
	respondWithJSON(w, http.StatusOK, cfg)
}

// imageMIMEFromFilenameAndBytes decides the MIME from magic bytes, falling back to
// the extension for SVG (which is text). Only the supported set returns non-empty.
func imageMIMEFromFilenameAndBytes(filename string, data []byte) string {
	switch {
	case len(data) >= 8 && string(data[:8]) == "\x89PNG\r\n\x1a\n":
		return "image/png"
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "image/jpeg"
	case len(data) >= 6 && (string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a"):
		return "image/gif"
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image/webp"
	case strings.HasSuffix(strings.ToLower(filename), ".svg") && looksLikeSVG(data):
		return "image/svg+xml"
	default:
		return ""
	}
}

// looksLikeSVG guards the extension-based SVG path with a light content check.
func looksLikeSVG(data []byte) bool {
	n := len(data)
	if n > 512 {
		n = 512
	}
	head := strings.ToLower(string(data[:n]))
	return strings.Contains(head, "<svg")
}
