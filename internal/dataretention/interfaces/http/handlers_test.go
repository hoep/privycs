package http

// Tests for the HTTP handler layer's request-routing logic.
//
// The handlers each fan out to:
//   1. OPTIONS preflight short-circuit (always 200 OK).
//   2. Method-not-allowed gate (405 for wrong verbs).
//   3. JSON body decode (400 if malformed).
//   4. Use-case dispatch.
//
// We cover (1), (2), (3) here without standing up real use cases. (4) requires
// repository fakes and lives in Phase F.
//
// A handler with use-case dependencies that we DON'T construct will nil-deref
// when reached. To prove a non-(4) path is taken we rely on:
//   - OPTIONS  -> writes 200 then returns BEFORE touching use-case.
//   - wrong-method -> writes 405 then returns BEFORE touching use-case.
//   - bad-JSON on a POST/PUT -> Decode returns err BEFORE the use-case call.
// All three reach a `return` ahead of the nil deref.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// emptyHandler is a RetentionHandler with all use-case pointers nil. Safe for
// preflight/method-gate/JSON-decode tests that return before touching them.
func emptyHandler() *RetentionHandler {
	return &RetentionHandler{}
}

func runHandler(t *testing.T, h http.HandlerFunc, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, "/x", nil)
	} else {
		r = httptest.NewRequest(method, "/x", bytes.NewBufferString(body))
	}
	w := httptest.NewRecorder()
	h(w, r)
	return w
}

// ===== OPTIONS preflight short-circuits =====

func TestHandlers_OPTIONSPreflight(t *testing.T) {
	t.Parallel()
	h := emptyHandler()
	handlers := map[string]http.HandlerFunc{
		"GetActiveConfig":    h.GetActiveConfig,
		"UpdateConfig":       h.UpdateConfig,
		"ApplyPreset":        h.ApplyPreset,
		"GetPresetList":      h.GetPresetList,
		"TriggerAggregation": h.TriggerAggregation,
		"GetStorageStatus":   h.GetStorageStatus,
	}
	for name, fn := range handlers {
		t.Run(name, func(t *testing.T) {
			w := runHandler(t, fn, http.MethodOptions, "")
			if w.Code != http.StatusOK {
				t.Errorf("OPTIONS -> %d, want 200", w.Code)
			}
		})
	}
}

// ===== Wrong-method gate =====

func TestHandlers_MethodNotAllowed(t *testing.T) {
	t.Parallel()
	h := emptyHandler()
	cases := []struct {
		name  string
		fn    http.HandlerFunc
		wrong string
	}{
		{"GetActiveConfig POST", h.GetActiveConfig, http.MethodPost},
		{"UpdateConfig GET", h.UpdateConfig, http.MethodGet},
		{"ApplyPreset GET", h.ApplyPreset, http.MethodGet},
		{"GetPresetList POST", h.GetPresetList, http.MethodPost},
		{"TriggerAggregation GET", h.TriggerAggregation, http.MethodGet},
		{"GetStorageStatus POST", h.GetStorageStatus, http.MethodPost},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := runHandler(t, tc.fn, tc.wrong, "")
			if w.Code != http.StatusMethodNotAllowed {
				t.Errorf("%s %s -> %d, want 405", tc.name, tc.wrong, w.Code)
			}
		})
	}
}

// ===== Malformed JSON body =====

func TestHandlers_BadJSON(t *testing.T) {
	t.Parallel()
	h := emptyHandler()
	cases := []struct {
		name   string
		fn     http.HandlerFunc
		method string
	}{
		{"UpdateConfig", h.UpdateConfig, http.MethodPut},
		{"ApplyPreset", h.ApplyPreset, http.MethodPost},
		{"TriggerAggregation", h.TriggerAggregation, http.MethodPost},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := runHandler(t, tc.fn, tc.method, "this-is-not-json")
			if w.Code != http.StatusBadRequest {
				t.Errorf("%s bad JSON -> %d, want 400", tc.name, w.Code)
			}
			if !strings.Contains(w.Body.String(), "Invalid request body") {
				t.Errorf("body should describe bad-JSON: %q", w.Body.String())
			}
		})
	}
}

// ===== getAvailablePresets =====

func TestGetAvailablePresets(t *testing.T) {
	t.Parallel()
	presets := getAvailablePresets()
	if len(presets) != 4 {
		t.Fatalf("want 4 presets, got %d", len(presets))
	}
	// Each entry has the expected keys.
	wantKeys := []string{
		"preset", "name", "description", "raw_hours", "one_min_days",
		"five_min_days", "hourly_days", "non_aggregated_days",
		"estimated_size_mb", "estimated_savings_percent",
	}
	for i, p := range presets {
		for _, k := range wantKeys {
			if _, ok := p[k]; !ok {
				t.Errorf("preset[%d] missing key %q", i, k)
			}
		}
	}
}

// ===== stringContains =====

func TestStringContains(t *testing.T) {
	t.Parallel()
	cases := []struct {
		s, sub string
		want   bool
	}{
		{"hello world", "world", true},
		{"hello world", "hello", true},
		{"hello world", "xyz", false},
		{"", "", true},
		{"abc", "abcd", false}, // sub longer than s
		{"abc", "a", true},
	}
	for _, tc := range cases {
		if got := stringContains(tc.s, tc.sub); got != tc.want {
			t.Errorf("stringContains(%q, %q) = %v, want %v", tc.s, tc.sub, got, tc.want)
		}
	}
}

// ===== RegisterRoutes wires every route =====

func TestRegisterRoutes_AllPathsRegistered(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	h := emptyHandler()
	RegisterRoutes(mux, h)

	paths := []string{
		"/api/v1/data-retention/config",
		"/api/v1/data-retention/config/update",
		"/api/v1/data-retention/preset",
		"/api/v1/data-retention/presets",
		"/api/v1/data-retention/status",
		"/api/v1/data-retention/aggregate",
	}
	for _, p := range paths {
		t.Run(p, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodOptions, p, nil)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			// All these endpoints accept OPTIONS and return 200.
			if w.Code != http.StatusOK {
				t.Errorf("path %q -> %d, want 200", p, w.Code)
			}
		})
	}
}

// ===== NewRetentionHandler constructor =====

func TestNewRetentionHandler(t *testing.T) {
	t.Parallel()
	h := NewRetentionHandler(nil, nil, nil, nil, nil)
	if h == nil {
		t.Fatal("constructor returned nil")
	}
	// All UC fields are nil -- that's the expected state when caller passes
	// nil pointers. The constructor itself just assigns.
}
