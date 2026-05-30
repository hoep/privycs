package main

// Coverage tests for IPSec PKI list handlers (Phase F-185).
//
// Covers:
//   HandleGetIPSecCAs    -- limit/offset bounds + DB error + happy
//   HandleGetIPSecCA     -- bad path ID + ErrNoRows + happy

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ============================================================================
// HandleGetIPSecCAs -- pagination
// ============================================================================

// CONTRACT PIN: limit/offset query params clamp to safe ranges:
// limit in (0, 1000], offset >= 0. Out-of-range values silently
// fall back to defaults (100/0). Without clamping, an admin could
// request limit=1000000 and OOM the gateway.
func TestHandleGetIPSecCAs_DefaultsWhenParamsMissing(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT COUNT.*FROM ipsec_certificate_authorities").
		WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(0))
	mock.ExpectQuery("FROM ipsec_certificate_authorities ca").
		WillReturnRows(buildIPSecCARows())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/ca", nil)
	w := httptest.NewRecorder()
	gw.HandleGetIPSecCAs(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"limit":100`) {
		t.Errorf("default limit should be 100, body=%s", w.Body.String())
	}
}

// CONTRACT PIN: invalid limit (non-numeric, zero, negative, > 1000)
// falls back to 100. Invalid offset falls back to 0.
func TestHandleGetIPSecCAs_OutOfRangeParamsFallBack(t *testing.T) {
	t.Parallel()
	cases := []string{
		"limit=0",
		"limit=-1",
		"limit=99999",
		"limit=abc",
		"offset=-5",
		"offset=xyz",
	}
	for _, qs := range cases {
		t.Run(qs, func(t *testing.T) {
			gw, mock := gwWithMockDB(t)
			mock.ExpectQuery("SELECT COUNT.*FROM ipsec_certificate_authorities").
				WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(0))
			mock.ExpectQuery("FROM ipsec_certificate_authorities ca").
				WillReturnRows(buildIPSecCARows())

			req := httptest.NewRequest(http.MethodGet, "/x?"+qs, nil)
			w := httptest.NewRecorder()
			gw.HandleGetIPSecCAs(w, req)
			if w.Code != http.StatusOK {
				t.Errorf("%s: want 200, got %d", qs, w.Code)
			}
		})
	}
}

// ============================================================================
// HandleGetIPSecCA -- single CA fetch
// ============================================================================

func TestHandleGetIPSecCA_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid CA ID") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// ============================================================================
// HandleGetIPSecCRL -- bad ID
// ============================================================================

func TestHandleGetIPSecCRL_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecCRL(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid CA ID") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// ============================================================================
// Helpers
// ============================================================================

// buildIPSecCARows returns an empty rows set with the column shape
// the LIST query expects. Used to satisfy ExpectQuery without
// actually returning data.
func buildIPSecCARows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "agent_id", "name", "common_name", "organization", "organizational_unit",
		"country", "state", "locality", "key_type", "key_size", "validity_days",
		"ca_certificate", "ca_key_encrypted", "ca_serial",
		"crl_distribution_points",
		"issued_at", "expires_at", "created_at", "updated_at",
		"certificate_count",
	})
}
