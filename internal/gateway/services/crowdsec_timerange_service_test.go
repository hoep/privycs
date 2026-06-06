package services

import (
	"testing"
	"time"
)

func TestParsePredefinedRange(t *testing.T) {
	to := time.Date(2026, 6, 4, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		in           string
		wantInterval string
		wantFrom     time.Time
	}{
		{"1h", "1h", to.Add(-1 * time.Hour)},
		{"1d", "1d", to.Add(-24 * time.Hour)},
		{"1W", "1W", to.Add(-7 * 24 * time.Hour)},
		{"1M", "1M", to.Add(-30 * 24 * time.Hour)},
		{"1Y", "1Y", to.Add(-365 * 24 * time.Hour)},
		// Unknown label defaults to 24h / "1d".
		{"", "1d", to.Add(-24 * time.Hour)},
		{"bogus", "1d", to.Add(-24 * time.Hour)},
	}
	for _, c := range cases {
		from, interval := ParsePredefinedRange(c.in, to)
		if interval != c.wantInterval || !from.Equal(c.wantFrom) {
			t.Errorf("ParsePredefinedRange(%q) = (%v,%q), want (%v,%q)", c.in, from, interval, c.wantFrom, c.wantInterval)
		}
	}
}

func TestParseCustomRange(t *testing.T) {
	to := time.Date(2026, 6, 4, 12, 0, 0, 0, time.UTC)

	// Empty inputs -> from = to-24h, interval "1d".
	from, interval := ParseCustomRange("", "", to)
	if interval != "1d" || !from.Equal(to.Add(-24*time.Hour)) {
		t.Errorf("empty: got (%v,%q), want (%v,1d)", from, interval, to.Add(-24*time.Hour))
	}

	// Valid fromStr is honoured.
	fromStr := "2026-06-01T00:00:00Z"
	want, _ := time.Parse(time.RFC3339, fromStr)
	from, interval = ParseCustomRange(fromStr, "", to)
	if !from.Equal(want) || interval != "1d" {
		t.Errorf("valid from: got (%v,%q), want (%v,1d)", from, interval, want)
	}

	// Unparseable fromStr falls back to to-24h.
	from, _ = ParseCustomRange("not-a-time", "", to)
	if !from.Equal(to.Add(-24 * time.Hour)) {
		t.Errorf("bad from: got %v, want %v", from, to.Add(-24*time.Hour))
	}

	// CONTRACT PIN: toStr has NO effect on the returned value (parsed into a
	// discarded local). interval is always "1d".
	from1, _ := ParseCustomRange(fromStr, "2020-01-01T00:00:00Z", to)
	from2, _ := ParseCustomRange(fromStr, "2099-01-01T00:00:00Z", to)
	if !from1.Equal(from2) || !from1.Equal(want) {
		t.Errorf("toStr must not affect result: from1=%v from2=%v want=%v", from1, from2, want)
	}
}
