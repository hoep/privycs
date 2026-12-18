package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

// Uc8DnsBlockSwapExec swaps execCommand so .Run() succeeds (true) or fails
// (false). NEVER use t.Parallel with this — execCommand is process-global.
func Uc8DnsBlockSwapExec(t *testing.T, ok bool) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		if ok {
			return exec.Command("true")
		}
		return exec.Command("false")
	}
}

// ---- parseDNSBlocklistSources (pure) ----

func TestUc8DnsBlockParseSources(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"   ", nil},
		{",,,", nil},
		{"hagezi-light", []string{"hagezi-light"}},
		{" a , b ,a, ,b ", []string{"a", "b"}}, // trim + dedup + order preserved
		{"x,x,x", []string{"x"}},
		{"oisd-small,oisd-big", []string{"oisd-small", "oisd-big"}},
	}
	for _, c := range cases {
		got := parseDNSBlocklistSources(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("parseDNSBlocklistSources(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

// ---- loadDNSBlocklistState (readFileWithSudo swap) ----

func TestUc8DnsBlockLoadStateDefaultsOnError(t *testing.T) {
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = func(path string) ([]byte, error) {
		return nil, os.ErrNotExist
	}
	st := loadDNSBlocklistState()
	if st.Enabled {
		t.Errorf("expected disabled default, got %+v", st)
	}
	if st.Sources != defaultDNSBlocklistSources || st.Frequency != defaultDNSBlocklistFrequency {
		t.Errorf("expected default sources/freq, got %+v", st)
	}
}

func TestUc8DnsBlockLoadStateValidJSON(t *testing.T) {
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = func(path string) ([]byte, error) {
		return []byte(`{"enabled":true,"sources":"hagezi-pro","frequency":"6h"}`), nil
	}
	st := loadDNSBlocklistState()
	if !st.Enabled || st.Sources != "hagezi-pro" || st.Frequency != "6h" {
		t.Errorf("unexpected state: %+v", st)
	}
}

func TestUc8DnsBlockLoadStateEmptyFieldsFallback(t *testing.T) {
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = func(path string) ([]byte, error) {
		return []byte(`{"enabled":true,"sources":"  ","frequency":""}`), nil
	}
	st := loadDNSBlocklistState()
	if !st.Enabled {
		t.Fatalf("expected enabled")
	}
	if st.Sources != defaultDNSBlocklistSources || st.Frequency != defaultDNSBlocklistFrequency {
		t.Errorf("expected fallback defaults, got %+v", st)
	}
}

func TestUc8DnsBlockLoadStateInvalidJSON(t *testing.T) {
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = func(path string) ([]byte, error) {
		return []byte(`{not-json`), nil
	}
	st := loadDNSBlocklistState()
	if st.Enabled {
		t.Errorf("invalid JSON must yield disabled defaults, got %+v", st)
	}
	if st.Frequency != defaultDNSBlocklistFrequency {
		t.Errorf("expected default frequency on parse error, got %+v", st)
	}
}

// ---- persistDNSBlocklistState (writeFileWithSudo swap) ----

func TestUc8DnsBlockPersistState(t *testing.T) {
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	var captured []byte
	var capturedPath string
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		capturedPath = path
		captured = append([]byte(nil), data...)
		return nil
	}
	in := dnsBlocklistState{Enabled: true, Sources: "oisd-big", Frequency: "1d"}
	persistDNSBlocklistState(in)
	if capturedPath != dnsBlocklistStatePath {
		t.Errorf("wrote to %q, want %q", capturedPath, dnsBlocklistStatePath)
	}
	var round dnsBlocklistState
	if err := json.Unmarshal(captured, &round); err != nil {
		t.Fatalf("persisted data not valid json: %v", err)
	}
	if !reflect.DeepEqual(round, in) {
		t.Errorf("round-trip mismatch: got %+v want %+v", round, in)
	}
}

func TestUc8DnsBlockPersistStateWriteError(t *testing.T) {
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		return os.ErrPermission
	}
	// Must not panic; error is logged and swallowed.
	persistDNSBlocklistState(dnsBlocklistState{Enabled: false})
}

// ---- extractDNSBlocklistConfig (reads state via readFileWithSudo) ----

func TestUc8DnsBlockExtractConfig(t *testing.T) {
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	// Persisted baseline: disabled, no sources.
	readFileWithSudo = func(path string) ([]byte, error) {
		return nil, os.ErrNotExist
	}

	// No relevant keys -> not present, falls back to persisted/defaults.
	en, src, freq, _, _, present := extractDNSBlocklistConfig(map[string]interface{}{})
	if present {
		t.Errorf("expected present=false for empty config")
	}
	if en {
		t.Errorf("expected disabled fallback")
	}
	if freq != defaultDNSBlocklistFrequency {
		t.Errorf("expected default frequency, got %q", freq)
	}
	_ = src

	// Full push.
	en, src, freq, _, _, present = extractDNSBlocklistConfig(map[string]interface{}{
		"blocklist_enabled":   true,
		"blocklist_sources":   " hagezi-light ",
		"blocklist_frequency": " 12h ",
	})
	if !present || !en || src != "hagezi-light" || freq != "12h" {
		t.Errorf("full push mismatch: en=%v src=%q freq=%q present=%v", en, src, freq, present)
	}

	// Explicit empty sources overrides (deselect all).
	_, src, _, _, _, present = extractDNSBlocklistConfig(map[string]interface{}{
		"blocklist_sources": "",
	})
	if !present || src != "" {
		t.Errorf("empty sources override failed: src=%q present=%v", src, present)
	}

	// Wrong types are ignored (not present).
	_, _, _, _, _, present = extractDNSBlocklistConfig(map[string]interface{}{
		"blocklist_enabled":   "yes",
		"blocklist_frequency": 5,
	})
	if present {
		t.Errorf("wrong-typed values must not mark present")
	}

	// Blank frequency string does not override.
	_, _, freq, _, _, present = extractDNSBlocklistConfig(map[string]interface{}{
		"blocklist_frequency": "   ",
	})
	if present {
		t.Errorf("blank frequency must not mark present")
	}
	if freq != defaultDNSBlocklistFrequency {
		t.Errorf("blank frequency should keep default, got %q", freq)
	}
}

// ---- fetchDNSBlocklistSource (httptest) ----

func TestUc8DnsBlockFetchSourceOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("local=/ads.example/\nlocal=/track.example/\n"))
	}))
	t.Cleanup(srv.Close)
	body, err := fetchDNSBlocklistSource(srv.Client(), srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(body), "ads.example") {
		t.Errorf("body missing expected content: %q", body)
	}
}

func TestUc8DnsBlockFetchSourceNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	_, err := fetchDNSBlocklistSource(srv.Client(), srv.URL)
	if err == nil {
		t.Fatalf("expected error on 500")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Errorf("expected status in error, got %v", err)
	}
}

func TestUc8DnsBlockFetchSourceDialError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close() // now unreachable
	_, err := fetchDNSBlocklistSource(&http.Client{}, url)
	if err == nil {
		t.Fatalf("expected dial error on closed server")
	}
}

// ---- applyDNSBlocklist (source map + write + exec swaps) ----

func Uc8DnsBlockSwapSourceURLs(t *testing.T, m map[string]string) {
	t.Helper()
	orig := dnsBlocklistSourceURLs
	t.Cleanup(func() { dnsBlocklistSourceURLs = orig })
	dnsBlocklistSourceURLs = m
}

func TestUc8DnsBlockApplyNoValidSources(t *testing.T) {
	if err := applyDNSBlocklist("  , ,", ""); err == nil {
		t.Fatalf("expected error for empty source list")
	}
}

func TestUc8DnsBlockApplySuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("local=/ads.example/\nlocal=/track.example/")) // no trailing newline
	}))
	t.Cleanup(srv.Close)
	Uc8DnsBlockSwapSourceURLs(t, map[string]string{"test-src": srv.URL})

	origW := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origW })
	var written []byte
	var writtenPath string
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		writtenPath = path
		written = append([]byte(nil), data...)
		return nil
	}
	Uc8DnsBlockSwapExec(t, true)

	if err := applyDNSBlocklist("test-src,unknown-key", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if writtenPath != dnsBlocklistConfPath {
		t.Errorf("wrote to %q, want %q", writtenPath, dnsBlocklistConfPath)
	}
	s := string(written)
	if !strings.Contains(s, "Managed by Privycs") {
		t.Errorf("missing header: %q", s)
	}
	if !strings.Contains(s, "ads.example") {
		t.Errorf("missing downloaded body: %q", s)
	}
	if !strings.HasSuffix(s, "\n") {
		t.Errorf("expected trailing newline appended, got %q", s)
	}
}

