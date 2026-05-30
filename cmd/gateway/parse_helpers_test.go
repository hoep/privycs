package main

// Coverage tests for analytics + audit query-parameter parsers
// (Phase F-166).
//
// Covers:
//   parseAnalyticsQueryParams -- pure URL.Query() parser; emits
//                                ValidationError with specific
//                                operator-visible wording.
//   parseAuditFilter          -- pure URL.Query() parser; builds an
//                                AuditEventFilter with pagination
//                                defaults + RFC3339 time-range bounds.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ============================================================================
// parseAnalyticsQueryParams
// ============================================================================

func TestParseAnalyticsQueryParams_HappyPath(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/analytics?agent_id=a-1&from=2026-01-01T00:00:00Z&to=2026-01-02T00:00:00Z",
		nil)
	agent, from, to, err := parseAnalyticsQueryParams(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if agent != "a-1" {
		t.Errorf("agent: got %q want a-1", agent)
	}
	if from.IsZero() || to.IsZero() {
		t.Error("from/to must be parsed")
	}
}

// CONTRACT PIN: each missing field surfaces a distinct error
// message naming the field. Lumping these together would force
// the admin UI to guess which field is wrong.
func TestParseAnalyticsQueryParams_MissingFields(t *testing.T) {
	t.Parallel()
	cases := []struct {
		query    string
		wantSubs string
	}{
		{"", "Missing required parameter: agent_id"},
		{"agent_id=a", "Missing required parameter: from"},
		{"agent_id=a&from=2026-01-01T00:00:00Z", "Missing required parameter: to"},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "/x?"+c.query, nil)
		_, _, _, err := parseAnalyticsQueryParams(req)
		if err == nil {
			t.Errorf("%q: expected error", c.query)
			continue
		}
		if !strings.Contains(err.Error(), c.wantSubs) {
			t.Errorf("%q: error wording %q missing in %v", c.query, c.wantSubs, err)
		}
	}
}

func TestParseAnalyticsQueryParams_BadTimestamps(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet,
		"/x?agent_id=a&from=not-a-date&to=2026-01-02T00:00:00Z", nil)
	_, _, _, err := parseAnalyticsQueryParams(req)
	if err == nil || !strings.Contains(err.Error(), "Invalid 'from' timestamp") {
		t.Errorf("expected 'from' timestamp error, got %v", err)
	}

	req2 := httptest.NewRequest(http.MethodGet,
		"/x?agent_id=a&from=2026-01-01T00:00:00Z&to=garbage", nil)
	_, _, _, err = parseAnalyticsQueryParams(req2)
	if err == nil || !strings.Contains(err.Error(), "Invalid 'to' timestamp") {
		t.Errorf("expected 'to' timestamp error, got %v", err)
	}
}

// CONTRACT PIN: to-before-from is rejected. A reversed time range
// would silently return 0 rows -- the admin UI would interpret
// that as "no events" instead of a config error.
func TestParseAnalyticsQueryParams_ReversedRangeRejected(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet,
		"/x?agent_id=a&from=2026-02-01T00:00:00Z&to=2026-01-01T00:00:00Z", nil)
	_, _, _, err := parseAnalyticsQueryParams(req)
	if err == nil || !strings.Contains(err.Error(), "must be after") {
		t.Errorf("expected reversed-range error, got %v", err)
	}
}

// ============================================================================
// parseAuditFilter
// ============================================================================

