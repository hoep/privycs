package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func alertsHandlerWithMock(t *testing.T) (*AlertsHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewAlertsHandler(func() *sql.DB { return db }), mock
}

func TestHistoryPage(t *testing.T) {
	for query, want := range map[string][3]int{
		"":                               {24, 100, 0},
		"hours=168&limit=50&offset=100":  {168, 50, 100},
		"hours=-1&limit=0&offset=-5":     {24, 100, 0},
		"hours=x&limit=999999&offset=10": {24, 500, 10},
	} {
		hours, limit, offset := historyPage(httptest.NewRequest(http.MethodGet, "/?"+query, nil))
		if got := [3]int{hours, limit, offset}; got != want {
			t.Errorf("%q: %v, want %v", query, got, want)
		}
	}
}

func TestNotificationDeliveries(t *testing.T) {
	h, mock := alertsHandlerWithMock(t)
	mock.ExpectQuery("SELECT COUNT").WithArgs(24, "email", "failed").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(7))
	mock.ExpectQuery("SELECT l.id").WithArgs(24, "email", "failed", 5, 5).WillReturnRows(
		sqlmock.NewRows([]string{"id", "u", "e", "c", "t", "m", "s", "err", "at"}).
			AddRow("1", "u1", "", "email", "T", "M", "failed", "refused", time.Now()))
	w := httptest.NewRecorder()
	h.GetNotificationDeliveries(w, httptest.NewRequest(http.MethodGet, "/?channel=email&status=failed&limit=5&offset=5", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"total":7`) || !strings.Contains(w.Body.String(), `"error":"refused"`) {
		t.Errorf("%d %s", w.Code, w.Body)
	}

	mock.ExpectQuery("SELECT COUNT").WillReturnError(sql.ErrConnDone)
	w = httptest.NewRecorder()
	h.GetNotificationDeliveries(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != 500 {
		t.Errorf("a failed query answered %d", w.Code)
	}
	w = httptest.NewRecorder()
	h.GetNotificationDeliveries(w, httptest.NewRequest(http.MethodPost, "/", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST answered %d", w.Code)
	}
}

func TestAlertHistoryCounts(t *testing.T) {
	h, mock := alertsHandlerWithMock(t)
	mock.ExpectQuery("GROUP BY 1, 2").WithArgs(48).WillReturnRows(
		sqlmock.NewRows([]string{"s", "c", "n"}).AddRow("critical", "vpn_changes", 3))
	w := httptest.NewRecorder()
	h.GetAlertHistoryCounts(w, httptest.NewRequest(http.MethodGet, "/?hours=48", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"count":3`) {
		t.Errorf("%d %s", w.Code, w.Body)
	}
	mock.ExpectQuery("GROUP BY 1, 2").WillReturnError(sql.ErrConnDone)
	w = httptest.NewRecorder()
	h.GetAlertHistoryCounts(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != 500 {
		t.Errorf("a failed query answered %d", w.Code)
	}
	w = httptest.NewRecorder()
	h.GetAlertHistoryCounts(w, httptest.NewRequest(http.MethodPost, "/", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST answered %d", w.Code)
	}
}
