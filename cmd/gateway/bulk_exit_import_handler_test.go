package main

import (
	"archive/zip"
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// makeTestZip builds an in-memory ZIP from name->content.
func makeTestZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("zip write %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

// postBulkImport invokes HandleBulkExitImport with a multipart body. A nil
// zipBytes omits the file field; an empty providerID omits that field.
func postBulkImport(t *testing.T, zipBytes []byte, providerID string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if providerID != "" {
		_ = mw.WriteField("provider_interface_id", providerID)
	}
	if zipBytes != nil {
		fw, err := mw.CreateFormFile("zip", "profiles.zip")
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := fw.Write(zipBytes); err != nil {
			t.Fatalf("write form file: %v", err)
		}
	}
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/exits/bulk-import", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()

	// A zero-value Gateway is sufficient: every reject path below returns 400
	// BEFORE the handler touches g.dbManager (detection + field validation all
	// happen before the provider-interface lookup and the job INSERT).
	g := &Gateway{}
	g.HandleBulkExitImport(rec, req)
	return rec
}

// TestHandleBulkExitImport_RejectPaths verifies the pre-DB validation guards:
// the no-mixed-configs rule, empty/unrecognised archives, and missing fields
// are all rejected with 400 and a helpful message, without any DB access.
func TestHandleBulkExitImport_RejectPaths(t *testing.T) {
	tests := []struct {
		name      string
		zip       map[string]string // nil => omit file entirely
		omitZip   bool
		provider  string // "" => omit field
		wantCode  int
		wantInMsg string
	}{
		{
			name:      "mixed protocol archive",
			zip:       map[string]string{"de.conf": "x", "fr.ovpn": "y"},
			provider:  "1",
			wantCode:  http.StatusBadRequest,
			wantInMsg: "mixed-protocol",
		},
		{
			name:      "mixed protocols, sswan ignored",
			zip:       map[string]string{"a.conf": "x", "b.ovpn": "y", "c.sswan": "z"},
			provider:  "1",
			wantCode:  http.StatusBadRequest,
			wantInMsg: "mixed-protocol",
		},
		{
			name:      "no recognised profiles",
			zip:       map[string]string{"readme.txt": "x", "notes.md": "y"},
			provider:  "1",
			wantCode:  http.StatusBadRequest,
			wantInMsg: "no recognised",
		},
		{
			name:      "missing provider_interface_id",
			zip:       map[string]string{"de.conf": "x"},
			provider:  "",
			wantCode:  http.StatusBadRequest,
			wantInMsg: "provider_interface_id",
		},
		{
			name:      "missing zip file",
			omitZip:   true,
			provider:  "1",
			wantCode:  http.StatusBadRequest,
			wantInMsg: "zip file is required",
		},
		{
			name:      "invalid (non-zip) upload",
			zip:       nil, // sentinel: send raw bytes that are not a zip
			provider:  "1",
			wantCode:  http.StatusBadRequest,
			wantInMsg: "invalid ZIP",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var zipBytes []byte
			switch {
			case tc.omitZip:
				zipBytes = nil
			case tc.zip == nil:
				zipBytes = []byte("this is not a zip archive")
			default:
				zipBytes = makeTestZip(t, tc.zip)
			}

			rec := postBulkImport(t, zipBytes, tc.provider)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d (body=%q)", rec.Code, tc.wantCode, rec.Body.String())
			}
			if tc.wantInMsg != "" && !strings.Contains(rec.Body.String(), tc.wantInMsg) {
				t.Errorf("body = %q, want substring %q", rec.Body.String(), tc.wantInMsg)
			}
		})
	}
}
