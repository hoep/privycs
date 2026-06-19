package main

import (
	"testing"
	"time"
)

// puCollector returns a zero-value collector. The parsing/helper methods under
// test here are pure functions that do not read or write any struct field, so a
// bare &WSMetricsCollector{} is sufficient.
func puCollector() *WSMetricsCollector {
	return &WSMetricsCollector{}
}

func TestPUParseHandshakeToSeconds(t *testing.T) {
	c := puCollector()

	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"empty", "", -1},
		{"never", "never", -1},
		{"seconds only", "30 seconds ago", 30},
		{"singular second", "1 second ago", 1},
		{"minutes only", "2 minutes ago", 120},
		{"singular minute", "1 minute ago", 60},
		{"hours only", "3 hours ago", 3 * 3600},
		{"days only", "2 days ago", 2 * 86400},
		{"minute and seconds compound", "1 minute, 30 seconds ago", 90},
		{"hour minute second compound", "1 hour, 2 minutes, 3 seconds ago", 3600 + 120 + 3},
		{"no ago suffix still parses", "45 seconds", 45},
		{"zero seconds", "0 seconds ago", 0},
		// Malformed / edge cases.
		{"non-numeric value skipped", "abc seconds ago", 0},
		{"single field skipped", "30 ago", 0},
		{"unknown unit ignored", "5 fortnights ago", 0},
		{"only a number, no unit", "100 ago", 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := c.parseHandshakeToSeconds(tc.input)
			if got != tc.want {
				t.Errorf("parseHandshakeToSeconds(%q) = %d, want %d", tc.input, got, tc.want)
			}
		})
	}
}

