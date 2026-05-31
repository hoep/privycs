package main

// Coverage tests for gateway_log_rotation_api.go validation
// branches (Phase F-301).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleUpdateGatewayLogRotation_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleUpdateGatewayLogRotation(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// Note: HandleUpdateGatewayLogRotation calls g.dbManager.GetDB()
// after the validateGatewayLogRotationConfig pass. Empty config
// passes validation (defaults applied), so it reaches the nil-DB
// deref. Only the bad-JSON branch is safely testable with bare gw.
