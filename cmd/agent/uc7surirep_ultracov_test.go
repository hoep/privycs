package main

import (
	"os/exec"
	"testing"
)

// ============================================================================
// UC7 SURICATA REPORTER — coverage lift for cmd/agent/suricata_reporter.go
// ============================================================================
// All top-level identifiers are prefixed "Uc7SuriRep" to avoid clashing with
// the many existing *_ultracov_test.go helpers in this package. These tests
// exercise the pure/parsing paths directly and the exec-backed paths by
// swapping the package-level execCommand seam. No goroutine/ticker is started
// (no .Start()), so the suite stays race-clean.

// uc7SuriRepNewReporter builds a reporter with a minimal, non-authenticated
// agent. SendMessage returns an error for an unauthenticated agent, which the
// production code logs and swallows — safe for tests, no live socket needed.
func uc7SuriRepNewReporter() *SuricataReporter {
	agent := &WebSocketAgent{
		config: &GatewayClientConfig{AgentID: "uc7-suri-agent"},
	}
	return &SuricataReporter{
		agent:       agent,
		eveLogPath:  "/tmp/uc7-suri-eve.json",
		stopChan:    make(chan struct{}),
		alertBuffer: make([]map[string]interface{}, 0, defaultAlertBatchSize),
	}
}

// uc7SuriRepFullAlertEntry returns a fully-populated EVE alert entry.
func uc7SuriRepFullAlertEntry() map[string]interface{} {
	return map[string]interface{}{
		"event_type": "alert",
		"timestamp":  "2026-07-03T10:20:30.123456789+00:00",
		"flow_id":    float64(123456789),
		"in_iface":   "eth0",
		"src_ip":     "10.0.0.5",
		"src_port":   float64(44444),
		"dest_ip":    "10.0.0.6",
		"dest_port":  float64(80),
		"proto":      "TCP",
		"alert": map[string]interface{}{
			"signature":    "ET SCAN Potential SSH Scan",
			"signature_id": float64(2001219),
			"gid":          float64(1),
			"rev":          float64(11),
			"category":     "Attempted Information Leak",
			"severity":     float64(2), // -> high
			"action":       "allowed",
		},
		"http": map[string]interface{}{
			"hostname":        "example.com",
			"url":             "/index.html",
			"http_method":     "GET",
			"http_user_agent": "curl/8.0",
			"status":          float64(200),
		},
		"payload_printable": "GET / HTTP/1.1",
		"metadata": map[string]interface{}{
			"flowbits": []interface{}{"a", "b"},
		},
	}
}

// ---------------------------------------------------------------------------
// NewSuricataReporter constructor
// ---------------------------------------------------------------------------

func TestUc7SuriRepNewSuricataReporter(t *testing.T) {
	agent := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "uc7-ctor"}}
	r := NewSuricataReporter(agent)
	if r == nil {
		t.Fatal("NewSuricataReporter returned nil")
	}
	if r.agent != agent {
		t.Error("agent not wired")
	}
	if r.eveLogPath == "" {
		t.Error("eveLogPath must be set (default or env)")
	}
	if r.alertBuffer == nil {
		t.Error("alertBuffer must be initialized")
	}
	if r.stopChan == nil {
		t.Error("stopChan must be initialized")
	}
}

// ---------------------------------------------------------------------------
// convertToSuricataAlert — full + minimal entries
// ---------------------------------------------------------------------------

