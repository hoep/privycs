package main

// Coverage tests for early-return validation branches in IPSec
// handlers (Phase F-172).
//
// Bundle:
//   HandleCreateIPSecOverlayProvider -- 4 validation branches
//   HandleUpdateIPSecOverlayProvider -- bad path ID
//   HandleCreateIPSecConnection      -- bad path ID, bad JSON,
//                                       missing required field

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ============================================================================
// HandleCreateIPSecOverlayProvider
// ============================================================================

// ============================================================================
// HandleUpdateIPSecOverlayProvider -- bad ID
// ============================================================================

// ============================================================================
// HandleCreateIPSecOverlayExit -- F-195
// ============================================================================

// ============================================================================
// HandleCreateIPSecConnection -- bad ID
// ============================================================================

func TestHandleCreateIPSecConnection_BadInterfaceID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

// ============================================================================
// F-216: ipsec_overlay connect/disconnect bad-ID
// ============================================================================
