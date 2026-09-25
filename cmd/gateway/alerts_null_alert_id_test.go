package main

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// system_alerts_history accumulated 7376 rows with no alert_id out of 17105, all
// written by logNotificationEvent before it supplied one. SystemAlert.AlertID is a
// string, so scanning a NULL aborted the whole query and GetActiveAlerts returned
// 500 -- for months, unnoticed, because no part of the interface calls that endpoint.
//
// Two things have to hold from now on: the read path survives a NULL that is already
// in the table, and the write path stops creating more.

// alertsRepoWithMock builds the repository over a mocked database.
func alertsRepoWithMock(t *testing.T) (*AlertsRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewAlertsRepository(func() *sql.DB { return db }), mock
}

// activeAlertColumns mirrors the SELECT list of GetActiveAlerts.
func activeAlertColumns() []string {
	return []string{
		"id", "alert_id", "alert_type", "severity", "category", "title", "message",
		"metric_value", "threshold_value", "created_at", "acknowledged_at",
		"server_id", "agent_id", "hostname", "actions_available", "metadata",
	}
}

// TestActiveAlertsSurviveANullAlertID is the regression. A single NULL used to fail
// the entire request, so one untended row hid every real alert.
func TestActiveAlertsSurviveANullAlertID(t *testing.T) {
	repo, mock := alertsRepoWithMock(t)

	// The database applies COALESCE(alert_id, '') now, so the driver sees an empty
	// string where the column is NULL. The row below is what reaches the scan.
	// The last two values are actions_available and metadata: the query COALESCEs
	// them to '{}', so the driver never hands the scan a NULL for a json.RawMessage.
	// Passing nil here instead reproduces the original failure, which is what the
	// first version of this test did -- and it found that alert_id was only the
	// first of three NULL-intolerant columns.
	rows := sqlmock.NewRows(activeAlertColumns()).
		AddRow(1, "", "agent_disconnected", "warning", "system", "t1", "m1",
			nil, nil, time.Now(), nil, nil, nil, nil, []byte("{}"), []byte("{}")).
		AddRow(2, "real_123", "gateway_low_agent_count", "critical", "system", "t2", "m2",
			nil, nil, time.Now(), nil, nil, nil, nil, []byte("{}"), []byte("{}"))
	mock.ExpectQuery("FROM system_alerts_history").WillReturnRows(rows)

	alerts, err := repo.GetActiveAlerts(context.Background())
	if err != nil {
		t.Fatalf("a row without an alert_id must not fail the query: %v", err)
	}
	if len(alerts) != 2 {
		t.Fatalf("got %d alerts, want 2", len(alerts))
	}
	if alerts[0].AlertID != "" {
		t.Errorf("alert without identity = %q, want empty", alerts[0].AlertID)
	}
	if alerts[1].AlertID != "real_123" {
		t.Errorf("second alert lost its identity: %q", alerts[1].AlertID)
	}
}

// TestActiveAlertsQueryCoalescesAlertID pins the COALESCE itself. Without it the
// driver hands the scan a NULL and the test above cannot represent the real failure.
func TestActiveAlertsQueryCoalescesAlertID(t *testing.T) {
	src, err := os.ReadFile("alerts_repository.go")
	if err != nil {
		t.Fatalf("read alerts_repository.go: %v", err)
	}
	text := string(src)

	for _, fn := range []string{"GetActiveAlerts", "GetAlertHistory"} {
		idx := strings.Index(text, "func (r *AlertsRepository) "+fn+"(")
		if idx < 0 {
			t.Errorf("%s not found", fn)
			continue
		}
		body := text[idx:]
		if end := strings.Index(body, "FROM system_alerts_history"); end > 0 {
			body = body[:end]
		}
		for _, want := range []string{
			"COALESCE(alert_id, '')",
			"COALESCE(actions_available, '{}'::jsonb)",
			"COALESCE(metadata, '{}'::jsonb)",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s is missing %s; a NULL in that column aborts the whole "+
					"query and the endpoint returns 500", fn, want)
			}
		}
		if fn == "GetAlertHistory" &&
			!strings.Contains(body, "COALESCE(actions_taken, '{}'::jsonb)") {
			t.Error("GetAlertHistory selects actions_taken without COALESCE; that " +
				"column is NULL in every row of the table, so the query fails always")
		}
	}
}

// TestNotificationEventsAreWrittenWithIdentityAndClosed covers the write path.
//
// A dispatched notification is a historical fact. Written without an alert_id it
// could never be acknowledged or resolved, and written with resolved defaulting to
// false it appeared as an open condition -- including the recovery notifications
// whose entire purpose is to say a problem is over. 7303 rows were in that state.
func TestNotificationEventsAreWrittenWithIdentityAndClosed(t *testing.T) {
	src, err := os.ReadFile("../../internal/gateway/repository/notification_dispatcher_sqlimpl.go")
	if err != nil {
		t.Skipf("repository source not reachable from here: %v", err)
	}
	text := string(src)

	idx := strings.Index(text, "func (r *NotificationDispatcherSQL) InsertSystemAlertHistory(")
	if idx < 0 {
		t.Fatal("InsertSystemAlertHistory not found")
	}
	body := text[idx:]
	if end := strings.Index(body, "\n}"); end > 0 {
		body = body[:end]
	}

	if !strings.Contains(body, "alert_id") {
		t.Error("InsertSystemAlertHistory writes no alert_id; the row cannot be " +
			"acknowledged or resolved and breaks the read path")
	}
	if !strings.Contains(body, "TRUE") {
		t.Error("InsertSystemAlertHistory does not mark the row resolved; a dispatched " +
			"notification is a historical fact, not an open condition")
	}
	if !strings.Contains(body, "notification_dispatched") {
		t.Error("the resolution_method marker is missing; it is what distinguishes " +
			"these rows from the backfilled ones in migration 20260925180000")
	}
}

// TestNotificationEventCallerSuppliesAnID pins the caller side: the SQL expects an
// alert_id as its first argument and logNotificationEvent has to produce one.
func TestNotificationEventCallerSuppliesAnID(t *testing.T) {
	src, err := os.ReadFile("notification_dispatcher.go")
	if err != nil {
		t.Fatalf("read notification_dispatcher.go: %v", err)
	}
	text := string(src)

	idx := strings.Index(text, "func (d *NotificationDispatcher) logNotificationEvent(")
	if idx < 0 {
		t.Fatal("logNotificationEvent not found")
	}
	body := text[idx:]
	if end := strings.Index(body, "\n}"); end > 0 {
		body = body[:end]
	}

	if !strings.Contains(body, "alertID") {
		t.Error("logNotificationEvent passes no alert_id; the column would be NULL again")
	}
	if !strings.Contains(body, "UnixNano()") {
		t.Error("the generated alert_id is not unique per event; the table's " +
			"convention is <source>_<nanotime>")
	}
}
