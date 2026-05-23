package main

// Tests for suricata_api_helpers.go -- all 4 funcs 0%% -> 100%%.
// Pure helpers, no DB.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ============================================================================
// sendErrorResponse -- the (g *Gateway) HTTP error writer
// ============================================================================

func TestGateway_sendErrorResponse(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	w := httptest.NewRecorder()
	g.sendErrorResponse(w, "req-123", http.StatusBadRequest, "VALIDATION_ERROR", "bad input", "field 'name' missing")

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
	// Contract: Content-Type and X-Request-ID headers MUST be set.
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := w.Header().Get("X-Request-ID"); got != "req-123" {
		t.Errorf("X-Request-ID = %q want 'req-123'", got)
	}
	// Body shape pin.
	var got ErrorResponse
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Status != "error" {
		t.Errorf("status = %q want 'error'", got.Status)
	}
	if got.Code != "VALIDATION_ERROR" {
		t.Errorf("code = %q", got.Code)
	}
	if got.Message != "bad input" || got.Details != "field 'name' missing" {
		t.Errorf("message/details: %+v", got)
	}
	if got.RequestID != "req-123" {
		t.Errorf("body RequestID = %q (should match header)", got.RequestID)
	}
}

// ============================================================================
// generateRequestID / generateSessionID -- crypto/rand wrappers
// ============================================================================

func TestGenerateRequestID_FormatAndUniqueness(t *testing.T) {
	t.Parallel()
	id := generateRequestID()
	// Format: 'req_' prefix + 32 hex chars (16 bytes * 2).
	if !strings.HasPrefix(id, "req_") {
		t.Errorf("id = %q want 'req_'-prefix", id)
	}
	if len(id) != 4+32 {
		t.Errorf("id length = %d want %d", len(id), 4+32)
	}
	// Uniqueness: two consecutive calls must differ (extreme: birthday
	// paradox on 128 bits is effectively zero collisions).
	id2 := generateRequestID()
	if id == id2 {
		t.Errorf("two calls produced identical IDs: %q", id)
	}
}

func TestGenerateSessionID_FormatAndUniqueness(t *testing.T) {
	t.Parallel()
	id := generateSessionID()
	if !strings.HasPrefix(id, "session_") {
		t.Errorf("id = %q want 'session_'-prefix", id)
	}
	// 'session_' (8) + 32 hex chars
	if len(id) != 8+32 {
		t.Errorf("id length = %d want %d", len(id), 8+32)
	}
	id2 := generateSessionID()
	if id == id2 {
		t.Errorf("two calls produced identical IDs: %q", id)
	}
}

// ============================================================================
// convertConfigUpdateToMap -- pointer-field selective serialiser
// ============================================================================

// CONTRACT PIN: ONLY non-nil pointer fields are emitted into the map.
// The map is later sent over WebSocket and applied as a partial update;
// any key present means "set to this value" and any key absent means
// "leave unchanged". A regression that emitted nil pointers as 'null'
// would mass-clear the agent's config on every partial PUT.
func TestConvertConfigUpdateToMap_OnlyNonNilEmitted(t *testing.T) {
	t.Parallel()
	// All-nil request -> empty map.
	got := convertConfigUpdateToMap(&SuricataConfigUpdateRequest{})
	if len(got) != 0 {
		t.Errorf("all-nil should produce empty map, got %+v", got)
	}
}

func TestConvertConfigUpdateToMap_EmitsSetFieldsOnly(t *testing.T) {
	t.Parallel()
	autoBan := true
	autoBanCritical := true
	banDurCritical := "24h"
	enableET := true
	respect := true
	thresholdCount := 5
	thresholdWindow := "1m"
	cats := []string{"trojan", "exploit"}

	req := &SuricataConfigUpdateRequest{
		AutoBanEnabled:           &autoBan,
		AutoBanCritical:          &autoBanCritical,
		BanDurationCritical:      &banDurCritical,
		AutoBanCategories:        cats, // already a slice -- non-nil check applies
		ThresholdCount:           &thresholdCount,
		ThresholdWindow:          &thresholdWindow,
		RespectCrowdSecWhitelist: &respect,
		EnableETOpen:             &enableET,
		// Deliberately leave AutoBanHigh/Medium/Low + BanDurationHigh/etc.
		// + EnableETProapi as nil to verify they are NOT emitted.
	}
	got := convertConfigUpdateToMap(req)

	// Set fields present with the dereferenced value.
	if got["auto_ban_enabled"] != true {
		t.Errorf("auto_ban_enabled = %v", got["auto_ban_enabled"])
	}
	if got["auto_ban_critical"] != true {
		t.Errorf("auto_ban_critical = %v", got["auto_ban_critical"])
	}
	if got["ban_duration_critical"] != "24h" {
		t.Errorf("ban_duration_critical = %v", got["ban_duration_critical"])
	}
	if got["threshold_count"] != 5 {
		t.Errorf("threshold_count = %v", got["threshold_count"])
	}
	if got["respect_crowdsec_whitelist"] != true {
		t.Errorf("respect_crowdsec_whitelist = %v", got["respect_crowdsec_whitelist"])
	}
	if got["enable_et_open"] != true {
		t.Errorf("enable_et_open = %v", got["enable_et_open"])
	}
	// auto_ban_categories preserved as the slice (no deref).
	if cats2, ok := got["auto_ban_categories"].([]string); !ok || len(cats2) != 2 {
		t.Errorf("auto_ban_categories = %+v", got["auto_ban_categories"])
	}

	// Unset fields ABSENT (this is the contract pin).
	for _, k := range []string{
		"auto_ban_high", "auto_ban_medium", "auto_ban_low",
		"ban_duration_high", "ban_duration_medium", "ban_duration_low",
		"enable_et_pro",
	} {
		if _, present := got[k]; present {
			t.Errorf("unset pointer field %q must NOT be in map, got %v", k, got[k])
		}
	}
}

// CONTRACT PIN: AutoBanCategories is a slice, NOT a pointer. The nil
// check in the source is the standard Go 'if req.AutoBanCategories
// != nil' on a slice. An empty []string{} is NOT nil, so it WOULD
// emit -- pinning that here so a refactor doesn't accidentally
// convert it to a nil-check-on-len-zero.
func TestConvertConfigUpdateToMap_EmptySliceIsEmitted(t *testing.T) {
	t.Parallel()
	emptyCats := []string{} // empty but not nil
	req := &SuricataConfigUpdateRequest{AutoBanCategories: emptyCats}
	got := convertConfigUpdateToMap(req)
	if _, present := got["auto_ban_categories"]; !present {
		t.Error("non-nil empty []string should be emitted (current contract)")
	}
}

func TestConvertConfigUpdateToMap_NilCategoriesNotEmitted(t *testing.T) {
	t.Parallel()
	req := &SuricataConfigUpdateRequest{AutoBanCategories: nil}
	got := convertConfigUpdateToMap(req)
	if _, present := got["auto_ban_categories"]; present {
		t.Error("nil AutoBanCategories MUST NOT be emitted")
	}
}
