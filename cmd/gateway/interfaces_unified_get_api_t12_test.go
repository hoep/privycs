package main

// Additional coverage for HandleGetInterfaceByID (Phase T12, batch D).
//
// interfaces_unified_get_api_test.go covers the bad-ID guard. This adds the
// valid-ID path: with an unconfigured sqlmock DB, all three protocol probes
// (wireguard, openvpn, ipsec) error out and the handler falls through to the
// final "not found" response.

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestT12D_HandleGetInterfaceByID_AllProbesMiss_404(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "123"})
	w := httptest.NewRecorder()
	g.HandleGetInterfaceByID(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d: %s", w.Code, w.Body.String())
	}
}
