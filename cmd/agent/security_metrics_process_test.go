package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestAverageCPUPercent(t *testing.T) {
	for _, c := range []struct{ cpu, uptime, want float64 }{
		{148, 4320, 148.0 / 4320 * 100},
		{5, 0.01, 0}, // just started: no meaningful average
		{5, 0, 0},
		{5, -3, 0},
	} {
		if got := averageCPUPercent(c.cpu, c.uptime); got != c.want {
			t.Errorf("averageCPUPercent(%v, %v) = %v, want %v", c.cpu, c.uptime, got, c.want)
		}
	}
}

// Suricata's running process is named "Suricata-Main". Looking for "suricata"
// alone found nothing and stored 0 percent on every site.
func TestSuricataPIDLooksForTheRunningProcessName(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	var got string
	execCommand = func(name string, args ...string) *exec.Cmd {
		got = name + " " + strings.Join(args, " ")
		return exec.Command("printf", "4711")
	}
	if pid := (&SecurityMetricsCollector{}).getSuricataPID(); pid != 4711 {
		t.Fatalf("pid %d", pid)
	}
	if !strings.Contains(got, "Suricata-Main") || !strings.Contains(got, "-o") {
		t.Fatalf("pgrep call %q must match Suricata-Main and pick the oldest process", got)
	}
}
