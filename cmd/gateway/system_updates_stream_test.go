package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// streamEvents decodes the NDJSON body of HandleUpgrade.
func streamEvents(t *testing.T, body string) []map[string]interface{} {
	t.Helper()
	var out []map[string]interface{}
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		var ev map[string]interface{}
		if err := json.Unmarshal(sc.Bytes(), &ev); err != nil {
			t.Fatalf("not one JSON object per line: %q (%v)", sc.Text(), err)
		}
		out = append(out, ev)
	}
	return out
}

func withUpgradeCommand(t *testing.T, script string) {
	t.Helper()
	prev := systemUpgradeTestCommand
	systemUpgradeTestCommand = func() *exec.Cmd { return exec.Command("sh", "-c", script) }
	t.Cleanup(func() { systemUpgradeTestCommand = prev })
}

// Under go test the real package upgrade is refused.
func TestGetGatewayUpgradeCommand_RefusedUnderTest(t *testing.T) {
	prev := systemUpgradeTestCommand
	systemUpgradeTestCommand = nil
	defer func() { systemUpgradeTestCommand = prev }()
	if _, err := upgradeCommandToRun(GatewayPMAPT); err == nil {
		t.Fatal("real upgrade command returned under go test")
	}
}

// stdout and stderr arrive interleaved from two goroutines; every line must
// still be one intact JSON object, the last line without a trailing newline
// included, and the run ends with a complete record.
func TestHandleUpgrade_StreamsIntactLines(t *testing.T) {
	if detectGatewayPackageManager() == GatewayPMUnknown {
		t.Skip("no package manager on this host")
	}
	withUpgradeCommand(t, `for i in $(seq 1 200); do echo "out $i"; echo "err $i" >&2; done; printf 'tail-without-newline'`)
	h := &SystemUpdatesAPIHandler{}
	w := httptest.NewRecorder()
	h.HandleUpgrade(w, httptest.NewRequest(http.MethodPost, "/x", nil))

	events := streamEvents(t, w.Body.String())
	var lines int
	var sawTail bool
	last := events[len(events)-1]
	for _, ev := range events {
		if l, ok := ev["line"].(string); ok {
			lines++
			if l == "tail-without-newline" {
				sawTail = true
			}
		}
	}
	if lines < 400 {
		t.Fatalf("got %d output lines, want at least 400", lines)
	}
	if !sawTail {
		t.Error("last line without newline was lost")
	}
	if last["complete"] != true || last["success"] != true {
		t.Fatalf("last record %v, want complete success", last)
	}
}

// A second upgrade while one runs is refused instead of fighting for the
// dpkg lock.
func TestHandleUpgrade_AlreadyRunning_409(t *testing.T) {
	if !systemUpgradeRunning.TryLock() {
		t.Fatal("upgrade lock unexpectedly held")
	}
	defer systemUpgradeRunning.Unlock()
	w := httptest.NewRecorder()
	(&SystemUpdatesAPIHandler{}).HandleUpgrade(w, httptest.NewRequest(http.MethodPost, "/x", nil))
	if w.Code != http.StatusConflict {
		t.Fatalf("status %d, want 409", w.Code)
	}
}

// Past the timeout the page is told the upgrade goes on; the process is not
// killed, and the lock is held until it really ends.
func TestHandleUpgrade_TimeoutLeavesUpgradeRunning(t *testing.T) {
	if detectGatewayPackageManager() == GatewayPMUnknown {
		t.Skip("no package manager on this host")
	}
	withUpgradeCommand(t, `sleep 0.4; echo finished`)
	prev := systemUpgradeStreamTimeout
	systemUpgradeStreamTimeout = 50 * time.Millisecond
	defer func() { systemUpgradeStreamTimeout = prev }()

	w := httptest.NewRecorder()
	(&SystemUpdatesAPIHandler{}).HandleUpgrade(w, httptest.NewRequest(http.MethodPost, "/x", nil))
	events := streamEvents(t, w.Body.String())
	last := events[len(events)-1]
	if last["pending"] != true {
		t.Fatalf("last record %v, want pending", last)
	}
	if systemUpgradeRunning.TryLock() {
		systemUpgradeRunning.Unlock()
		t.Fatal("lock released while the upgrade still runs")
	}
	deadline := time.Now().Add(3 * time.Second)
	for !systemUpgradeRunning.TryLock() {
		if time.Now().After(deadline) {
			t.Fatal("lock never released after the upgrade ended")
		}
		time.Sleep(20 * time.Millisecond)
	}
	systemUpgradeRunning.Unlock()
}

// A closed tab detaches the stream without stopping the upgrade.
func TestHandleUpgrade_ClientGoneKeepsRunning(t *testing.T) {
	if detectGatewayPackageManager() == GatewayPMUnknown {
		t.Skip("no package manager on this host")
	}
	withUpgradeCommand(t, `sleep 0.3; echo finished`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w := httptest.NewRecorder()
	(&SystemUpdatesAPIHandler{}).HandleUpgrade(w, httptest.NewRequest(http.MethodPost, "/x", nil).WithContext(ctx))
	deadline := time.Now().Add(3 * time.Second)
	for !systemUpgradeRunning.TryLock() {
		if time.Now().After(deadline) {
			t.Fatal("lock never released")
		}
		time.Sleep(20 * time.Millisecond)
	}
	systemUpgradeRunning.Unlock()
}

func TestStreamLineWriter_SplitsAcrossWrites(t *testing.T) {
	w := httptest.NewRecorder()
	stream := &upgradeStream{w: w, flusher: w}
	lw := &streamLineWriter{stream: stream, classify: func(string) string { return "info" }}
	_, _ = lw.Write([]byte("hel"))
	_, _ = lw.Write([]byte("lo\nwor"))
	_, _ = lw.Write([]byte("ld\r\n"))
	lw.flush()
	events := streamEvents(t, w.Body.String())
	if len(events) != 2 || events[0]["line"] != "hello" || events[1]["line"] != "world" {
		t.Fatalf("got %v", events)
	}
}
