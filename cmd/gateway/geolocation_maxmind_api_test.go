package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// The license key is write-only: GET reports that it is set, never the key.
func TestHandleGetGeoMaxMind_KeyNeverReturned(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery(`geo_maxmind_account_id`).
		WillReturnRows(sqlmock.NewRows([]string{"a", "k"}).AddRow("123456", "plain-license-key-wxyz"))
	w := httptest.NewRecorder()
	g.handleGetGeoMaxMind(w, httptest.NewRequest(http.MethodGet, "/x", nil))
	body := w.Body.String()
	if strings.Contains(body, "plain-license-key") {
		t.Fatalf("license key leaked: %s", body)
	}
	if !strings.Contains(body, `"license_key_set":true`) || !strings.Contains(body, `"source":"maxmind"`) {
		t.Fatalf("body %s", body)
	}
}

func TestHandleSetGeoMaxMind_RejectsNonNumericAccount(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	w := httptest.NewRecorder()
	g.handleSetGeoMaxMind(w, httptest.NewRequest(http.MethodPut, "/x", strings.NewReader(`{"account_id":"abc"}`)))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status %d", w.Code)
	}
}

// Without credentials (or before the migration) the mirror is the source.
func TestLoadGeoCredentials_MissingColumnsMeansNone(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery(`geo_maxmind_account_id`).WillReturnError(errColumnMissing)
	if c := loadGeoCredentials(t.Context(), g.geoDB()); c.usable() {
		t.Fatal("credentials reported without columns")
	}
}

var errColumnMissing = &testErr{"column geo_maxmind_account_id does not exist"}

type testErr struct{ s string }

func (e *testErr) Error() string { return e.s }