func TestUc7SuriRepConvertFullAlert(t *testing.T) {
	r := uc7SuriRepNewReporter()
	out := r.convertToSuricataAlert(uc7SuriRepFullAlertEntry())

	if id, _ := out["alert_id"].(string); len(id) < len("suricata-") || id[:9] != "suricata-" {
		t.Errorf("alert_id prefix wrong: %v", out["alert_id"])
	}
	if out["agent_id"] != "uc7-suri-agent" {
		t.Errorf("agent_id = %v", out["agent_id"])
	}
	if out["event_type"] != "alert" {
		t.Errorf("event_type = %v", out["event_type"])
	}
	if out["src_ip"] != "10.0.0.5" || out["dest_ip"] != "10.0.0.6" {
		t.Errorf("src/dest ip wrong: %v / %v", out["src_ip"], out["dest_ip"])
	}
	if out["src_port"] != 44444 || out["dest_port"] != 80 {
		t.Errorf("ports wrong: %v / %v", out["src_port"], out["dest_port"])
	}
	if out["flow_id"] != int64(123456789) {
		t.Errorf("flow_id = %v", out["flow_id"])
	}
	if out["signature"] != "ET SCAN Potential SSH Scan" {
		t.Errorf("signature = %v", out["signature"])
	}
	if out["signature_id"] != 2001219 {
		t.Errorf("signature_id = %v", out["signature_id"])
	}
	if out["severity"] != "high" {
		t.Errorf("severity = %v, want high", out["severity"])
	}
	if out["action"] != "allowed" {
		t.Errorf("action = %v", out["action"])
	}
	httpObj, ok := out["http"].(map[string]interface{})
	if !ok {
		t.Fatalf("http not converted: %v", out["http"])
	}
	if httpObj["hostname"] != "example.com" || httpObj["status"] != 200 {
		t.Errorf("http fields wrong: %v", httpObj)
	}
	if out["payload_printable"] != "GET / HTTP/1.1" {
		t.Errorf("payload = %v", out["payload_printable"])
	}
	if _, ok := out["metadata"].(map[string]interface{}); !ok {
		t.Errorf("metadata not carried: %v", out["metadata"])
	}
}

func TestUc7SuriRepConvertMinimalAlert(t *testing.T) {
	r := uc7SuriRepNewReporter()
	// No alert object, no http, no payload, no metadata, no timestamp.
	entry := map[string]interface{}{
		"event_type": "alert",
		"src_ip":     "1.2.3.4",
	}
	out := r.convertToSuricataAlert(entry)
	if out["src_ip"] != "1.2.3.4" {
		t.Errorf("src_ip = %v", out["src_ip"])
	}
	// signature only set when the nested alert object exists.
	if _, present := out["signature"]; present {
		t.Errorf("signature should be absent for minimal entry, got %v", out["signature"])
	}
	if _, present := out["http"]; present {
		t.Errorf("http should be absent for minimal entry")
	}
	if _, present := out["payload_printable"]; present {
		t.Errorf("payload should be absent for minimal entry")
	}
	// alert_id still generated (uses now-timestamp + flow_id 0).
	if id, _ := out["alert_id"].(string); id == "" {
		t.Error("alert_id must still be generated")
	}
}

// ---------------------------------------------------------------------------
// processEVEEntry / processParsedEntry
// ---------------------------------------------------------------------------

func TestUc7SuriRepProcessParsedEntry(t *testing.T) {
	r := uc7SuriRepNewReporter()

	// alert -> buffered
	r.processParsedEntry(uc7SuriRepFullAlertEntry())
	if len(r.alertBuffer) != 1 {
		t.Fatalf("expected 1 buffered alert, got %d", len(r.alertBuffer))
	}

	// stats -> handled, no buffering
	r.processParsedEntry(map[string]interface{}{"event_type": "stats"})
	if len(r.alertBuffer) != 1 {
		t.Errorf("stats must not buffer, got %d", len(r.alertBuffer))
	}

	// unknown event type -> ignored
	r.processParsedEntry(map[string]interface{}{"event_type": "flow"})
	if len(r.alertBuffer) != 1 {
		t.Errorf("flow must be ignored, got %d", len(r.alertBuffer))
	}

	// missing event_type -> ignored, no panic
	r.processParsedEntry(map[string]interface{}{"foo": "bar"})
	if len(r.alertBuffer) != 1 {
		t.Errorf("missing event_type must be ignored, got %d", len(r.alertBuffer))
	}
}

