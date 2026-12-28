package main

// Custom error (404) page: operator-configurable branding for every 404 surface
// -- nginx (via a proxied error_page), the Web Access proxy, and the in-app SPA.
//
// Storage: one system_config row, key custom_404.config, JSON. No migration; the
// key-value store already exists (mirrors auto_update.config). Global, one page
// for the whole deployment.
//
// Two render modes:
//   - "fields" (default): the built-in animated template, with operator-supplied
//     text, accent colour, an optional embedded image, and an animation toggle.
//   - "html": the operator's own full HTML document, served verbatim. Opt-in,
//     admin-only, and the operator owns whatever it contains.
//
// Why an embedded image and not a URL: the page is served from arbitrary proxy
// origins where "/logo.png" resolves against the BACKEND, not us. The image must
// travel inside the HTML as a data: URI, so it is capped hard (see maxImageBytes).

import (
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/url"
	"regexp"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
)

//go:embed assets/error_404.tmpl.html
var errorPageTemplateSource string

var errorPageTemplate = template.Must(
	template.New("error_page").Parse(errorPageTemplateSource))

const customErrorPageConfigKey = "custom_404.config"

// maxImageBytes caps the DECODED image. As a base64 data: URI it inflates ~33%,
// and it rides inside every 404 response body, so this is deliberately small.
const maxImageBytes = 200 * 1024

// hexColor matches a #rrggbb accent. Anything else falls back to the default so a
// bad value can never inject into the CSS context.
var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// dataImageURI matches an embedded raster/vector image. Only these ever reach the
// template's img src.
var dataImageURI = regexp.MustCompile(`^data:image/(png|jpeg|webp|gif|svg\+xml);base64,[A-Za-z0-9+/=]+$`)

// ErrorPageConfig is the stored, JSON-serialised configuration. It is also the
// exact shape the settings API reads and writes.
type ErrorPageConfig struct {
	Mode            string `json:"mode"`             // "fields" | "html"
	Enabled         bool   `json:"enabled"`          // false -> always the built-in default
	Code            string `json:"code"`             // "404"
	Kicker          string `json:"kicker"`           // small mono label
	Title           string `json:"title"`            // the headline (h2)
	Line1           string `json:"line1"`            // first paragraph
	Line2           string `json:"line2"`            // second paragraph
	ButtonLabel     string `json:"button_label"`     // primary button
	ButtonTarget    string `json:"button_target"`    // primary button href
	SecondaryLabel  string `json:"secondary_label"`  // optional second button
	SecondaryTarget string `json:"secondary_target"` // optional second button href
	Hint            string `json:"hint"`             // mono footer line
	Accent          string `json:"accent"`           // #rrggbb
	Animation       bool   `json:"animation"`        // scene/starfield motion
	ImageDataURI    string `json:"image_data_uri"`   // optional embedded image
	CustomHTML      string `json:"custom_html"`      // mode "html": full document
}

// defaultErrorPageConfig reproduces today's shipped page EXACTLY. Rendering these
// values through the template must equal the page we designed, so "disabled" and
// "never configured" both land on the same familiar 404.
func defaultErrorPageConfig() ErrorPageConfig {
	return ErrorPageConfig{
		Mode:            "fields",
		Enabled:         false,
		Code:            "404",
		Kicker:          "Error 404 · Route Not Found",
		Title:           "Congratulations! You found the end of the Internet.",
		Line1:           "There is nothing more to explore. Every packet that came this way has already fallen off the edge.",
		Line2:           "We suggest you read a book now.",
		ButtonLabel:     "Back to safety",
		ButtonTarget:    "/",
		SecondaryLabel:  "Privycs Dashboard",
		SecondaryTarget: "https://app.privycs.com/dashboard",
		Hint:            "// the last route drifted past the edge. nothing else out here.",
		Accent:          "#00cdab",
		Animation:       true,
	}
}

// effectiveConfig fills any zero-valued field from the default so a partial saved
// config can never render an empty page.
func (c ErrorPageConfig) effective() ErrorPageConfig {
	d := defaultErrorPageConfig()
	if c.Mode == "" {
		c.Mode = d.Mode
	}
	if c.Code == "" {
		c.Code = d.Code
	}
	if strings.TrimSpace(c.Title) == "" {
		c.Title = d.Title
	}
	if strings.TrimSpace(c.ButtonLabel) == "" {
		c.ButtonLabel = d.ButtonLabel
		c.ButtonTarget = d.ButtonTarget
	}
	if c.ButtonTarget == "" {
		c.ButtonTarget = "/"
	}
	if !hexColor.MatchString(c.Accent) {
		c.Accent = d.Accent
	}
	if c.Kicker == "" {
		c.Kicker = d.Kicker
	}
	return c
}

// errorPageTemplateData is what the template sees. Accent is template.CSS and the
// image is template.URL: both are validated above, and typing them keeps
// html/template from neutralising the value as it would an unknown string in a
// CSS / URL context.
type errorPageTemplateData struct {
	Code            string
	Kicker          string
	Title           string
	Line1           string
	Line2           string
	ButtonLabel     string
	ButtonTarget    string
	SecondaryLabel  string
	SecondaryTarget string
	Hint            string
	Accent          template.CSS
	Animation       bool
	ImageDataURI    template.URL
}