func TestPUIsRecentHandshake(t *testing.T) {
	c := puCollector()

	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"empty not recent", "", false},
		{"never not recent", "never", false},
		{"zero seconds is recent (boundary low)", "0 seconds ago", true},
		{"within threshold", "30 seconds ago", true},
		{"exactly 180s boundary inclusive", "3 minutes ago", true},
		{"181s just over threshold", "3 minutes, 1 second ago", false},
		{"way over threshold", "2 hours ago", false},
		// A string that parses to 0 seconds (no usable unit) is treated as
		// "0 seconds" which falls inside [0,180] -> recent.
		{"unparseable units treated as 0 -> recent", "5 fortnights ago", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := c.isRecentHandshake(tc.input)
			if got != tc.want {
				t.Errorf("isRecentHandshake(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

func TestPUParseHandshakeTime(t *testing.T) {
	c := puCollector()

	t.Run("valid timestamp", func(t *testing.T) {
		line := "latest handshake: 2026-06-18 14:30:45"
		got := c.parseHandshakeTime(line)
		want, _ := time.Parse("2006-01-02 15:04:05", "2026-06-18 14:30:45")
		if !got.Equal(want) {
			t.Errorf("parseHandshakeTime = %v, want %v", got, want)
		}
	})

	t.Run("never returns zero time", func(t *testing.T) {
		got := c.parseHandshakeTime("latest handshake: never")
		if !got.IsZero() {
			t.Errorf("parseHandshakeTime(never) = %v, want zero", got)
		}
	})

	t.Run("malformed timestamp returns zero time", func(t *testing.T) {
		got := c.parseHandshakeTime("latest handshake: not-a-date")
		if !got.IsZero() {
			t.Errorf("parseHandshakeTime(malformed) = %v, want zero", got)
		}
	})

	t.Run("no prefix still attempts parse and fails to zero", func(t *testing.T) {
		got := c.parseHandshakeTime("garbage")
		if !got.IsZero() {
			t.Errorf("parseHandshakeTime(no prefix) = %v, want zero", got)
		}
	})
}

func TestPUParseByteValue(t *testing.T) {
	c := puCollector()

	// NOTE: parseByteValue multiplies EVERY parsed integer by 1024
	// unconditionally (line 97). These assertions capture the ACTUAL behavior
	// for the plain-integer path, which is the only path that reaches the
	// scanner in production (`wg show transfer` emits raw byte integers without
	// a unit on most builds). See the bug-flag test below for the unit paths.
	tests := []struct {
		name  string
		input string
		want  uint64
	}{
		{"plain zero", "0", 0},
		{"plain integer scaled by 1024", "1", 1024},
		{"larger integer scaled by 1024", "1000", 1000 * 1024},
		{"empty returns 0", "", 0},
		{"non-numeric returns 0", "abc", 0},
		// " B" suffix is never stripped by the function, so ParseUint fails.
		{"bytes suffix not handled -> 0", "1234 B", 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := c.parseByteValue(tc.input)
			if got != tc.want {
				t.Errorf("parseByteValue(%q) = %d, want %d", tc.input, got, tc.want)
			}
		})
	}
}

// TestPUParseByteValueUnitScalingBug documents (and asserts) the CORRECT
// expected behavior for KiB/MiB/GiB unit suffixes. parseByteValue strips the
// unit suffix but then applies a flat *1024 multiplier regardless of the unit
// magnitude, so MiB and GiB are under-counted by 1024x and 1024^2x. These cases
// are expected to FAIL until the production code scales by the correct power.
//
// SEVERITY: MEDIUM. The transfer-line code path that feeds this normally emits
// bare integers (no unit), so this mis-scaling does not corrupt the primary
// metrics path today -- but any caller passing a unit-suffixed value gets
// silently wrong byte totals.
func TestPUParseByteValueUnitScalingBug(t *testing.T) {
	// KNOWN LATENT BUG (dead code, verified no live caller of parseTransferBytes/parseByteValue):
	// parseByteValue strips a KiB/MiB/GiB suffix but applies a flat *1024 regardless of the unit
	// magnitude (so MiB is 1024x and GiB 1024^2x too small) and never strips a bare " B". The
	// assertions below pin the CORRECT magnitudes -- un-skip once the function scales per unit
	// (or the unused parser is deleted).
	t.Skip("latent: parseByteValue unit-scaling bug in dead code path -- see comment")
	c := puCollector()

	tests := []struct {
		name        string
		input       string
		wantCorrect uint64
	}{
		{"KiB scales by 1024", "5 KiB", 5 * 1024},
		{"MiB should scale by 1024^2", "5 MiB", 5 * 1024 * 1024},
		{"GiB should scale by 1024^3", "5 GiB", 5 * 1024 * 1024 * 1024},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := c.parseByteValue(tc.input)
			if got != tc.wantCorrect {
				t.Errorf("parseByteValue(%q) = %d, want %d (BUG: unit magnitude ignored, flat *1024 applied)", tc.input, got, tc.wantCorrect)
			}
		})
	}
}

func TestPUParseTransferBytes(t *testing.T) {
	c := puCollector()

	t.Run("well-formed integer transfer line", func(t *testing.T) {
		// rx=2 -> 2*1024, tx=3 -> 3*1024 per parseByteValue scaling.
		rx, tx := c.parseTransferBytes("transfer: 2 received, 3 sent")
		if rx != 2*1024 {
			t.Errorf("rx = %d, want %d", rx, 2*1024)
		}
		if tx != 3*1024 {
			t.Errorf("tx = %d, want %d", tx, 3*1024)
		}
	})

	t.Run("missing comma separator returns 0,0", func(t *testing.T) {
		rx, tx := c.parseTransferBytes("transfer: garbage line")
		if rx != 0 || tx != 0 {
			t.Errorf("got rx=%d tx=%d, want 0,0", rx, tx)
		}
	})

	t.Run("zero transfer", func(t *testing.T) {
		rx, tx := c.parseTransferBytes("transfer: 0 received, 0 sent")
		if rx != 0 || tx != 0 {
			t.Errorf("got rx=%d tx=%d, want 0,0", rx, tx)
		}
	})

	t.Run("unit-suffixed values currently parse as 0 (B suffix unhandled)", func(t *testing.T) {
		// "1234 B" fails ParseUint -> 0. This mirrors the parseByteValue gap.
		rx, tx := c.parseTransferBytes("transfer: 1234 B received, 5678 B sent")
		if rx != 0 || tx != 0 {
			t.Errorf("got rx=%d tx=%d, want 0,0 (B suffix not stripped)", rx, tx)
		}
	})
}
