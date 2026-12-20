package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestCollectorInterval_StoredOrDefault(t *testing.T) {
	g, mock := newTrafficFlowTestGateway(t)
	mock.ExpectQuery(`SELECT value FROM system_config WHERE key = \$1`).WithArgs(postureIntervalKey).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("1800"))
	if got := g.collectorInterval(context.Background(), postureIntervalKey, defaultPostureIntervalSeconds); got != 1800 {
		t.Errorf("stored value not used: %d", got)
	}
	mock.ExpectQuery(`SELECT value FROM system_config`).WillReturnError(errors.New("no rows"))
	if got := g.collectorInterval(context.Background(), trafficFlowIntervalKey, defaultTrafficFlowIntervalSeconds); got != 60 {
		t.Errorf("default not used: %d", got)
	}
	mock.ExpectQuery(`SELECT value FROM system_config`).WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("junk"))
	if got := g.collectorInterval(context.Background(), postureIntervalKey, 300); got != 300 {
		t.Errorf("junk must fall back to default: %d", got)
	}
	if got := (&Gateway{}).collectorInterval(context.Background(), postureIntervalKey, 300); got != 300 {
		t.Errorf("no database must fall back to default: %d", got)
	}
}

func TestHandleGetTrafficFlowInterval_ReturnsStored(t *testing.T) {
	h, mock := newTrafficFlowHandler(t)
	mock.ExpectQuery(`SELECT value FROM system_config`).WithArgs(trafficFlowIntervalKey).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("120"))
	w := httptest.NewRecorder()
	h.handleGetTrafficFlowInterval(w, httptest.NewRequest(http.MethodGet, "/x", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"interval":120`) {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}

func TestHandleSetPostureInterval_StoreFailureIs500(t *testing.T) {
	g, mock := newTrafficFlowTestGateway(t)
	mock.ExpectExec(`INSERT INTO system_config`).WillReturnError(errors.New("disk full"))
	h := &PosturePolicyAPIHandler{gateway: g}
	w := httptest.NewRecorder()
	h.handleSetPostureInterval(w, httptest.NewRequest(http.MethodPut, "/x", strings.NewReader(`{"interval_seconds":600}`)))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("a value that is not stored must not report success: %d %s", w.Code, w.Body.String())
	}
}

func TestConfigChangeActor(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/x", nil)
	if got := configChangeActor(r); got != "unknown" {
		t.Errorf("no claims: %q", got)
	}
	r = r.WithContext(withAuthenticatedUser(r.Context(), &JWTClaims{UserID: "u1", Email: "ops@example.invalid"}))
	if got := configChangeActor(r); got != "ops@example.invalid" {
		t.Errorf("got %q", got)
	}
}
