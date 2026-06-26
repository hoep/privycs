package main

// Coverage tests for rollback_handlers.go. These handlers operate on in-memory
// ConfigSnapshot structs; sendRollbackCommand currently only logs (no DB, no OS
// command, no network), so they are safe to drive directly. All names are
// prefixed rbCov to avoid collisions with existing test helpers.

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

// rbCovManager returns a RollbackManager with a nil DB (the handlers under test
// do not touch it).
func rbCovManager() *RollbackManager {
	return &RollbackManager{
		db:        nil,
		snapshots: make(map[uuid.UUID]*ConfigSnapshot),
	}
}

// rbCovSnapshot builds a ConfigSnapshot of the given type with the supplied
// config_before map.
func rbCovSnapshot(t SnapshotType, configBefore map[string]interface{}) *ConfigSnapshot {
	return &ConfigSnapshot{
		ID:           uuid.New(),
		CommandID:    uuid.New(),
		AgentID:      "agent-1",
		SnapshotType: t,
		ResourceID:   "res-1",
		ConfigBefore: configBefore,
	}
}

// --- getRollbackHandler ------------------------------------------------------

func TestRbCovGetRollbackHandler_KnownTypes(t *testing.T) {
	rm := rbCovManager()
	for _, st := range []SnapshotType{
		SnapshotTypeInterface, SnapshotTypePeer, SnapshotTypeFirewall, SnapshotTypeSystem,
	} {
		if h := rm.getRollbackHandler(st); h == nil {
			t.Errorf("expected a handler for %s, got nil", st)
		}
	}
}

func TestRbCovGetRollbackHandler_UnknownType(t *testing.T) {
	rm := rbCovManager()
	if h := rm.getRollbackHandler(SnapshotType("nope")); h != nil {
		t.Errorf("expected nil handler for unknown type, got non-nil")
	}
}

// --- handleInterfaceRollback -------------------------------------------------

