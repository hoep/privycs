package services

// Tests for database_data_converters.go -- all 8 funcs were at 0%%.
// Pure helpers, no DB. PostgreSQL's database/sql driver hands back
// numeric columns as int64 / float64 depending on column type; these
// converters protect the consuming code from having to remember which
// is which. Tests pin the type-switch matrix per func + the "missing
// key" fallback contract.

import (
	"strings"
	"testing"
)

// ============================================================================
// getDBInt64Value -- accept int64 / int / float64; missing -> fallback
// ============================================================================

func TestGetDBInt64Value(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		data     map[string]interface{}
		key      string
		fallback int64
		want     int64
	}{
		{"int64 passthrough", map[string]interface{}{"k": int64(42)}, "k", 0, 42},
		{"int promoted", map[string]interface{}{"k": int(99)}, "k", 0, 99},
		{"float64 truncated", map[string]interface{}{"k": float64(3.9)}, "k", 0, 3},
		{"missing key -> fallback", map[string]interface{}{}, "k", -1, -1},
		{"nil value -> fallback", map[string]interface{}{"k": nil}, "k", -7, -7},
		{"unsupported type -> fallback", map[string]interface{}{"k": "string-not-numeric"}, "k", 5, 5},
	}
	for _, c := range cases {
		got := GetDBInt64Value(c.data, c.key, c.fallback)
		if got != c.want {
			t.Errorf("%s: got %d want %d", c.name, got, c.want)
		}
	}
}

// ============================================================================
// getDBFloat64Value
// ============================================================================

func TestGetDBFloat64Value(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		data     map[string]interface{}
		key      string
		fallback float64
		want     float64
	}{
		{"float64 passthrough", map[string]interface{}{"k": float64(3.14)}, "k", 0, 3.14},
		{"int promoted", map[string]interface{}{"k": int(5)}, "k", 0, 5},
		{"int64 promoted", map[string]interface{}{"k": int64(7)}, "k", 0, 7},
		{"missing key -> fallback", map[string]interface{}{}, "k", -1.5, -1.5},
		{"nil value -> fallback", map[string]interface{}{"k": nil}, "k", 9.5, 9.5},
		{"unsupported type -> fallback", map[string]interface{}{"k": "nope"}, "k", 2.5, 2.5},
	}
	for _, c := range cases {
		got := GetDBFloat64Value(c.data, c.key, c.fallback)
		if got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

// ============================================================================
// getDBIntValue
// ============================================================================

func TestGetDBIntValue(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		data     map[string]interface{}
		key      string
		fallback int
		want     int
	}{
		{"int passthrough", map[string]interface{}{"k": int(42)}, "k", 0, 42},
		{"int64 narrowed", map[string]interface{}{"k": int64(99)}, "k", 0, 99},
		{"float64 truncated", map[string]interface{}{"k": float64(3.7)}, "k", 0, 3},
		{"missing key -> fallback", map[string]interface{}{}, "k", -1, -1},
		{"nil value -> fallback", map[string]interface{}{"k": nil}, "k", 7, 7},
		{"unsupported type -> fallback", map[string]interface{}{"k": true}, "k", 5, 5},
	}
	for _, c := range cases {
		got := GetDBIntValue(c.data, c.key, c.fallback)
		if got != c.want {
			t.Errorf("%s: got %d want %d", c.name, got, c.want)
		}
	}
}

// ============================================================================
// getDBStringValue
// ============================================================================

