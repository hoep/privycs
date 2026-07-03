package main

// Coverage for cmd/gateway/overlay_provider_api.go
// Prefix: P4OverProvApi
//
// HandleImportProvider, HandleActivateProvider and HandleSelectBestEndpoint
// all decode a JSON request body as their very first step and respond 400
// before touching any use-case / DB field on the handler. A zero-value
// *OverlayProviderAPIHandler is therefore a safe receiver for the
// malformed-body branch of each.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func p4OverProvApiMkHandler() *OverlayProviderAPIHandler {
	return &OverlayProviderAPIHandler{}
}

func TestP4OverProvApiHandleImportProviderInvalidBody(t *testing.T) {
	h := p4OverProvApiMkHandler()
	req := httptest.NewRequest("POST", "/api/v1/overlay/providers/import", bytes.NewBufferString("{not-json"))
	rec := httptest.NewRecorder()

	h.HandleImportProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for malformed JSON body, got %d", rec.Code)
	}
}

func TestP4OverProvApiHandleActivateProviderInvalidBody(t *testing.T) {
	h := p4OverProvApiMkHandler()
	req := httptest.NewRequest("POST", "/api/v1/overlay/providers/activate", bytes.NewBufferString("not json at all"))
	rec := httptest.NewRecorder()

	h.HandleActivateProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for malformed JSON body, got %d", rec.Code)
	}
}

func TestP4OverProvApiHandleSelectBestEndpointInvalidBody(t *testing.T) {
	h := p4OverProvApiMkHandler()
	req := httptest.NewRequest("POST", "/api/v1/overlay/providers/select-best", bytes.NewBufferString("{"))
	rec := httptest.NewRecorder()

	h.HandleSelectBestEndpoint(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for malformed JSON body, got %d", rec.Code)
	}
}

func TestP4OverProvApiHandleImportProviderEmptyBody(t *testing.T) {
	h := p4OverProvApiMkHandler()
	req := httptest.NewRequest("POST", "/api/v1/overlay/providers/import", bytes.NewBufferString(""))
	rec := httptest.NewRecorder()

	h.HandleImportProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for empty body (EOF decode error), got %d", rec.Code)
	}
}
