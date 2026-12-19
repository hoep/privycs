package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// Under go test the host apply seam is off, so generateLogrotateFile must fail
// closed without touching /etc/logrotate.d or /etc/cron.hourly.
func TestGwLogRot_HostApplyDisabledInTests(t *testing.T) {
	if logrotateHostApplyEnabled {
		t.Fatal("logrotateHostApplyEnabled must be false under go test")
	}
	for _, enabled := range []bool{true, false} {
		err := generateLogrotateFile(&GatewayLogRotationConfig{Enabled: enabled, Frequency: "daily", RetentionDays: 3, MaxSizeMB: 50})
		if err == nil || !strings.Contains(err.Error(), "disabled") {
			t.Errorf("enabled=%v: expected fail-closed error, got %v", enabled, err)
		}
	}
}

// A saved config whose file could not be written must answer applied=false so
// the UI does not report it as active.
func TestGwLogRot_Update_ApplyFails_ReportsNotApplied(t *testing.T) {
	g, mock := gwLogRotGateway(t)
	body, _ := json.Marshal(GatewayLogRotationConfig{
		Enabled: true, Frequency: "daily", RetentionDays: 7, MaxSizeMB: 50, Compress: true,
	})
	mock.ExpectExec(`INSERT INTO system_config`).WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/settings/log-rotation", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	g.HandleUpdateGatewayLogRotation(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	resp := gwLogRotDecode(t, rr.Body.Bytes())
	if resp["applied"] != false {
		t.Errorf("expected applied=false, got %v", resp["applied"])
	}
	if msg, _ := resp["message"].(string); !strings.Contains(msg, "generation failed") {
		t.Errorf("unexpected message: %q", msg)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// Only rotated gateway.log files count; agent.log files belong to the site
// rotation and must not inflate the number.
func TestGwLogRot_CountRotatedFiles_GatewayOnly(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"gateway.log", "gateway.log.1", "gateway.log.2.gz", "agent.log", "agent.log.1", "agent.log.2.gz", "other.gz"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got := countRotatedGatewayLogs(dir); got != 2 {
		t.Errorf("expected 2 rotated gateway logs, got %d", got)
	}
}