func TestUc8DnsBlockApplyAllSourcesFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	t.Cleanup(srv.Close)
	Uc8DnsBlockSwapSourceURLs(t, map[string]string{"bad-src": srv.URL})

	origW := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origW })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		t.Fatalf("write must not be reached when all sources fail")
		return nil
	}
	if err := applyDNSBlocklist("bad-src", ""); err == nil {
		t.Fatalf("expected error when all sources fail")
	}
}

func TestUc8DnsBlockApplyWriteError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("local=/x/\n"))
	}))
	t.Cleanup(srv.Close)
	Uc8DnsBlockSwapSourceURLs(t, map[string]string{"s": srv.URL})

	origW := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origW })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		return os.ErrPermission
	}
	if err := applyDNSBlocklist("s", ""); err == nil {
		t.Fatalf("expected write error")
	}
}

func TestUc8DnsBlockApplyRestartError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("local=/x/\n"))
	}))
	t.Cleanup(srv.Close)
	Uc8DnsBlockSwapSourceURLs(t, map[string]string{"s": srv.URL})

	origW := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origW })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return nil }
	Uc8DnsBlockSwapExec(t, false) // systemctl restart fails

	if err := applyDNSBlocklist("s", ""); err == nil {
		t.Fatalf("expected restart error")
	}
}

// ---- removeDNSBlocklist (exec swap) ----

func TestUc8DnsBlockRemoveSuccess(t *testing.T) {
	uc8DnsBlockConfPresent(t, true)
	Uc8DnsBlockSwapExec(t, true)
	if err := removeDNSBlocklist(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc8DnsBlockRemoveError(t *testing.T) {
	uc8DnsBlockConfPresent(t, true)
	Uc8DnsBlockSwapExec(t, false)
	if err := removeDNSBlocklist(); err == nil {
		t.Fatalf("expected error when rm/systemctl fails")
	}
}

// ---- runOnce (calls applyDNSBlocklist directly, no goroutine) ----

func TestUc8DnsBlockRunOnce(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("local=/y/\n"))
	}))
	t.Cleanup(srv.Close)
	Uc8DnsBlockSwapSourceURLs(t, map[string]string{"k": srv.URL})
	origW := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origW })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return nil }
	Uc8DnsBlockSwapExec(t, true)

	m := &dnsBlocklistManager{}
	m.runOnce("k", "")           // success path
	m.runOnce("no-such-key", "") // apply fails, logged and swallowed (no panic)
}

// ---- configure: only the non-goroutine-spawning branches (race-safe) ----

func TestUc8DnsBlockConfigureDisabled(t *testing.T) {
	origW := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origW })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return nil }
	Uc8DnsBlockSwapExec(t, true)

	m := &dnsBlocklistManager{}
	m.configure(false, "hagezi-light", "1d", "", "", false)
	if m.state.Enabled {
		t.Errorf("expected disabled state")
	}
	if m.cancel != nil {
		t.Errorf("disabled configure must not spawn a goroutine")
	}
}

func TestUc8DnsBlockConfigureEnabledNoSources(t *testing.T) {
	origW := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origW })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return nil }
	Uc8DnsBlockSwapExec(t, true)

	m := &dnsBlocklistManager{}
	// Empty frequency should be normalized to the default.
	m.configure(true, "   ", "", "", "", false)
	if !m.state.Enabled {
		t.Errorf("expected enabled state persisted")
	}
	if m.state.Frequency != defaultDNSBlocklistFrequency {
		t.Errorf("empty frequency should normalize to default, got %q", m.state.Frequency)
	}
	if m.cancel != nil {
		t.Errorf("enabled-but-no-sources must not spawn a goroutine")
	}
}

// ---- attach (restore path; state disabled -> no goroutine) ----

func TestUc8DnsBlockAttachDisabled(t *testing.T) {
	origR := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origR })
	readFileWithSudo = func(path string) ([]byte, error) { return nil, os.ErrNotExist }
	origW := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = origW })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return nil }
	Uc8DnsBlockSwapExec(t, true)

	m := &dnsBlocklistManager{}
	m.attach(nil)
	if m.state.Enabled {
		t.Errorf("expected disabled after restore of missing state")
	}
	if m.cancel != nil {
		t.Errorf("disabled restore must not spawn a goroutine")
	}
}

// uc8DnsBlockConfPresent pins whether the blocklist drop-in "exists".
func uc8DnsBlockConfPresent(t *testing.T, present bool) {
	t.Helper()
	orig := dnsBlocklistConfPresent
	t.Cleanup(func() { dnsBlocklistConfPresent = orig })
	dnsBlocklistConfPresent = func() bool { return present }
}