func TestRbCovHandleInterfaceRollback_Delete(t *testing.T) {
	rm := rbCovManager()
	snap := rbCovSnapshot(SnapshotTypeInterface, map[string]interface{}{})
	if err := rm.handleInterfaceRollback(context.Background(), snap); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRbCovHandleInterfaceRollback_Restore(t *testing.T) {
	rm := rbCovManager()
	snap := rbCovSnapshot(SnapshotTypeInterface, map[string]interface{}{"name": "wg0"})
	if err := rm.handleInterfaceRollback(context.Background(), snap); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// --- determineInterfaceRollbackAction ----------------------------------------

func TestRbCovDetermineInterfaceRollbackAction(t *testing.T) {
	rm := rbCovManager()

	act, err := rm.determineInterfaceRollbackAction(map[string]interface{}{})
	if err != nil || act != "delete" {
		t.Fatalf("empty config: want delete/nil, got %q/%v", act, err)
	}

	act, err = rm.determineInterfaceRollbackAction(map[string]interface{}{"name": "wg0"})
	if err != nil || act != "restore" {
		t.Fatalf("named config: want restore/nil, got %q/%v", act, err)
	}

	// config present without a "name" key -> still restore.
	act, err = rm.determineInterfaceRollbackAction(map[string]interface{}{"port": 51820})
	if err != nil || act != "restore" {
		t.Fatalf("unnamed config: want restore/nil, got %q/%v", act, err)
	}
}

// --- createInterfaceRollbackCommand ------------------------------------------

func TestRbCovCreateInterfaceRollbackCommand(t *testing.T) {
	rm := rbCovManager()
	cfg := map[string]interface{}{"name": "wg0"}

	cmd := rm.createInterfaceRollbackCommand("a", "r", "restore", cfg)
	if cmd["type"] != "rollback_interface" || cmd["action"] != "restore" {
		t.Fatalf("unexpected command header: %+v", cmd)
	}
	if _, ok := cmd["config"]; !ok {
		t.Errorf("restore command must carry config")
	}

	cmd = rm.createInterfaceRollbackCommand("a", "r", "delete", cfg)
	if _, ok := cmd["config"]; ok {
		t.Errorf("delete command must not carry config")
	}
}

// --- handlePeerRollback ------------------------------------------------------

func TestRbCovHandlePeerRollback_Remove(t *testing.T) {
	rm := rbCovManager()
	snap := rbCovSnapshot(SnapshotTypePeer, map[string]interface{}{})
	if err := rm.handlePeerRollback(context.Background(), snap); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRbCovHandlePeerRollback_Restore(t *testing.T) {
	rm := rbCovManager()
	snap := rbCovSnapshot(SnapshotTypePeer, map[string]interface{}{"public_key": "abc"})
	if err := rm.handlePeerRollback(context.Background(), snap); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// --- determinePeerRollbackAction ---------------------------------------------

func TestRbCovDeterminePeerRollbackAction(t *testing.T) {
	rm := rbCovManager()

	act, err := rm.determinePeerRollbackAction(map[string]interface{}{})
	if err != nil || act != "remove" {
		t.Fatalf("empty: want remove/nil, got %q/%v", act, err)
	}
	act, err = rm.determinePeerRollbackAction(map[string]interface{}{"public_key": "abc"})
	if err != nil || act != "restore" {
		t.Fatalf("populated: want restore/nil, got %q/%v", act, err)
	}
}

// --- createPeerRollbackCommand -----------------------------------------------

func TestRbCovCreatePeerRollbackCommand(t *testing.T) {
	rm := rbCovManager()

	cmd := rm.createPeerRollbackCommand("a", "r", "restore", map[string]interface{}{"public_key": "abc"})
	if cmd["type"] != "rollback_peer" {
		t.Fatalf("unexpected type: %+v", cmd)
	}
	if _, ok := cmd["config"]; !ok {
		t.Errorf("restore command must carry config")
	}

	cmd = rm.createPeerRollbackCommand("a", "r", "remove", map[string]interface{}{})
	if _, ok := cmd["config"]; ok {
		t.Errorf("remove command must not carry config")
	}
}

// --- handleFirewallRollback --------------------------------------------------

func TestRbCovHandleFirewallRollback_Delete(t *testing.T) {
	rm := rbCovManager()
	snap := rbCovSnapshot(SnapshotTypeFirewall, map[string]interface{}{})
	if err := rm.handleFirewallRollback(context.Background(), snap); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRbCovHandleFirewallRollback_Restore(t *testing.T) {
	rm := rbCovManager()
	snap := rbCovSnapshot(SnapshotTypeFirewall, map[string]interface{}{"chain": "INPUT"})
	if err := rm.handleFirewallRollback(context.Background(), snap); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// --- determineFirewallRollbackAction -----------------------------------------

func TestRbCovDetermineFirewallRollbackAction(t *testing.T) {
	rm := rbCovManager()

	act, err := rm.determineFirewallRollbackAction(map[string]interface{}{})
	if err != nil || act != "delete" {
		t.Fatalf("empty: want delete/nil, got %q/%v", act, err)
	}
	act, err = rm.determineFirewallRollbackAction(map[string]interface{}{"chain": "INPUT"})
	if err != nil || act != "restore" {
		t.Fatalf("populated: want restore/nil, got %q/%v", act, err)
	}
}

// --- createFirewallRollbackCommand -------------------------------------------

func TestRbCovCreateFirewallRollbackCommand(t *testing.T) {
	rm := rbCovManager()

	cmd := rm.createFirewallRollbackCommand("a", "r", "restore", map[string]interface{}{"chain": "INPUT"})
	if cmd["type"] != "rollback_firewall" {
		t.Fatalf("unexpected type: %+v", cmd)
	}
	if _, ok := cmd["config"]; !ok {
		t.Errorf("restore command must carry config")
	}

	cmd = rm.createFirewallRollbackCommand("a", "r", "delete", map[string]interface{}{})
	if _, ok := cmd["config"]; ok {
		t.Errorf("delete command must not carry config")
	}
}

// --- handleSystemRollback & createSystemRollbackCommand ----------------------

func TestRbCovHandleSystemRollback(t *testing.T) {
	rm := rbCovManager()
	snap := rbCovSnapshot(SnapshotTypeSystem, map[string]interface{}{"sysctl": "net.ipv4.ip_forward=1"})
	if err := rm.handleSystemRollback(context.Background(), snap); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRbCovCreateSystemRollbackCommand(t *testing.T) {
	rm := rbCovManager()
	cfg := map[string]interface{}{"sysctl": "x"}
	cmd := rm.createSystemRollbackCommand("a", "r", cfg)
	if cmd["type"] != "rollback_system" || cmd["agent_id"] != "a" || cmd["resource_id"] != "r" {
		t.Fatalf("unexpected command: %+v", cmd)
	}
	if _, ok := cmd["config"]; !ok {
		t.Errorf("system command must always carry config")
	}
}

// --- sendRollbackCommand & ValidateRollbackSuccess ---------------------------

func TestRbCovSendRollbackCommand(t *testing.T) {
	rm := rbCovManager()
	snap := rbCovSnapshot(SnapshotTypeSystem, map[string]interface{}{})
	if err := rm.sendRollbackCommand(context.Background(), snap, map[string]interface{}{"type": "x"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRbCovValidateRollbackSuccess(t *testing.T) {
	rm := rbCovManager()
	snap := rbCovSnapshot(SnapshotTypeSystem, map[string]interface{}{})
	if err := rm.ValidateRollbackSuccess(context.Background(), snap); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
