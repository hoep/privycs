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