func TestUc7SuriRepProcessEVEEntryLines(t *testing.T) {
	r := uc7SuriRepNewReporter()

	// empty / whitespace only
	r.processEVEEntry("")
	r.processEVEEntry("   ")
	if len(r.alertBuffer) != 0 {
		t.Fatalf("empty lines must not buffer, got %d", len(r.alertBuffer))
	}

	// valid single alert JSON line
	r.processEVEEntry(`{"event_type":"alert","src_ip":"9.9.9.9","alert":{"severity":1}}`)
	if len(r.alertBuffer) != 1 {
		t.Fatalf("valid alert line should buffer, got %d", len(r.alertBuffer))
	}

	// two JSON objects concatenated on one line (decoder.More path)
	r.processEVEEntry(`{"event_type":"stats"}{"event_type":"alert","alert":{"severity":4}}`)
	if len(r.alertBuffer) != 2 {
		t.Errorf("concatenated objects: expected 2 buffered, got %d", len(r.alertBuffer))
	}

	// invalid JSON -> logged, no crash, no buffering
	before := len(r.alertBuffer)
	r.processEVEEntry(`{not valid json`)
	if len(r.alertBuffer) != before {
		t.Errorf("invalid JSON must not buffer")
	}

	// long invalid line to exercise the >100 char preview truncation branch
	long := "{"
	for i := 0; i < 200; i++ {
		long += "x"
	}
	r.processEVEEntry(long)
}

// ---------------------------------------------------------------------------
// handleAlertEvent — severity logging branches + batch flush
// ---------------------------------------------------------------------------

func TestUc7SuriRepHandleAlertEventSeverityBranches(t *testing.T) {
	r := uc7SuriRepNewReporter()

	// high severity -> Info branch
	r.handleAlertEvent(map[string]interface{}{
		"event_type": "alert",
		"src_ip":     "2.2.2.2",
		"alert":      map[string]interface{}{"severity": float64(2), "signature": "hi"},
	})
	// low severity -> Debug branch
	r.handleAlertEvent(map[string]interface{}{
		"event_type": "alert",
		"src_ip":     "3.3.3.3",
		"alert":      map[string]interface{}{"severity": float64(4), "signature": "lo"},
	})
	if len(r.alertBuffer) != 2 {
		t.Fatalf("expected 2 buffered, got %d", len(r.alertBuffer))
	}
}

func TestUc7SuriRepHandleAlertEventBatchFlush(t *testing.T) {
	r := uc7SuriRepNewReporter()
	// Append exactly defaultAlertBatchSize alerts; the last one triggers a
	// flush which clears the buffer (SendMessage errors on the unauthenticated
	// agent but is swallowed).
	for i := 0; i < defaultAlertBatchSize; i++ {
		r.handleAlertEvent(map[string]interface{}{
			"event_type": "alert",
			"alert":      map[string]interface{}{"severity": float64(3), "signature": "sig"},
		})
	}
	if len(r.alertBuffer) != 0 {
		t.Errorf("buffer should be flushed at batch size, got %d", len(r.alertBuffer))
	}
}

// ---------------------------------------------------------------------------
// flushAlertBuffer — empty and non-empty
// ---------------------------------------------------------------------------

func TestUc7SuriRepFlushAlertBuffer(t *testing.T) {
	r := uc7SuriRepNewReporter()

	// empty -> early return, no panic
	r.flushAlertBuffer()
	if len(r.alertBuffer) != 0 {
		t.Fatal("empty flush changed buffer")
	}

	// non-empty -> cleared after flush
	r.alertBuffer = append(r.alertBuffer, map[string]interface{}{"alert_id": "x"})
	r.alertBuffer = append(r.alertBuffer, map[string]interface{}{"alert_id": "y"})
	r.flushAlertBuffer()
	if len(r.alertBuffer) != 0 {
		t.Errorf("buffer not cleared after flush, got %d", len(r.alertBuffer))
	}
}

// handleStatsEvent is a documented no-op; call it for coverage.
func TestUc7SuriRepHandleStatsEvent(t *testing.T) {
	r := uc7SuriRepNewReporter()
	r.handleStatsEvent(map[string]interface{}{"event_type": "stats"})
	if len(r.alertBuffer) != 0 {
		t.Error("handleStatsEvent must not buffer")
	}
}