func TestGetDBStringValue(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		data     map[string]interface{}
		key      string
		fallback string
		want     string
	}{
		{"string passthrough", map[string]interface{}{"k": "hello"}, "k", "x", "hello"},
		{"missing key -> fallback", map[string]interface{}{}, "k", "default", "default"},
		{"nil value -> fallback", map[string]interface{}{"k": nil}, "k", "default", "default"},
		// CONTRACT PIN: numeric data in a 'string' slot does NOT get coerced.
		// It returns the fallback. This protects against silently formatting
		// a numeric column as a string and writing it back via API.
		{"non-string -> fallback", map[string]interface{}{"k": 42}, "k", "default", "default"},
	}
	for _, c := range cases {
		got := GetDBStringValue(c.data, c.key, c.fallback)
		if got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

// ============================================================================
// nilIfEmpty -- used to convert empty form fields to SQL NULL
// ============================================================================

func TestNilIfEmpty(t *testing.T) {
	t.Parallel()
	if got := NilIfEmpty(""); got != nil {
		t.Errorf("empty string should return nil interface, got %v", got)
	}
	got := NilIfEmpty("value")
	if got != "value" {
		t.Errorf("non-empty should be passed through, got %v", got)
	}
	// Edge: single space is NOT empty -- preserved as-is. Caller is
	// responsible for trimming if that's desired (pinning current behavior).
	if got := NilIfEmpty(" "); got != " " {
		t.Errorf("single space should pass through, got %v", got)
	}
}

// ============================================================================
// getInterfaceStatusFromBool -- bool -> 'up'/'down' string mapping
// ============================================================================

func TestGetInterfaceStatusFromBool(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		data     map[string]interface{}
		key      string
		fallback string
		want     string
	}{
		{"true -> 'up'", map[string]interface{}{"is_up": true}, "is_up", "unknown", "up"},
		{"false -> 'down'", map[string]interface{}{"is_up": false}, "is_up", "unknown", "down"},
		{"missing key -> fallback", map[string]interface{}{}, "is_up", "unknown", "unknown"},
		{"nil value -> fallback", map[string]interface{}{"is_up": nil}, "is_up", "fb", "fb"},
		{"non-bool -> fallback", map[string]interface{}{"is_up": "true"}, "is_up", "fb", "fb"},
	}
	for _, c := range cases {
		got := GetInterfaceStatusFromBool(c.data, c.key, c.fallback)
		if got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

// ============================================================================
// parseHandshakeSecondsAgo -- WireGuard 'X units ago' parser
// ============================================================================

// CONTRACT PIN: 'never' and "" return 999999 (a sentinel meaning
// "effectively infinity"). The peer status monitor uses this value to
// classify a peer as 'never connected' vs 'recently flapped'. A regression
// that returned 0 instead would mark every fresh peer as 'just connected'.
func TestParseHandshakeSecondsAgo(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want int
	}{
		{"", 999999},
		{"never", 999999},
		{"5 seconds ago", 5},
		{"2 minutes ago", 120},
		{"3 hours ago", 10800},
		{"1 day ago", 86400},
		// Substring match: 'minutes' (plural) matches 'minute' too.
		{"7 minute ago", 420},
		// Malformed -- fewer than 3 fields.
		{"junk", 0},
		{"5 seconds", 0},
		// Non-numeric first field.
		{"x seconds ago", 0},
		// Unknown unit defaults to 0 (don't guess).
		{"5 fortnights ago", 0},
	}
	for _, c := range cases {
		got := ParseHandshakeSecondsAgo(c.in)
		if got != c.want {
			t.Errorf("ParseHandshakeSecondsAgo(%q) = %d want %d", c.in, got, c.want)
		}
	}
}

// ============================================================================
// formatBytes -- human-readable byte sizes
// ============================================================================

func TestFormatBytes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in       int64
		wantHas  string // substring assertion -- avoids over-specifying float format
		wantUnit string
	}{
		{0, "0 B", "B"},
		{500, "500 B", "B"},
		{1024, "1.0 KB", "KB"},
		{1536, "1.5 KB", "KB"},
		{1024 * 1024, "1.0 MB", "MB"},
		{1024 * 1024 * 1024, "1.0 GB", "GB"},
		{1024 * 1024 * 1024 * 1024, "1.0 TB", "TB"},
	}
	for _, c := range cases {
		got := FormatBytes(c.in)
		if got != c.wantHas {
			t.Errorf("FormatBytes(%d) = %q want %q", c.in, got, c.wantHas)
		}
		if !strings.HasSuffix(got, c.wantUnit) {
			t.Errorf("FormatBytes(%d) = %q expected unit %q", c.in, got, c.wantUnit)
		}
	}
}

// CONTRACT PIN: 0 bytes is formatted with NO decimal ('0 B' not '0.0 B').
// 0-byte transfers happen for fresh, never-active peers and we want a
// visually distinct rendering for them in the UI.
func TestFormatBytes_ZeroHasNoDecimal(t *testing.T) {
	t.Parallel()
	got := FormatBytes(0)
	if got != "0 B" {
		t.Errorf("FormatBytes(0) = %q want '0 B' (no decimal)", got)
	}
}

// CONTRACT PIN: TB is the largest unit -- petabyte-scale transfers stay
// in TB (no PB/EB rollover). A 1PB transfer is displayed as 1024.0 TB.
func TestFormatBytes_TBIsLargestUnit(t *testing.T) {
	t.Parallel()
	// 1 PB = 1024 TB.
	got := FormatBytes(1024 * 1024 * 1024 * 1024 * 1024)
	if got != "1024.0 TB" {
		t.Errorf("1PB should be rendered as 1024.0 TB, got %q", got)
	}
}
