package main

// Characterization tests pinning the now-LIVE 404 "Interface not found" for the
// clean OpenVPN interface-lookup GET handlers, fixed by the scanInterface %w wrap
// + errors.Is change. Before the fix a missing interface returned 500 (scanInterface
// converted sql.ErrNoRows to a plain string error, defeating the handlers' direct
// `== sql.ErrNoRows`). Each gates on a single interface lookup. Test-only.

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

func TestOpenVPNInterfaceLookupHandlers_MissingInterface_404(t *testing.T) {
	cases := []struct {
		name string
		fn   func(*Gateway, http.ResponseWriter, *http.Request)
	}{
		{"GetTopClients", (*Gateway).HandleGetOpenVPNTopClients},
		{"GetConnectionHistory", (*Gateway).HandleGetOpenVPNConnectionHistory},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("sqlmock.New: %v", err)
			}
			t.Cleanup(func() { _ = db.Close() })
			g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}
			mock.ExpectQuery("FROM openvpn_interfaces").WillReturnError(sql.ErrNoRows)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces/424242/x", nil)
			req = mux.SetURLVars(req, map[string]string{"id": "424242"})
			w := httptest.NewRecorder()
			c.fn(g, w, req)

			if w.Code != http.StatusNotFound {
				t.Fatalf("%s: expected 404, got %d (body=%s)", c.name, w.Code, w.Body.String())
			}
			if !bytes.Contains(w.Body.Bytes(), []byte("Interface not found")) {
				t.Errorf("%s: expected body 'Interface not found', got %s", c.name, w.Body.String())
			}
		})
	}
}