// CONTRACT PIN: no query params -> default limit 100, no other
// fields set. The 100 default protects the admin UI from a runaway
// "list all events" scan.
func TestParseAuditFilter_DefaultsLimit100(t *testing.T) {
	t.Parallel()
	h := &AuditAPIHandlers{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	got, err := h.parseAuditFilter(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Limit != 100 {
		t.Errorf("default limit: got %d want 100", got.Limit)
	}
}

func TestParseAuditFilter_LimitBounds(t *testing.T) {
	t.Parallel()
	h := &AuditAPIHandlers{}
	for _, l := range []string{"-1", "1001", "abc", "99999"} {
		req := httptest.NewRequest(http.MethodGet, "/x?limit="+l, nil)
		_, err := h.parseAuditFilter(req)
		if err == nil {
			t.Errorf("limit=%s should fail", l)
		}
	}
}

func TestParseAuditFilter_BadCommandIDRejected(t *testing.T) {
	t.Parallel()
	h := &AuditAPIHandlers{}
	req := httptest.NewRequest(http.MethodGet, "/x?command_id=not-a-uuid", nil)
	_, err := h.parseAuditFilter(req)
	if err == nil || !strings.Contains(err.Error(), "invalid command_id") {
		t.Errorf("expected invalid command_id, got %v", err)
	}
}

func TestParseAuditFilter_BadBoolean(t *testing.T) {
	t.Parallel()
	h := &AuditAPIHandlers{}
	req := httptest.NewRequest(http.MethodGet, "/x?success=maybe", nil)
	_, err := h.parseAuditFilter(req)
	if err == nil || !strings.Contains(err.Error(), "invalid success parameter") {
		t.Errorf("expected invalid success error, got %v", err)
	}
}

func TestParseAuditFilter_BadTimeFormat(t *testing.T) {
	t.Parallel()
	h := &AuditAPIHandlers{}
	req := httptest.NewRequest(http.MethodGet, "/x?created_after=not-a-time", nil)
	_, err := h.parseAuditFilter(req)
	if err == nil || !strings.Contains(err.Error(), "invalid created_after format") {
		t.Errorf("expected time format error, got %v", err)
	}
	req2 := httptest.NewRequest(http.MethodGet, "/x?created_before=garbage", nil)
	_, err = h.parseAuditFilter(req2)
	if err == nil || !strings.Contains(err.Error(), "invalid created_before format") {
		t.Errorf("expected time format error, got %v", err)
	}
}

func TestParseAuditFilter_BadOffset(t *testing.T) {
	t.Parallel()
	h := &AuditAPIHandlers{}
	for _, o := range []string{"-1", "abc"} {
		req := httptest.NewRequest(http.MethodGet, "/x?offset="+o, nil)
		_, err := h.parseAuditFilter(req)
		if err == nil || !strings.Contains(err.Error(), "invalid offset") {
			t.Errorf("offset=%s expected error, got %v", o, err)
		}
	}
}

// CONTRACT PIN: all string-based filter fields pass through verbatim
// when present in the query string. Drift in field naming would
// silently drop the filter.
func TestParseAuditFilter_AllStringFieldsPropagate(t *testing.T) {
	t.Parallel()
	h := &AuditAPIHandlers{}
	req := httptest.NewRequest(http.MethodGet,
		"/x?event_type=login.success&user_id=u-1&username=alice&agent_id=a-1"+
			"&resource_type=peer&resource_id=p-1&event_category=auth"+
			"&severity=info&success=true&limit=50&offset=25"+
			"&sort_by=created_at&sort_order=desc", nil)
	got, err := h.parseAuditFilter(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.EventType != "login.success" {
		t.Errorf("EventType: %v", got.EventType)
	}
	if got.UserID != "u-1" {
		t.Errorf("UserID: %v", got.UserID)
	}
	if got.Username != "alice" {
		t.Errorf("Username: %v", got.Username)
	}
	if got.AgentID != "a-1" {
		t.Errorf("AgentID: %v", got.AgentID)
	}
	if got.Limit != 50 {
		t.Errorf("Limit: %d", got.Limit)
	}
	if got.Offset != 25 {
		t.Errorf("Offset: %d", got.Offset)
	}
	if got.SortBy != "created_at" {
		t.Errorf("SortBy: %v", got.SortBy)
	}
	if got.SortOrder != "desc" {
		t.Errorf("SortOrder: %v", got.SortOrder)
	}
}
