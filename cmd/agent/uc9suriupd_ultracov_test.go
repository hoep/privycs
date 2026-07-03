package main

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

// Uc9SuriUpd tests exercise cmd/agent/suricata_auto_update.go. All process-global
// var swaps are restored via t.Cleanup and NEVER run with t.Parallel(). No
// goroutine/ticker is started: configure() is only called with paths that do not
// spawn the periodic run loop (disabled, or enabled with no agent bound).

func TestUc9SuriUpdParseFrequency(t *testing.T) {
	cases := []struct {
		in      string
		want    time.Duration
		wantErr bool
	}{
		{"", 0, true},
		{"   ", 0, true},
		{"d", 0, true},                      // no leading number
		{"0d", 0, true},                     // zero quantity
		{"-5m", 0, true},                    // '-' is not a digit -> no leading number
		{"5x", 0, true},                     // unknown unit
		{"5", 5 * time.Minute, false},       // bare number -> minutes
		{"10", 10 * time.Minute, false},     // bare number -> minutes
		{"10m", 10 * time.Minute, false},    // explicit minutes
		{"2h", 2 * time.Hour, false},        // hours
		{"1d", 24 * time.Hour, false},       // days
		{"1w", 7 * 24 * time.Hour, false},   // weeks
		{"1M", 30 * 24 * time.Hour, false},  // months approx
		{"1Y", 365 * 24 * time.Hour, false}, // years approx
		{"1m", time.Minute, false},          // exactly the floor
	}
	for _, c := range cases {
		got, err := parseSuricataUpdateFrequency(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("parseSuricataUpdateFrequency(%q) expected error, got %v", c.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseSuricataUpdateFrequency(%q) unexpected error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("parseSuricataUpdateFrequency(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestUc9SuriUpdParseFrequencyFloor(t *testing.T) {
	// A sub-floor value is clamped up to the 1-minute floor. "0m" is rejected as
	// zero quantity, so use whitespace-padded units to exercise TrimSpace of unit.
	got, err := parseSuricataUpdateFrequency("1 m")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != time.Minute {
		t.Fatalf("padded unit: got %v want %v", got, time.Minute)
	}
	// Leading/trailing whitespace on the whole string is trimmed.
	got2, err := parseSuricataUpdateFrequency("  3h  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got2 != 3*time.Hour {
		t.Fatalf("trimmed: got %v want %v", got2, 3*time.Hour)
	}
}

func TestUc9SuriUpdUpdateDueSubDaily(t *testing.T) {
	interval := 2 * time.Hour
	now := time.Date(2026, 7, 3, 15, 30, 0, 0, time.UTC)
	// Enough elapsed -> due regardless of hour/minute.
	if !suricataUpdateDue(now, now.Add(-3*time.Hour), interval, 3, 0) {
		t.Error("sub-daily: expected due when interval elapsed")
	}
	// Not enough elapsed -> not due.
	if suricataUpdateDue(now, now.Add(-1*time.Hour), interval, 3, 0) {
		t.Error("sub-daily: expected NOT due when interval not elapsed")
	}
}

func TestUc9SuriUpdUpdateDueDaily(t *testing.T) {
	interval := 24 * time.Hour
	// Wrong wall-clock minute -> not due even if long elapsed.
	off := time.Date(2026, 7, 3, 15, 30, 0, 0, time.UTC)
	if suricataUpdateDue(off, off.Add(-48*time.Hour), interval, 3, 0) {
		t.Error("daily: expected NOT due at wrong hour:minute")
	}
	// Right hour:minute AND enough elapsed (>= interval-12h) -> due.
	on := time.Date(2026, 7, 3, 3, 0, 0, 0, time.UTC)
	if !suricataUpdateDue(on, on.Add(-24*time.Hour), interval, 3, 0) {
		t.Error("daily: expected due at configured time with full period elapsed")
	}
	// Right time but too soon (last run 1h ago) -> not due.
	if suricataUpdateDue(on, on.Add(-1*time.Hour), interval, 3, 0) {
		t.Error("daily: expected NOT due when just ran")
	}
	// Right hour, wrong minute -> not due.
	wrongMin := time.Date(2026, 7, 3, 3, 5, 0, 0, time.UTC)
	if suricataUpdateDue(wrongMin, wrongMin.Add(-24*time.Hour), interval, 3, 0) {
		t.Error("daily: expected NOT due at right hour but wrong minute")
	}
}

func TestUc9SuriUpdConfigInt(t *testing.T) {
	cases := []struct {
		in   interface{}
		want int
		ok   bool
	}{
		{float64(5), 5, true},
		{int(7), 7, true},
		{int64(9), 9, true},
		{json.Number("11"), 11, true},
		{json.Number("notnum"), 0, false},
		{"string", 0, false},
		{nil, 0, false},
		{true, 0, false},
	}
	for _, c := range cases {
		got, ok := configInt(c.in)
		if ok != c.ok || got != c.want {
			t.Errorf("configInt(%v) = (%d,%v), want (%d,%v)", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestUc9SuriUpdHasEngineFields(t *testing.T) {
	if suricataConfigHasEngineFields(map[string]interface{}{}) {
		t.Error("empty map: expected no engine fields")
	}
	only := map[string]interface{}{
		"auto_update_enabled":   true,
		"auto_update_frequency": "1d",
		"auto_update_hour":      3,
		"auto_update_minute":    0,
	}
	if suricataConfigHasEngineFields(only) {
		t.Error("auto-update-only map: expected no engine fields")
	}
	mixed := map[string]interface{}{
		"auto_update_enabled": true,
		"rules":               "something",
	}
	if !suricataConfigHasEngineFields(mixed) {
		t.Error("mixed map: expected engine fields present")
	}
}

// Uc9SuriUpdSwapRead swaps readFileWithSudo for the duration of the test.
func Uc9SuriUpdSwapRead(t *testing.T, fn func(string) ([]byte, error)) {
	t.Helper()
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = fn
}

// Uc9SuriUpdSwapWrite swaps writeFileWithSudo and captures the last written bytes.
func Uc9SuriUpdSwapWrite(t *testing.T, sink *[]byte) {
	t.Helper()
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		if sink != nil {
			cp := make([]byte, len(data))
			copy(cp, data)
			*sink = cp
		}
		return nil
	}
}

func TestUc9SuriUpdLoadStateReadError(t *testing.T) {
	Uc9SuriUpdSwapRead(t, func(string) ([]byte, error) {
		return nil, os.ErrNotExist
	})
	st := loadSuricataAutoUpdateState()
	if st.Enabled {
		t.Error("read error: expected disabled default")
	}
	if st.Frequency != defaultSuricataUpdateFrequency {
		t.Errorf("read error: freq = %q want %q", st.Frequency, defaultSuricataUpdateFrequency)
	}
	if st.Hour != defaultSuricataUpdateHour || st.Minute != defaultSuricataUpdateMinute {
		t.Errorf("read error: time = %02d:%02d want %02d:%02d", st.Hour, st.Minute, defaultSuricataUpdateHour, defaultSuricataUpdateMinute)
	}
}

func TestUc9SuriUpdLoadStateBadJSON(t *testing.T) {
	Uc9SuriUpdSwapRead(t, func(string) ([]byte, error) {
		return []byte("{ not valid json"), nil
	})
	st := loadSuricataAutoUpdateState()
	if st.Enabled || st.Frequency != defaultSuricataUpdateFrequency {
		t.Errorf("bad json: expected defaults, got %+v", st)
	}
	if st.Hour != defaultSuricataUpdateHour || st.Minute != defaultSuricataUpdateMinute {
		t.Errorf("bad json: expected default time, got %02d:%02d", st.Hour, st.Minute)
	}
}

func TestUc9SuriUpdLoadStatePreFixedTimeDefaults(t *testing.T) {
	// A legacy state file lacking hour/minute keys keeps the 03:00 defaults.
	Uc9SuriUpdSwapRead(t, func(string) ([]byte, error) {
		return []byte(`{"enabled":true,"frequency":"1w"}`), nil
	})
	st := loadSuricataAutoUpdateState()
	if !st.Enabled || st.Frequency != "1w" {
		t.Errorf("legacy: got %+v", st)
	}
	if st.Hour != defaultSuricataUpdateHour || st.Minute != defaultSuricataUpdateMinute {
		t.Errorf("legacy: time = %02d:%02d want default", st.Hour, st.Minute)
	}
}

func TestUc9SuriUpdLoadStateExplicitMidnight(t *testing.T) {
	// An explicit 00:00 present in the file must be preserved (not overwritten).
	Uc9SuriUpdSwapRead(t, func(string) ([]byte, error) {
		return []byte(`{"enabled":true,"frequency":"2d","hour":0,"minute":0}`), nil
	})
	st := loadSuricataAutoUpdateState()
	if st.Hour != 0 || st.Minute != 0 {
		t.Errorf("explicit midnight: time = %02d:%02d want 00:00", st.Hour, st.Minute)
	}
}

func TestUc9SuriUpdLoadStateEmptyFrequency(t *testing.T) {
	Uc9SuriUpdSwapRead(t, func(string) ([]byte, error) {
		return []byte(`{"enabled":true,"frequency":"   ","hour":5,"minute":15}`), nil
	})
	st := loadSuricataAutoUpdateState()
	if st.Frequency != defaultSuricataUpdateFrequency {
		t.Errorf("blank freq: got %q want default", st.Frequency)
	}
	if st.Hour != 5 || st.Minute != 15 {
		t.Errorf("blank freq: time = %02d:%02d want 05:15", st.Hour, st.Minute)
	}
}

func TestUc9SuriUpdPersistStateRoundTrip(t *testing.T) {
	var written []byte
	Uc9SuriUpdSwapWrite(t, &written)
	in := suricataAutoUpdateState{
		Enabled:   true,
		Frequency: "3d",
		Hour:      7,
		Minute:    45,
		LastRun:   time.Date(2026, 7, 3, 3, 0, 0, 0, time.UTC),
	}
	persistSuricataAutoUpdateState(in)
	if len(written) == 0 {
		t.Fatal("persist wrote nothing")
	}
	// Round-trip via loadSuricataAutoUpdateState reading the captured bytes.
	Uc9SuriUpdSwapRead(t, func(string) ([]byte, error) { return written, nil })
	got := loadSuricataAutoUpdateState()
	if got.Enabled != in.Enabled || got.Frequency != in.Frequency ||
		got.Hour != in.Hour || got.Minute != in.Minute || !got.LastRun.Equal(in.LastRun) {
		t.Errorf("round-trip mismatch: got %+v want %+v", got, in)
	}
}

func TestUc9SuriUpdExtractPartialPush(t *testing.T) {
	// Persisted current state.
	Uc9SuriUpdSwapRead(t, func(string) ([]byte, error) {
		return []byte(`{"enabled":false,"frequency":"1d","hour":3,"minute":0}`), nil
	})

	// Empty push -> nothing present, all falls back to current.
	en, fr, h, mi, present := extractSuricataAutoUpdate(map[string]interface{}{})
	if present {
		t.Error("empty push: present should be false")
	}
	if en || fr != "1d" || h != 3 || mi != 0 {
		t.Errorf("empty push fallback wrong: %v %q %d %d", en, fr, h, mi)
	}

	// Partial push: only enabled -> present true, others fall back.
	en, fr, h, mi, present = extractSuricataAutoUpdate(map[string]interface{}{
		"auto_update_enabled": true,
	})
	if !present || !en || fr != "1d" || h != 3 || mi != 0 {
		t.Errorf("partial enabled push wrong: %v %v %q %d %d", present, en, fr, h, mi)
	}

	// Full push with JSON-style float64 numbers (as unmarshaled config arrives).
	en, fr, h, mi, present = extractSuricataAutoUpdate(map[string]interface{}{
		"auto_update_enabled":   true,
		"auto_update_frequency": "  2w  ",
		"auto_update_hour":      float64(6),
		"auto_update_minute":    float64(30),
	})
	if !present || !en || fr != "2w" || h != 6 || mi != 30 {
		t.Errorf("full push wrong: %v %v %q %d %d", present, en, fr, h, mi)
	}
}

func TestUc9SuriUpdExtractBlankFrequencyIgnored(t *testing.T) {
	Uc9SuriUpdSwapRead(t, func(string) ([]byte, error) {
		return []byte(`{"enabled":true,"frequency":"5h","hour":1,"minute":2}`), nil
	})
	// A blank frequency string in the push must NOT clobber the current value and
	// must NOT mark present.
	_, fr, _, _, present := extractSuricataAutoUpdate(map[string]interface{}{
		"auto_update_frequency": "   ",
	})
	if present {
		t.Error("blank freq push: present should be false")
	}
	if fr != "5h" {
		t.Errorf("blank freq push: got %q want preserved 5h", fr)
	}
}

func TestUc9SuriUpdExtractCurrentBlankFreqDefault(t *testing.T) {
	// Current persisted frequency blank -> extract seeds the default.
	Uc9SuriUpdSwapRead(t, func(string) ([]byte, error) {
		return []byte(`{"enabled":false,"frequency":"","hour":3,"minute":0}`), nil
	})
	_, fr, _, _, _ := extractSuricataAutoUpdate(map[string]interface{}{})
	if fr != defaultSuricataUpdateFrequency {
		t.Errorf("current blank freq: got %q want default", fr)
	}
}

// TestUc9SuriUpdConfigureDisabled exercises configure() on the DISABLED path,
// which persists state and starts NO goroutine (race-safe). Uses a fresh manager
// so the process-global suricataAutoUpdate is untouched.
func TestUc9SuriUpdConfigureDisabled(t *testing.T) {
	var written []byte
	Uc9SuriUpdSwapWrite(t, &written)

	m := &suricataAutoUpdateManager{}
	m.configure(false, "1d", 3, 0, false)

	if len(written) == 0 {
		t.Fatal("configure(disabled) did not persist state")
	}
	var st suricataAutoUpdateState
	if err := json.Unmarshal(written, &st); err != nil {
		t.Fatalf("persisted bytes not valid json: %v", err)
	}
	if st.Enabled {
		t.Error("configure(disabled): persisted state should be disabled")
	}
	if m.cancel != nil {
		t.Error("configure(disabled): no goroutine/cancel should be set")
	}
}

// TestUc9SuriUpdConfigureEnabledNoAgent exercises the enabled path with NO agent
// bound: it normalizes/validates inputs, persists, but does NOT start the run
// goroutine (m.agent == nil short-circuits before `go m.run`). Race-safe.
func TestUc9SuriUpdConfigureEnabledNoAgent(t *testing.T) {
	var written []byte
	Uc9SuriUpdSwapWrite(t, &written)

	m := &suricataAutoUpdateManager{}
	// Out-of-range hour/minute + blank frequency must be normalized to defaults.
	m.configure(true, "  ", 99, -1, false)

	if m.cancel != nil {
		t.Fatal("configure(enabled,no agent): goroutine must not start")
	}
	var st suricataAutoUpdateState
	if err := json.Unmarshal(written, &st); err != nil {
		t.Fatalf("persisted bytes not valid json: %v", err)
	}
	if !st.Enabled {
		t.Error("expected enabled persisted")
	}
	if st.Frequency != defaultSuricataUpdateFrequency {
		t.Errorf("blank freq not defaulted: %q", st.Frequency)
	}
	if st.Hour != defaultSuricataUpdateHour || st.Minute != defaultSuricataUpdateMinute {
		t.Errorf("out-of-range time not defaulted: %02d:%02d", st.Hour, st.Minute)
	}
}

// TestUc9SuriUpdConfigureInvalidFrequencyFallback drives the parse-error fallback
// branch (still enabled + no agent, so no goroutine).
func TestUc9SuriUpdConfigureInvalidFrequencyFallback(t *testing.T) {
	Uc9SuriUpdSwapWrite(t, nil)
	m := &suricataAutoUpdateManager{}
	// "5x" is a valid non-empty string (so not defaulted) but fails the parser,
	// exercising the interval = 24h fallback branch. No agent -> no goroutine.
	m.configure(true, "5x", 2, 15, false)
	if m.cancel != nil {
		t.Fatal("invalid-frequency configure must not start goroutine")
	}
	if m.state.Frequency != "5x" {
		t.Errorf("frequency should be preserved as-is: %q", m.state.Frequency)
	}
}

// TestUc9SuriUpdAttachDisabled exercises attach() end-to-end on the disabled path
// (loads state via readFileWithSudo, persists via writeFileWithSudo, no goroutine).
func TestUc9SuriUpdAttachDisabled(t *testing.T) {
	Uc9SuriUpdSwapRead(t, func(string) ([]byte, error) {
		return []byte(`{"enabled":false,"frequency":"1d","hour":3,"minute":0}`), nil
	})
	Uc9SuriUpdSwapWrite(t, nil)

	m := &suricataAutoUpdateManager{}
	m.attach(nil) // nil agent + disabled state => no goroutine

	if m.cancel != nil {
		t.Error("attach(disabled): no goroutine expected")
	}
	if m.state.Enabled {
		t.Error("attach: in-memory state should reflect disabled disk state")
	}
	if m.state.Frequency != "1d" {
		t.Errorf("attach: frequency = %q want 1d", m.state.Frequency)
	}
}
