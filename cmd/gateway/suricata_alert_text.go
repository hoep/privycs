package main

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// PostgreSQL text and jsonb columns cannot hold a NUL character, and text
// columns reject invalid UTF-8. Alert fields such as the HTTP URL, user agent
// and payload come from the inspected traffic, so an attacker decides what is
// in them: an alert carrying a NUL byte failed to store ("invalid byte
// sequence for encoding UTF8: 0x00") and was lost.

// pgSafeText drops NUL characters and replaces invalid UTF-8.
func pgSafeText(s string) string {
	if strings.IndexByte(s, 0) < 0 && utf8.ValidString(s) {
		return s
	}
	return strings.ReplaceAll(strings.ToValidUTF8(s, "\uFFFD"), "\x00", "")
}

// sanitizeAlertText applies pgSafeText to every text field of the alert.
func sanitizeAlertText(a *SuricataAlert) {
	for _, f := range []*string{
		&a.InIface, &a.EventType, &a.SrcIP, &a.DestIP, &a.Proto,
		&a.Signature, &a.Category, &a.Severity, &a.Action,
		&a.HTTPHostname, &a.HTTPURL, &a.HTTPMethod, &a.HTTPUserAgent, &a.PayloadPrintable,
	} {
		*f = pgSafeText(*f)
	}
}

// pgSafeJSON returns the JSON document with NUL characters removed from its
// strings (jsonb rejects the \u0000 escape). Documents without one are
// returned unchanged.
func pgSafeJSON(raw string) (string, error) {
	if !strings.Contains(raw, `\u0000`) && strings.IndexByte(raw, 0) < 0 && utf8.ValidString(raw) {
		return raw, nil
	}
	var v interface{}
	if err := json.Unmarshal([]byte(pgSafeText(raw)), &v); err != nil {
		return "", err
	}
	out, err := json.Marshal(pgSafeJSONValue(v))
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func pgSafeJSONValue(v interface{}) interface{} {
	switch t := v.(type) {
	case string:
		return pgSafeText(t)
	case []interface{}:
		for i := range t {
			t[i] = pgSafeJSONValue(t[i])
		}
		return t
	case map[string]interface{}:
		out := make(map[string]interface{}, len(t))
		for k, val := range t {
			out[pgSafeText(k)] = pgSafeJSONValue(val)
		}
		return out
	}
	return v
}
