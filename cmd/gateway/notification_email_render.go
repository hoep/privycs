package main

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"sort"
	"strings"
)

// Notification rendering helpers.
//
// Centralises the look-and-feel of outbound notifications (branded responsive
// HTML email + plain-text fallback, and the Pushover HTML subset) so that the
// dispatcher only has to map a NotificationEvent onto these renderers.
//
// All colours are the Privycs design-system light-theme token HEX values
// (frontend/src/styles/themes/default.css). Email clients do not understand CSS
// variables or Tailwind classes, so the values are inlined as literal HEX.

// Design-system token HEX values (light theme).
// Source of truth: frontend/src/styles/themes/default.css (palette) and
// frontend/src/styles/console-kit.css (semantic --card/--fg/--line mappings).
// Non-CSS contexts (email HTML, canvas) must use these exact hex values — CSS
// variables are not available outside the browser.
const (
	dsColorPrimary    = "#00cdab" // --color-primary-500
	dsColorPrimary600 = "#00a489" // --color-primary-600
	dsColorSuccess    = "#22c55e" // --color-success / green-500
	dsColorWarning    = "#ffc107" // --color-warning / amber-400
	dsColorError      = "#ee423d" // --color-danger  (NOT #ef4444 — verified default.css)
	dsColorInfo       = "#3b82f6" // --color-info / blue-500

	dsTextPrimary   = "#111827" // --fg   / gray-900
	dsTextSecondary = "#374151" // --fg-2 / gray-700
	dsTextTertiary  = "#6b7280" // --fg-3 / gray-500
	dsCard          = "#ffffff" // --card / white
	dsPage          = "#f9fafb" // page background / gray-50
	dsSurface2      = "#f3f4f6" // surface-2 / alternate table rows / gray-100
	dsBorder        = "#e5e7eb" // --line / border / gray-200

	// dsFontSans is the full Inter font stack used throughout the app.
	// Email clients fall back gracefully if Inter is not loaded.
	dsFontSans = "'Inter',-apple-system,'Segoe UI','Roboto','Helvetica Neue','Arial',sans-serif"
)

// notificationSeverityColor maps an event severity onto the design-system
// accent HEX. Severity is a free-form string type (AlertSeverity) so both the
// canonical values (info/warning/critical) and the looser error/success that
// some events carry are handled.
func notificationSeverityColor(severity NotificationSeverity) string {
	switch strings.ToLower(string(severity)) {
	case "critical", "error":
		return dsColorError
	case "warning":
		return dsColorWarning
	case "success":
		return dsColorSuccess
	case "info":
		return dsColorInfo
	default:
		return dsColorInfo
	}
}

// notificationSeverityLabel returns an upper-case human label for the severity.
func notificationSeverityLabel(severity NotificationSeverity) string {
	s := strings.TrimSpace(string(severity))
	if s == "" {
		return "INFO"
	}
	return strings.ToUpper(s)
}

// getDashboardBaseURL resolves the gateway's public dashboard base URL from the
// same config source the OAuth service uses (config/privycs.json ->
// frontend.api_base_url). No hardcoded host: on miss it returns "" and callers
// simply omit the dashboard link.
func getDashboardBaseURL() string {
	configData, err := os.ReadFile(privycsConfigPath())
	if err != nil {
		return ""
	}
	var jsonConfig map[string]interface{}
	if err := json.Unmarshal(configData, &jsonConfig); err != nil {
		return ""
	}
	frontend, ok := jsonConfig["frontend"].(map[string]interface{})
	if !ok {
		return ""
	}
	baseURL, ok := frontend["api_base_url"].(string)
	if !ok {
		return ""
	}
	return strings.TrimRight(strings.TrimSpace(baseURL), "/")
}

// notificationDetailRow is a label/value pair shown in the email details table
// and the plain-text fallback.
type notificationDetailRow struct {
	Label string
	Value string
}

// buildNotificationDetailRows collects the non-empty event fields into ordered
// label/value rows. Empty values are omitted.
func buildNotificationDetailRows(event NotificationEvent) []notificationDetailRow {
	if event.details != nil {
		return event.details
	}
	rows := make([]notificationDetailRow, 0, 8)

	addRow := func(label, value string) {
		value = strings.TrimSpace(value)
		if value != "" {
			rows = append(rows, notificationDetailRow{Label: label, Value: value})
		}
	}

	r := event.reader
	addRow(r.t("Severity"), r.severity(event.Severity))
	addRow(r.t("Category"), r.t(string(event.Category)))
	addRow(r.t("Type"), string(event.Type))
	addRow(r.t("Source"), event.Source)
	addRow(r.t("Time"), r.time(event.Timestamp))

	// Surface any extra metadata the event carries (agent, interface, ...),
	// sorted for deterministic output. Skip empty values.
	if len(event.Metadata) > 0 {
		keys := make([]string, 0, len(event.Metadata))
		for k := range event.Metadata {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			addRow(r.t(prettifyMetadataKey(k)), fmt.Sprintf("%v", event.Metadata[k]))
		}
	}

	return rows
}

