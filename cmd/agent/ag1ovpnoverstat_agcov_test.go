package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Tests for cmd/agent/ovpn_overlay_state.go

func AG1OvpnOverStat_newState() *OvpnOverlayState {
	return &OvpnOverlayState{
		Exits:          make(map[string]*OvpnOverlayExitEntry),
		AgentID:        "agent-1",
		configSyncDone: make(chan struct{}),
	}
}

func TestAG1OvpnOverStatGetAutostartExits(t *testing.T) {
	t.Parallel()
	s := AG1OvpnOverStat_newState()
	s.Exits["exit-a"] = &OvpnOverlayExitEntry{ExitName: "exit-a", Autostart: true}
	s.Exits["exit-b"] = &OvpnOverlayExitEntry{ExitName: "exit-b", Autostart: false}
	s.Exits["exit-c"] = &OvpnOverlayExitEntry{ExitName: "exit-c", Autostart: true}

	result := s.GetAutostartExits()
	if len(result) != 2 {
		t.Fatalf("expected 2 autostart exits, got %d", len(result))
	}
	for _, e := range result {
		if !e.Autostart {
			t.Errorf("non-autostart entry returned: %s", e.ExitName)
		}
	}
}

func TestAG1OvpnOverStatGetAutostartExitsEmpty(t *testing.T) {
	t.Parallel()
	s := AG1OvpnOverStat_newState()
	result := s.GetAutostartExits()
	if len(result) != 0 {
		t.Fatalf("expected 0 exits from empty state, got %d", len(result))
	}
}

func TestAG1OvpnOverStatGetExitsByProvider(t *testing.T) {
	t.Parallel()
	s := AG1OvpnOverStat_newState()
	s.Exits["exit-a"] = &OvpnOverlayExitEntry{ExitName: "exit-a", ProviderID: 1}
	s.Exits["exit-b"] = &OvpnOverlayExitEntry{ExitName: "exit-b", ProviderID: 2}
	s.Exits["exit-c"] = &OvpnOverlayExitEntry{ExitName: "exit-c", ProviderID: 1}

	result := s.GetExitsByProvider(1)
	if len(result) != 2 {
		t.Fatalf("expected 2 exits for provider 1, got %d", len(result))
	}

	none := s.GetExitsByProvider(99)
	if len(none) != 0 {
		t.Fatalf("expected 0 exits for unknown provider, got %d", len(none))
	}
}

func TestAG1OvpnOverStatToSyncMessage(t *testing.T) {
	t.Parallel()
	s := AG1OvpnOverStat_newState()
	s.Exits["exit-a"] = &OvpnOverlayExitEntry{
		ExitName:   "exit-a",
		ExitID:     5,
		ProviderID: 1,
		Autostart:  true,
		Status:     "",
	}

	msg := s.ToSyncMessage()
	if msg["agent_id"] != "agent-1" {
		t.Errorf("expected agent_id 'agent-1', got %v", msg["agent_id"])
	}
	exits, ok := msg["exits"].([]map[string]interface{})
	if !ok {
		t.Fatalf("expected exits to be []map[string]interface{}, got %T", msg["exits"])
	}
	if len(exits) != 1 {
		t.Fatalf("expected 1 exit entry, got %d", len(exits))
	}
	entry := exits[0]
	if entry["exit_name"] != "exit-a" {
		t.Errorf("expected exit_name 'exit-a', got %v", entry["exit_name"])
	}
	// With namespace not running, status falls back to "inactive"
	if entry["status"] != "inactive" {
		t.Errorf("expected fallback status 'inactive', got %v", entry["status"])
	}
}

func TestAG1OvpnOverStatToSyncMessageEmpty(t *testing.T) {
	t.Parallel()
	s := AG1OvpnOverStat_newState()
	msg := s.ToSyncMessage()
	exits, ok := msg["exits"].([]map[string]interface{})
	if !ok {
		t.Fatalf("expected exits slice, got %T", msg["exits"])
	}
	if len(exits) != 0 {
		t.Fatalf("expected 0 exits, got %d", len(exits))
	}
}

func TestAG1OvpnOverStatGetOvpnOverlayNamespaceDir(t *testing.T) {
	t.Parallel()
	dir := GetOvpnOverlayNamespaceDir("myexit")
	if !strings.Contains(dir, "ns-myexit") {
		t.Errorf("expected dir to contain 'ns-myexit', got %s", dir)
	}
	if !strings.HasPrefix(dir, "/etc/netns") {
		t.Errorf("expected dir to start with /etc/netns, got %s", dir)
	}
}

func TestAG1OvpnOverStatCleanupOvpnOverlayNamespaceWithIPTablesSuccess(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	err := CleanupOvpnOverlayNamespaceWithIPTables("exit-clean", 7)
	if err != nil {
		t.Fatalf("expected nil error on cleanup success path, got %v", err)
	}
}

func TestAG1OvpnOverStatCleanupOvpnOverlayNamespaceWithIPTablesCommandFailure(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	// Cleanup swallows individual command failures and always returns nil.
	err := CleanupOvpnOverlayNamespaceWithIPTables("exit-fail", 8)
	if err != nil {
		t.Fatalf("expected nil error even when underlying commands fail, got %v", err)
	}
}

func TestAG1OvpnOverStatVerifyOvpnOverlayConnectionNamespaceMissing(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// "ip netns list" returns empty output -> IsOvpnOverlayNamespaceRunning is false
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	ok, err := VerifyOvpnOverlayConnection("exit-missing")
	if ok {
		t.Errorf("expected ok=false when namespace missing")
	}
	if err == nil {
		t.Errorf("expected error when namespace missing")
	}
}