// ---------------------------------------------------------------------------
// reportStatus — exercised via execCommand swap (not-installed + installed)
// ---------------------------------------------------------------------------

func TestUc7SuriRepReportStatusNotInstalled(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// "which suricata" fails -> isSuricataInstalled() == false.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}
	r := uc7SuriRepNewReporter()
	r.reportStatus() // must not panic; sends (and swallows) the status message
}

func TestUc7SuriRepReportStatusInstalledNotRunning(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// Everything exits 0 with empty stdout: "which" succeeds (installed=true),
	// "systemctl is-active" prints nothing (!= "active" -> running=false),
	// "suricata -V" yields no version match -> "unknown". No metrics collected.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}
	r := uc7SuriRepNewReporter()
	r.reportStatus()
}

// ---------------------------------------------------------------------------
// tailEVELog — exercised via execCommand swap
// ---------------------------------------------------------------------------

func TestUc7SuriRepTailEVELogReadsNewData(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	tailOut := `{"event_type":"alert","src_ip":"5.5.5.5","alert":{"severity":1}}` + "\n" +
		`{"event_type":"stats"}` + "\n"

	execCommand = func(name string, args ...string) *exec.Cmd {
		switch name {
		case "stat":
			return exec.Command("printf", "%s", "500")
		case "tail":
			return exec.Command("printf", "%s", tailOut)
		default:
			return exec.Command("true")
		}
	}

	r := uc7SuriRepNewReporter()
	r.lastPosition = 0
	if err := r.tailEVELog(); err != nil {
		t.Fatalf("tailEVELog returned error: %v", err)
	}
	if len(r.alertBuffer) != 1 {
		t.Errorf("expected 1 alert buffered from tail, got %d", len(r.alertBuffer))
	}
	if r.lastPosition == 0 {
		t.Error("lastPosition should advance after reading data")
	}
}

func TestUc7SuriRepTailEVELogRotation(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		switch name {
		case "stat":
			return exec.Command("printf", "%s", "50")
		case "tail":
			return exec.Command("printf", "%s", `{"event_type":"alert","alert":{"severity":3}}`+"\n")
		default:
			return exec.Command("true")
		}
	}
	r := uc7SuriRepNewReporter()
	r.lastPosition = 1000 // larger than reported size -> rotation reset path
	if err := r.tailEVELog(); err != nil {
		t.Fatalf("tailEVELog rotation returned error: %v", err)
	}
}

func TestUc7SuriRepTailEVELogNoNewData(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "stat" {
			return exec.Command("printf", "%s", "200")
		}
		return exec.Command("true")
	}
	r := uc7SuriRepNewReporter()
	r.lastPosition = 200 // fileSize <= lastPosition -> early return
	if err := r.tailEVELog(); err != nil {
		t.Fatalf("tailEVELog no-new-data returned error: %v", err)
	}
	if len(r.alertBuffer) != 0 {
		t.Errorf("no new data must not buffer, got %d", len(r.alertBuffer))
	}
}

func TestUc7SuriRepTailEVELogStatError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false") // stat fails -> error branch
	}
	r := uc7SuriRepNewReporter()
	if err := r.tailEVELog(); err == nil {
		t.Error("expected error when stat fails")
	}
}

func TestUc7SuriRepTailEVELogParseSizeError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "stat" {
			return exec.Command("printf", "%s", "not-a-number")
		}
		return exec.Command("true")
	}
	r := uc7SuriRepNewReporter()
	if err := r.tailEVELog(); err == nil {
		t.Error("expected error when file size cannot be parsed")
	}
}

// ---------------------------------------------------------------------------
// Position persistence — load/save exercise (best-effort, no crash)
// ---------------------------------------------------------------------------

func TestUc7SuriRepPositionPersistence(t *testing.T) {
	r := uc7SuriRepNewReporter()
	// loadLastPosition reads a fixed system path; absent/unreadable -> 0.
	r.loadLastPosition()
	// saveLastPosition writes to a privileged dir; failure is logged and
	// swallowed. Either way it must not panic.
	r.saveLastPosition()
}
