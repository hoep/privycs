package main

import (
	"testing"
	"time"
)

// TestP2ServHealScheNewServiceHealthSchedulerSetsFields verifies the
// constructor wires the gateway reference, interval, and a fresh stop
// channel.
func TestP2ServHealScheNewServiceHealthSchedulerSetsFields(t *testing.T) {
	gw := &Gateway{agents: map[string]*AgentConnection{}}
	interval := 45 * time.Second

	s := NewServiceHealthScheduler(gw, interval)

	if s.gateway != gw {
		t.Fatal("expected gateway reference to be stored")
	}
	if s.interval != interval {
		t.Fatalf("expected interval %v, got %v", interval, s.interval)
	}
	if s.stopCh == nil {
		t.Fatal("expected a non-nil stop channel")
	}
}

// TestP2ServHealScheTriggerAllNoAgentsIsNoop verifies triggerAll returns
// immediately without touching the gateway further when there are no
// connected agents.
func TestP2ServHealScheTriggerAllNoAgentsIsNoop(t *testing.T) {
	gw := &Gateway{agents: map[string]*AgentConnection{}}
	s := NewServiceHealthScheduler(gw, time.Minute)

	s.triggerAll()
}

// TestP2ServHealScheStartThenStop exercises the Start/Stop lifecycle: Start
// launches the background loop, and an immediate Stop signals it to exit
// via the stopCh select branch before the first tick would ever fire.
func TestP2ServHealScheStartThenStop(t *testing.T) {
	gw := &Gateway{agents: map[string]*AgentConnection{}}
	s := NewServiceHealthScheduler(gw, time.Hour)

	s.Start()
	s.Stop()
}
