package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// p3overprovapimkHandler builds a zero-value OverlayProviderAPIHandler. This is
// safe for the malformed-body paths below because json.Decode fails before any
// use-case / DB field on the handler is touched.
func p3overprovapimkHandler() *OverlayProviderAPIHandler {
	return &OverlayProviderAPIHandler{}
}

func TestP3OverProvApi_HandleImportProvider_InvalidBody(t *testing.T) {
	h := p3overprovapimkHandler()
	req := httptest.NewRequest("POST", "/api/v1/overlay/providers/import", bytes.NewBufferString("{not-json"))
	rec := httptest.NewRecorder()

	h.HandleImportProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for malformed JSON body, got %d", rec.Code)
	}
}

func TestP3OverProvApi_HandleActivateProvider_InvalidBody(t *testing.T) {
	h := p3overprovapimkHandler()
	req := httptest.NewRequest("POST", "/api/v1/overlay/providers/activate", bytes.NewBufferString("not json at all"))
	rec := httptest.NewRecorder()

	h.HandleActivateProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for malformed JSON body, got %d", rec.Code)
	}
}

func TestP3OverProvApi_HandleSelectBestEndpoint_InvalidBody(t *testing.T) {
	h := p3overprovapimkHandler()
	req := httptest.NewRequest("POST", "/api/v1/overlay/providers/select-best", bytes.NewBufferString("{"))
	rec := httptest.NewRecorder()

	h.HandleSelectBestEndpoint(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for malformed JSON body, got %d", rec.Code)
	}
}