// prettifyMetadataKey turns snake_case metadata keys into Title Case labels.
func prettifyMetadataKey(key string) string {
	parts := strings.FieldsFunc(key, func(r rune) bool { return r == '_' || r == '-' })
	for i, p := range parts {
		if p == "" {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(parts, " ")
}

// renderNotificationEmailHTML builds the branded, responsive HTML email body
// (table-based, max-width 600px, inline styles). A <style> head block is
// included only for progressive enhancement (mobile tweaks); no layout relies
// on it.
func renderNotificationEmailHTML(event NotificationEvent, dashboardURL string) string {
	accent := notificationSeverityColor(event.Severity)
	severityLabel := html.EscapeString(event.reader.severity(event.Severity))
	rows := buildNotificationDetailRows(event)

	var detailsTable strings.Builder
	for i, row := range rows {
		bg := dsCard
		if i%2 == 1 {
			bg = dsSurface2
		}
		detailsTable.WriteString(fmt.Sprintf(
			`<tr>`+
				`<td style="padding:10px 16px;font-size:13px;color:%s;font-weight:600;white-space:nowrap;vertical-align:top;background:%s;border-bottom:1px solid %s;font-family:%s;">%s</td>`+
				`<td style="padding:10px 16px;font-size:13px;color:%s;vertical-align:top;background:%s;border-bottom:1px solid %s;word-break:break-word;font-family:%s;">%s</td>`+
				`</tr>`,
			dsTextTertiary, bg, dsBorder, dsFontSans, html.EscapeString(row.Label),
			dsTextSecondary, bg, dsBorder, dsFontSans, html.EscapeString(row.Value),
		))
	}

	// Optional dashboard button.
	dashboardButton := ""
	if dashboardURL != "" {
		dashboardButton = fmt.Sprintf(
			`<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="margin:24px 0 4px 0;">`+
				`<tr><td style="border-radius:10px;background:%s;">`+
				`<a href="%s" target="_blank" style="display:inline-block;padding:12px 26px;font-size:14px;font-weight:600;color:#ffffff;text-decoration:none;border-radius:10px;font-family:%s;">%s</a>`+
				`</td></tr></table>`,
			dsColorPrimary600, html.EscapeString(dashboardURL), dsFontSans, html.EscapeString(event.reader.t("View in dashboard")),
		)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="%s">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<meta name="x-apple-disable-message-reformatting">
<title>%s</title>
<style>
  @media only screen and (max-width:620px){
    .pvx-container{width:100%% !important;}
    .pvx-pad{padding-left:18px !important;padding-right:18px !important;}
  }
</style>
</head>
<body style="margin:0;padding:0;background:%s;font-family:%s;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%%" style="background:%s;">
<tr><td align="center" style="padding:24px 12px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="pvx-container" style="width:600px;max-width:600px;background:%s;border:1px solid %s;border-radius:16px;overflow:hidden;">
    <!-- Header: white bar, logo (cid:privycs-logo) + wordmark, bottom border -->
    <tr><td style="background:#ffffff;padding:16px 28px;border-bottom:1px solid %s;">
      <table role="presentation" cellpadding="0" cellspacing="0" border="0">
        <tr>
          <td style="vertical-align:middle;padding-right:10px;">
            <img src="cid:privycs-logo" alt="" width="30" height="30" style="display:inline-block;vertical-align:middle;border:0;">
          </td>
          <td style="vertical-align:middle;">
            <span style="display:block;font-size:17px;font-weight:700;letter-spacing:.2px;color:%s;font-family:%s;">Privycs</span>
            <span style="display:block;margin-top:1px;font-size:11px;font-weight:500;letter-spacing:.3px;color:#6b7280;font-family:'Inter',-apple-system,'Segoe UI','Roboto','Helvetica Neue','Arial',sans-serif;">Secure. Private. Simple.</span>
          </td>
        </tr>
      </table>
    </td></tr>
    <!-- Severity accent bar (4px) -->
    <tr><td style="height:4px;background:%s;line-height:4px;font-size:0;">&nbsp;</td></tr>
    <!-- Body -->
    <tr><td class="pvx-pad" style="padding:28px;">
      <span style="display:inline-block;padding:4px 12px;border-radius:999px;background:%s;color:#ffffff;font-size:11px;font-weight:700;letter-spacing:.6px;text-transform:uppercase;font-family:%s;">%s</span>
      <h1 style="margin:16px 0 8px 0;font-size:20px;line-height:1.3;color:%s;font-weight:700;font-family:%s;">%s</h1>
      <p style="margin:0 0 4px 0;font-size:15px;line-height:1.6;color:%s;font-family:%s;">%s</p>
      %s
      <!-- Details table -->
      <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%%" style="margin-top:24px;border:1px solid %s;border-radius:10px;border-collapse:separate;overflow:hidden;">
        %s
      </table>
    </td></tr>
    <!-- Footer -->
    <tr><td style="padding:18px 28px;background:%s;border-top:1px solid %s;">
      <p style="margin:0;font-size:12px;color:%s;line-height:1.5;font-family:%s;">%s &middot; %s</p>
    </td></tr>
  </table>
</td></tr>
</table>
</body>
</html>`,
		event.reader.htmlLanguage(),
		// <title>
		html.EscapeString(event.Title),
		// <body> bg, font
		dsPage, dsFontSans,
		// outer table bg
		dsPage,
		// card bg + border
		dsCard, dsBorder,
		// header bottom border
		dsBorder,
		// wordmark color + font
		dsTextPrimary, dsFontSans,
		// accent bar
		accent,
		// severity pill bg + font + label
		accent, dsFontSans, severityLabel,
		// h1 color + font + text
		dsTextPrimary, dsFontSans, html.EscapeString(event.Title),
		// message color + font + text
		dsTextSecondary, dsFontSans, html.EscapeString(event.Message),
		// dashboard button (pre-rendered)
		dashboardButton,
		// details table border
		dsBorder,
		// details table rows
		detailsTable.String(),
		// footer bg + border + text color + font + timestamp
		dsSurface2, dsBorder,
		dsTextTertiary, dsFontSans, html.EscapeString(event.reader.t("Privycs notification")), html.EscapeString(event.reader.time(event.Timestamp)),
	)
}

// renderNotificationEmailText builds the plain-text fallback body used in the
// multipart/alternative email for non-HTML clients.
func renderNotificationEmailText(event NotificationEvent, dashboardURL string) string {
	var b strings.Builder
	heading := event.reader.t("Privycs notification")
	b.WriteString(heading + "\n" + strings.Repeat("=", len([]rune(heading))) + "\n\n")
	b.WriteString(fmt.Sprintf("[%s] %s\n\n", event.reader.severity(event.Severity), event.Title))
	if strings.TrimSpace(event.Message) != "" {
		b.WriteString(event.Message)
		b.WriteString("\n\n")
	}

	for _, row := range buildNotificationDetailRows(event) {
		b.WriteString(fmt.Sprintf("%s: %s\n", row.Label, row.Value))
	}

	if dashboardURL != "" {
		b.WriteString(fmt.Sprintf("\n%s: %s\n", event.reader.t("View in dashboard"), dashboardURL))
	}

	return b.String()
}

// pushoverPriorityAndSound maps an event severity onto a Pushover priority
// (-2..2) and a fitting built-in sound.
//
//	critical / error -> high priority (1), siren
//	warning          -> normal priority (0), the user's sound
//	success          -> low priority (-1), magic
//	info / default    -> low priority (-1), incoming
//
// Note: priority 0 lets the SendNotification layer fall back to the user's
// configured default, and a sound the user chose replaces these.
func pushoverPriorityAndSound(severity NotificationSeverity) (int, string) {
	switch strings.ToLower(string(severity)) {
	case "critical", "error":
		return 1, "siren"
	case "warning":
		return 0, "pushover"
	case "success":
		return -1, "magic"
	case "info":
		return -1, "incoming"
	default:
		return -1, "incoming"
	}
}

// renderPushoverMessageHTML builds the Pushover message body using the Pushover
// HTML subset (<b> <i> <u> <a href> <font color>). It bolds the key fields and
// colours the severity badge with the design-system accent.
func renderPushoverMessageHTML(event NotificationEvent, dashboardURL string) string {
	accent := notificationSeverityColor(event.Severity)
	var b strings.Builder

	b.WriteString(fmt.Sprintf(`<font color="%s"><b>%s</b></font>`,
		accent, html.EscapeString(event.reader.severity(event.Severity))))
	b.WriteString("\n")

	if strings.TrimSpace(event.Message) != "" {
		b.WriteString(html.EscapeString(event.Message))
		b.WriteString("\n")
	}

	if src := strings.TrimSpace(event.Source); src != "" {
		b.WriteString(fmt.Sprintf("<b>%s:</b> %s\n", html.EscapeString(event.reader.t("Source")), html.EscapeString(src)))
	}
	if cat := strings.TrimSpace(string(event.Category)); cat != "" {
		b.WriteString(fmt.Sprintf("<b>%s:</b> %s\n", html.EscapeString(event.reader.t("Category")), html.EscapeString(event.reader.t(cat))))
	}
	b.WriteString(fmt.Sprintf("<b>%s:</b> %s", html.EscapeString(event.reader.t("Time")), html.EscapeString(event.reader.time(event.Timestamp))))

	return b.String()
}
