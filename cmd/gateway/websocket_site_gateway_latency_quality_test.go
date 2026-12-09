package main

import "testing"

func TestLatencyQualityChangeLogsTransitionsOnly(t *testing.T) {
	id := "agent-latency-test"
	t.Cleanup(func() { poorLatencyAgents.Delete(id) })
	steps := []struct {
		poor bool
		want string
	}{
		{false, ""},
		{true, "poor"},
		{true, ""},
		{true, ""},
		{false, "recovered"},
		{false, ""},
		{true, "poor"},
	}
	for i, s := range steps {
		if got := latencyQualityChange(id, s.poor); got != s.want {
			t.Fatalf("step %d (poor=%v): got %q, want %q", i, s.poor, got, s.want)
		}
	}
}
