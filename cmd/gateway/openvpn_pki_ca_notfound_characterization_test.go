package main

// Characterization tests pinning the now-LIVE 404 "CA not found" for every
// OpenVPN CA-lookup handler whose dead-404 was fixed by the scanCA %w wrap +
// errors.Is change. Before the fix these all returned 500 for a missing CA
// (scanCA converted sql.ErrNoRows to a plain string error, defeating the
// handlers' direct `== sql.ErrNoRows`). Each reaches the CA lookup through a
// single sqlmock'd query (FROM openvpn_certificate_authorities). Test-only.

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

func TestOpenVPNCALookupHandlers_MissingCA_404(t *testing.T) {
	cases := []struct {
		name   string
		method string
		fn     func(*Gateway, http.ResponseWriter, *http.Request)
		body   string // must pass any pre-lookup validation so the CA lookup is reached
	}{
		{"GetCA", http.MethodGet, (*Gateway).HandleGetOpenVPNCA, "{}"},
		{"DeleteCA", http.MethodDelete, (*Gateway).HandleDeleteOpenVPNCA, "{}"},
		{"UpdateCRL", http.MethodPost, (*Gateway).HandleUpdateOpenVPNCRL, "{}"},
		{"GetCRL", http.MethodGet, (*Gateway).HandleGetOpenVPNCRL, "{}"},
		// GenerateDHParams validates key_size BEFORE the CA lookup.
		{"GenerateDHParams", http.MethodPost, (*Gateway).HandleGenerateDHParams, `{"key_size":2048}`},
		{"GenerateTLSAuth", http.MethodPost, (*Gateway).HandleGenerateTLSAuth, "{}"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("sqlmock.New: %v", err)
			}
			t.Cleanup(func() { _ = db.Close() })
			g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}
			mock.ExpectQuery("FROM openvpn_certificate_authorities").WillReturnError(sql.ErrNoRows)

			req := httptest.NewRequest(c.method, "/api/v1/openvpn/cas/424242", bytes.NewReader([]byte(c.body)))
			req = mux.SetURLVars(req, map[string]string{"id": "424242"})
			w := httptest.NewRecorder()
			c.fn(g, w, req)

			if w.Code != http.StatusNotFound {
				t.Fatalf("%s: expected 404, got %d (body=%s)", c.name, w.Code, w.Body.String())
			}
			if !bytes.Contains(w.Body.Bytes(), []byte("CA not found")) {
				t.Errorf("%s: expected body 'CA not found', got %s", c.name, w.Body.String())
			}
		})
	}
}
