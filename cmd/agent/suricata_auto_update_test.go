package main

import (
	"encoding/json"
	"testing"
	"time"
)

// These tests cover the PURE helpers in suricata_auto_update.go:
//   - parseSuricataUpdateFrequency (string -> time.Duration)
//   - suricataUpdateDue            (wall-clock schedule decision)
//   - configInt                   (JSON value coercion)
//   - suricataConfigHasEngineFields (map key inspection)
//
// None of these touch the filesystem, exec, goroutines, or os.Exit. The
// manager methods (attach/configure/run/runOnce) and the disk helpers
// (load/persistSuricataAutoUpdateState, extractSuricataAutoUpdate) are
// deliberately NOT tested here because they shell out via readFileWithSudo /
// writeFileWithSudo or spawn timers.

func TestParseSuricataUpdateFrequency(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		want    time.Duration
		wantErr bool
	}{
		// Bare number is treated as minutes; "5" >= 1m floor.
		{"bare number minutes", "5", 5 * time.Minute, false},
		// Explicit minute unit.
		{"explicit minutes", "30m", 30 * time.Minute, false},
		{"hours", "2h", 2 * time.Hour, false},
		{"days default", "1d", 24 * time.Hour, false},
		{"multiple days", "3d", 3 * 24 * time.Hour, false},
		{"weeks", "2w", 2 * 7 * 24 * time.Hour, false},
		{"months approx 30d", "1M", 30 * 24 * time.Hour, false},
		{"years approx 365d", "1Y", 365 * 24 * time.Hour, false},
		// Surrounding whitespace is trimmed.
		{"leading/trailing space", "  6h  ", 6 * time.Hour, false},
		// 1-minute floor enforced: a bare "1" is exactly the floor.
		{"floor at one minute", "1", time.Minute, false},
		// Errors.
		{"empty", "", 0, true},
		{"whitespace only", "   ", 0, true},
		{"no leading number", "h", 0, true},
		{"zero quantity", "0m", 0, true},
		{"unknown unit", "5x", 0, true},
		// Case sensitivity: lowercase 'y' is not a valid unit.
		{"lowercase year invalid", "1y", 0, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSuricataUpdateFrequency(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseSuricataUpdateFrequency(%q) = %v, want error", tc.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseSuricataUpdateFrequency(%q) unexpected error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("parseSuricataUpdateFrequency(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestSuricataUpdateDue_SubDailyInterval(t *testing.T) {
	// For intervals < 24h the schedule is a pure interval from lastRun; the
	// configured hour/minute are irrelevant.
	now := time.Date(2026, 6, 25, 14, 30, 0, 0, time.UTC)
	interval := time.Hour

	t.Run("not yet elapsed", func(t *testing.T) {
		lastRun := now.Add(-30 * time.Minute) // only 30m ago
		if suricataUpdateDue(now, lastRun, interval, 3, 0) {
			t.Fatal("expected not due: only 30m elapsed for a 1h interval")
		}
	})

	t.Run("exactly elapsed", func(t *testing.T) {
		lastRun := now.Add(-interval)
		if !suricataUpdateDue(now, lastRun, interval, 3, 0) {
			t.Fatal("expected due: a full interval has elapsed")
		}
	})

	t.Run("well past elapsed ignores hour/minute mismatch", func(t *testing.T) {
		lastRun := now.Add(-3 * time.Hour)
		// hour/minute deliberately do not match now; must be ignored sub-daily.
		if !suricataUpdateDue(now, lastRun, interval, 9, 15) {
			t.Fatal("expected due: sub-daily ignores wall-clock hour/minute")
		}
	})
}

func TestSuricataUpdateDue_DailyAndCoarser(t *testing.T) {
	interval := 24 * time.Hour

	t.Run("wrong hour is never due", func(t *testing.T) {
		now := time.Date(2026, 6, 25, 4, 0, 0, 0, time.UTC) // 04:00, schedule 03:00
		lastRun := now.Add(-48 * time.Hour)                 // long past
		if suricataUpdateDue(now, lastRun, interval, 3, 0) {
			t.Fatal("expected not due: hour does not match 03:00")
		}
	})

	t.Run("wrong minute is never due", func(t *testing.T) {
		now := time.Date(2026, 6, 25, 3, 5, 0, 0, time.UTC) // 03:05, schedule 03:00
		lastRun := now.Add(-48 * time.Hour)
		if suricataUpdateDue(now, lastRun, interval, 3, 0) {
			t.Fatal("expected not due: minute does not match :00")
		}
	})

	t.Run("right time but too soon", func(t *testing.T) {
		now := time.Date(2026, 6, 25, 3, 0, 0, 0, time.UTC)
		// Need >= interval-12h = 12h since last run; only 6h here.
		lastRun := now.Add(-6 * time.Hour)
		if suricataUpdateDue(now, lastRun, interval, 3, 0) {
			t.Fatal("expected not due: less than (interval-12h) elapsed")
		}
	})

	t.Run("right time and enough elapsed", func(t *testing.T) {
		now := time.Date(2026, 6, 25, 3, 0, 0, 0, time.UTC)
		// 13h elapsed > (24h-12h)=12h slack.
		lastRun := now.Add(-13 * time.Hour)
		if !suricataUpdateDue(now, lastRun, interval, 3, 0) {
			t.Fatal("expected due: matches 03:00 and >= 12h elapsed")
		}
	})

	t.Run("right time exactly at slack boundary", func(t *testing.T) {
		now := time.Date(2026, 6, 25, 3, 0, 0, 0, time.UTC)
		lastRun := now.Add(-12 * time.Hour) // exactly interval-12h
		if !suricataUpdateDue(now, lastRun, interval, 3, 0) {
			t.Fatal("expected due: exactly the 12h slack boundary is inclusive")
		}
	})
}

func TestConfigInt(t *testing.T) {
	cases := []struct {
		name   string
		in     interface{}
		want   int
		wantOK bool
	}{
		{"float64 (JSON number)", float64(5), 5, true},
		{"float64 truncates", float64(7.9), 7, true},
		{"int", int(42), 42, true},
		{"int64", int64(64), 64, true},
		{"json.Number valid", json.Number("23"), 23, true},
		{"json.Number invalid", json.Number("not-a-number"), 0, false},
		{"string is not coerced", "9", 0, false},
		{"nil", nil, 0, false},
		{"bool", true, 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := configInt(tc.in)
			if ok != tc.wantOK {
				t.Fatalf("configInt(%v) ok = %v, want %v", tc.in, ok, tc.wantOK)
			}
			if got != tc.want {
				t.Fatalf("configInt(%v) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestSuricataConfigHasEngineFields(t *testing.T) {
	t.Run("empty map has no engine fields", func(t *testing.T) {
		if suricataConfigHasEngineFields(map[string]interface{}{}) {
			t.Fatal("expected false for empty map")
		}
	})

	t.Run("only auto-update keys are not engine fields", func(t *testing.T) {
		cfg := map[string]interface{}{
			"auto_update_enabled":   true,
			"auto_update_frequency": "1d",
			"auto_update_hour":      float64(3),
			"auto_update_minute":    float64(0),
		}
		if suricataConfigHasEngineFields(cfg) {
			t.Fatal("expected false: map contains only auto-update keys")
		}
	})

	t.Run("any other key is an engine field", func(t *testing.T) {
		cfg := map[string]interface{}{
			"auto_update_enabled": true,
			"enabled":             true, // engine-affecting field
		}
		if !suricataConfigHasEngineFields(cfg) {
			t.Fatal("expected true: map contains an engine-affecting key")
		}
	})

	t.Run("single non-auto-update key is an engine field", func(t *testing.T) {
		cfg := map[string]interface{}{"ruleset": "et-open"}
		if !suricataConfigHasEngineFields(cfg) {
			t.Fatal("expected true for a non-auto-update key")
		}
	})
}
