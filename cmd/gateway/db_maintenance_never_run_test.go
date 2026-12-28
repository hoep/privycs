package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// Without a run there is no date; the zero time showed up as "739977d ago".
func TestScheduledMaintenanceConfigOmitsMissingRuns(t *testing.T) {
	out, err := json.Marshal(ScheduledMaintenanceConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "last_run\"") || strings.Contains(string(out), "next_run\"") {
		t.Errorf("zero dates in the answer: %s", out)
	}
}
