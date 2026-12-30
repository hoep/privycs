package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// Reading the size of the log must not start a program, and a line Suricata is
// still writing must reach the gateway whole.
func TestSuricataReporterReadsOnlyCompleteLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "eve.json")
	first := `{"event_type":"alert","src_ip":"192.0.2.1","alert":{"severity":1}}` + "\n"
	second := `{"event_type":"alert","src_ip":"192.0.2.2","alert":{"severity":1}}` + "\n"
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name != "tail" {
			t.Errorf("unexpected command %s %v", name, args)
		}
		return exec.Command(name, args...)
	})
	r := uc7SuriRepNewReporter()
	r.eveLogPath = path

	write(first + second[:20])
	if err := r.tailEVELog(); err != nil {
		t.Fatal(err)
	}
	if len(r.alertBuffer) != 1 || r.lastPosition != int64(len(first)) {
		t.Fatalf("half a line: %d alerts, position %d, want 1 and %d", len(r.alertBuffer), r.lastPosition, len(first))
	}

	write(first + second)
	if err := r.tailEVELog(); err != nil {
		t.Fatal(err)
	}
	if len(r.alertBuffer) != 2 || r.lastPosition != int64(len(first+second)) {
		t.Fatalf("whole line: %d alerts, position %d", len(r.alertBuffer), r.lastPosition)
	}
}

func TestSuricataMonitorChecksTheServiceOncePerMinute(t *testing.T) {
	path := filepath.Join(t.TempDir(), "eve.json")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var started atomic.Int32
	uc2CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		started.Add(1)
		if name == "systemctl" {
			return uc2CrowdsecFakeCmd("active")
		}
		return uc2CrowdsecFakeCmd("")
	})
	r := uc7SuriRepNewReporter()
	r.eveLogPath = path
	r.stopChan = make(chan struct{})
	done := make(chan struct{})
	go func() { r.monitorEVELog(); close(done) }()
	time.Sleep(2500 * time.Millisecond)
	close(r.stopChan)
	<-done
	if n := started.Load(); n != 2 {
		t.Errorf("%d programs started in several rounds without news, want 2", n)
	}
}
