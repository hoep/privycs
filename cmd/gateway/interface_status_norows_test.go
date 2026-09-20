package main

import (
	"database/sql"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/logger"
)

// captureGatewayLog runs fn with the global logger writing into a pipe and
// returns everything it logged.
//
// The logger captures os.Stdout when it is constructed, so the redirect has to
// happen before InitGlobalLogger. The level is forced to DEBUG so a Debug line
// is actually emitted -- on the production INFO level it would be suppressed,
// which is the entire point of the change under test.
func captureGatewayLog(t *testing.T, fn func()) string {
	t.Helper()

	origStdout := os.Stdout
	origLevel := logger.GetGlobalLevel()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w
	logger.InitGlobalLogger("gateway", logger.DEBUG)

	t.Cleanup(func() {
		os.Stdout = origStdout
		logger.InitGlobalLogger("gateway", origLevel)
	})

	fn()

	if cerr := w.Close(); cerr != nil {
		t.Fatalf("close pipe writer: %v", cerr)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read pipe: %v", err)
	}
	return string(out)
}

// TestMissingInterfaceRowIsNotAnError pins the fix for the error flood.
//
// An overlay provider exit is tracked as a PEER, so a state change naming one
// finds no row in wireguard_interfaces. That is an expected outcome, not a query
// failure: on 2026-09-20 it produced 38 of the last 400 gateway error lines.
func TestMissingInterfaceRowIsNotAnError(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT status FROM wireguard_interfaces").
		WillReturnRows(sqlmock.NewRows([]string{"status"})) // no rows -> sql.ErrNoRows

	var changed bool
	out := captureGatewayLog(t, func() {
		changed = gw.checkInterfaceStatusChanged("FI-HEL-WG-V001", "agent-privycs-us", "active")
	})

	if changed {
		t.Error("an untracked interface must not be reported as changed")
	}
	if strings.Contains(out, "[ERROR]") {
		t.Errorf("a missing row was logged at Error level again:\n%s", out)
	}
	if !strings.Contains(out, "[DEBUG]") || !strings.Contains(out, "FI-HEL-WG-V001") {
		t.Errorf("the dropped event must still be recorded at Debug, naming the "+
			"interface; got:\n%s", out)
	}
}

// TestRealQueryFailureStaysAnError is the control: only ErrNoRows is tolerated.
// A broken connection is a genuine fault and must keep its Error line.
func TestRealQueryFailureStaysAnError(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT status FROM wireguard_interfaces").
		WillReturnError(sql.ErrConnDone)

	var changed bool
	out := captureGatewayLog(t, func() {
		changed = gw.checkInterfaceStatusChanged("wg0", "agent-privycs-dev", "active")
	})

	if changed {
		t.Error("a failed lookup must not be reported as changed")
	}
	if !strings.Contains(out, "[ERROR]") ||
		!strings.Contains(out, "Failed to query interface status") {
		t.Errorf("a real query failure must still be logged at Error level; got:\n%s", out)
	}
}