// renderErrorPage produces the final HTML. In "html" mode with a non-empty
// document it returns that verbatim; otherwise it renders the built-in template
// from the (defaulted, validated) fields.
func renderErrorPage(cfg ErrorPageConfig) ([]byte, error) {
	// Off means the built-in page, as in the app. Until v0.9.6.34 a disabled
	// config still rendered its saved texts here (nginx and Web Access), so
	// edits went live before the page was enabled.
	if !cfg.Enabled {
		cfg = defaultErrorPageConfig()
	}
	if cfg.Enabled && cfg.Mode == "html" && strings.TrimSpace(cfg.CustomHTML) != "" {
		return []byte(cfg.CustomHTML), nil
	}

	c := cfg.effective()
	img := ""
	if cfg.Enabled && dataImageURI.MatchString(cfg.ImageDataURI) {
		img = cfg.ImageDataURI
	}

	data := errorPageTemplateData{
		Code:            c.Code,
		Kicker:          c.Kicker,
		Title:           c.Title,
		Line1:           c.Line1,
		Line2:           c.Line2,
		ButtonLabel:     c.ButtonLabel,
		ButtonTarget:    c.ButtonTarget,
		SecondaryLabel:  c.SecondaryLabel,
		SecondaryTarget: c.SecondaryTarget,
		Hint:            c.Hint,
		Accent:          template.CSS(c.Accent), // #nosec G203 -- effective() lets only #rrggbb through
		Animation:       c.Animation,
		ImageDataURI:    template.URL(img), // #nosec G203 -- matched against dataImageURI above, only used as img src
	}

	var buf bytes.Buffer
	if err := errorPageTemplate.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("render error page: %w", err)
	}
	return buf.Bytes(), nil
}

// loadErrorPageConfig reads the stored config, or the defaults when the row is
// absent. A malformed row is treated as "not configured" rather than an error:
// a broken JSON blob must never take the 404 page down.
//
// An absent database is treated the same way. The intent above only covered a
// broken row, so a nil *sql.DB reached QueryRowContext and panicked -- taking
// down the very page that is supposed to be the last thing standing. Defaults
// are a complete, renderable configuration, so there is nothing to lose by
// falling back to them.
func loadErrorPageConfig(ctx context.Context, db *sql.DB) ErrorPageConfig {
	if db == nil {
		return defaultErrorPageConfig()
	}
	var raw sql.NullString
	err := repository.NewSystemConfigKVSQL(db).GetValueRow(ctx, customErrorPageConfigKey).Scan(&raw)
	if err != nil || !raw.Valid || strings.TrimSpace(raw.String) == "" {
		return defaultErrorPageConfig()
	}
	var cfg ErrorPageConfig
	if err := json.Unmarshal([]byte(raw.String), &cfg); err != nil {
		return defaultErrorPageConfig()
	}
	return cfg
}

// saveErrorPageConfig validates then persists the config.
func saveErrorPageConfig(ctx context.Context, db *sql.DB, cfg ErrorPageConfig) error {
	if err := validateErrorPageConfig(cfg); err != nil {
		return err
	}
	blob, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal error page config: %w", err)
	}
	return repository.NewSystemConfigKVSQL(db).UpsertValue(ctx, customErrorPageConfigKey, string(blob))
}

// validateErrorPageConfig rejects the inputs that would produce a broken or
// oversized page. It does NOT reject empty text fields -- effective() fills those.
func validateErrorPageConfig(cfg ErrorPageConfig) error {
	if cfg.Mode != "" && cfg.Mode != "fields" && cfg.Mode != "html" {
		return fmt.Errorf("mode must be \"fields\" or \"html\", got %q", cfg.Mode)
	}
	for name, target := range map[string]string{"button_target": cfg.ButtonTarget, "secondary_target": cfg.SecondaryTarget} {
		if !validErrorPageTarget(target) {
			return fmt.Errorf("%s must be a path such as /dashboard or an http(s) URL", name)
		}
	}
	if cfg.Accent != "" && !hexColor.MatchString(cfg.Accent) {
		return fmt.Errorf("accent must be a #rrggbb colour, got %q", cfg.Accent)
	}
	if cfg.ImageDataURI != "" {
		if !dataImageURI.MatchString(cfg.ImageDataURI) {
			return fmt.Errorf("image must be a data:image/... base64 URI")
		}
		// Rough decoded-size gate: base64 is ~4/3 of the bytes it encodes.
		if approx := len(cfg.ImageDataURI) / 4 * 3; approx > maxImageBytes {
			return fmt.Errorf("image exceeds %d KB", maxImageBytes/1024)
		}
	}
	return nil
}

// validErrorPageTarget accepts an empty target, a same-site path ("/x", not
// "//host"), or an absolute http(s) URL. The app renders targets as plain
// links, so a "javascript:" target must not be stored.
func validErrorPageTarget(t string) bool {
	if t == "" {
		return true
	}
	if strings.ContainsAny(t, " \t\r\n") {
		return false
	}
	if strings.HasPrefix(t, "/") {
		return !strings.HasPrefix(t, "//") && !strings.HasPrefix(t, "/\\")
	}
	u, err := url.Parse(t)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
