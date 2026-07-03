package main

// Coverage tests for cmd/gateway/shield_provider_link_integration.go
// (Phase P2 batch). Prefix: P2ShieProvLink
//
// All four covered functions are *Gateway methods that hit either the DB
// (via g.dbManager, backed here by an unconfigured sqlmock DB so every
// query errors deterministically) or an agent lookup (via g.GetAgentByID,
// backed by an empty in-memory agents map so the lookup always misses and
// SendCommandAndWait/agent-not-connected fires immediately -- no real
// WebSocket connection or goroutine involved, confirmed safe by the
// existing TestSendCommandAndWait_NoAgentReturnsClearError contract test).

import (
	"context"
	"strings"
	"testing"
)

func TestP2ShieProvLink_SelectInitialExit_WireGuardNoHealthyExitErrors(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	config := ShieldInterfaceConfig{
		ShieldInterfaceID:   1,
		ShieldInterfaceType: "wireguard",
		ShieldAgentID:       "shield-agent",
		ProviderInterfaceID: 10,
		ProviderVPNType:     "wireguard",
		RoutingPolicy:       "lowest_latency",
	}
	result, err := g.selectInitialExit(context.Background(), config)
	if err == nil {
		t.Fatal("expected an error: mocked DB has no rows configured")
	}
	if result != nil {
		t.Errorf("expected nil result on error, got %+v", result)
	}
	if !strings.Contains(err.Error(), "no healthy WireGuard exits found") {
		t.Errorf("unexpected error wording: %v", err)
	}
}

func TestP2ShieProvLink_SelectInitialExit_OpenVPNNoHealthyExitErrors(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	config := ShieldInterfaceConfig{
		ShieldInterfaceID:   1,
		ShieldInterfaceType: "openvpn",
		ShieldAgentID:       "shield-agent",
		ProviderInterfaceID: 10,
		ProviderVPNType:     "openvpn",
		RoutingPolicy:       "geo_nearest",
	}
	result, err := g.selectInitialExit(context.Background(), config)
	if err == nil {
		t.Fatal("expected an error: mocked DB has no rows configured")
	}
	if result != nil {
		t.Errorf("expected nil result on error, got %+v", result)
	}
	if !strings.Contains(err.Error(), "no healthy OpenVPN exits found") {
		t.Errorf("unexpected error wording: %v", err)
	}
}

func TestP2ShieProvLink_SelectInitialExit_RoundRobinPolicy(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	config := ShieldInterfaceConfig{
		ProviderInterfaceID: 10,
		ProviderVPNType:     "wireguard",
		RoutingPolicy:       "round_robin",
	}
	_, err := g.selectInitialExit(context.Background(), config)
	if err == nil {
		t.Fatal("expected an error: mocked DB has no rows configured")
	}
}

func TestP2ShieProvLink_AutoCreateShieldProviderLink_FailsFastOnExitSelection(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t), agents: map[string]*AgentConnection{}}
	config := ShieldInterfaceConfig{
		ShieldInterfaceID:   1,
		ShieldInterfaceType: "wireguard",
		ShieldInterfaceName: "shield0",
		ShieldAgentID:       "shield-agent",
		ShieldClientSubnet:  "10.100.113.0/24",
		ProviderInterfaceID: 10,
		ProviderVPNType:     "wireguard",
		RoutingPolicy:       "lowest_latency",
	}
	err := g.AutoCreateShieldProviderLink(context.Background(), config)
	if err == nil {
		t.Fatal("expected an error: exit selection fails against the mocked DB")
	}
	if !strings.Contains(err.Error(), "failed to select initial exit") {
		t.Errorf("expected wrapped 'failed to select initial exit' error, got: %v", err)
	}
}

func TestP2ShieProvLink_EnsureExitNamespaceActive_AgentNotConnectedErrors(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}}
	config := ShieldInterfaceConfig{ShieldAgentID: "shield-agent"}
	exit := &ExitSelectionResult{
		ExitID:       5,
		ExitName:     "exit-a",
		ExitProtocol: "wireguard",
		AgentID:      "provider-agent-not-connected",
	}
	err := g.ensureExitNamespaceActive(context.Background(), config, exit)
	if err == nil {
		t.Fatal("expected an error when the exit's agent is not connected")
	}
	if !strings.Contains(err.Error(), "not connected") {
		t.Errorf("expected 'not connected' wording, got: %v", err)
	}
}

func TestP2ShieProvLink_EnsureExitNamespaceActive_OpenVPNAgentNotConnectedErrors(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}}
	config := ShieldInterfaceConfig{ShieldAgentID: "shield-agent"}
	exit := &ExitSelectionResult{
		ExitID:       7,
		ExitName:     "exit-b",
		ExitProtocol: "openvpn",
		AgentID:      "provider-agent-not-connected",
	}
	err := g.ensureExitNamespaceActive(context.Background(), config, exit)
	if err == nil {
		t.Fatal("expected an error when the exit's agent is not connected")
	}
	if !strings.Contains(err.Error(), "not connected") {
		t.Errorf("expected 'not connected' wording, got: %v", err)
	}
}

func TestP2ShieProvLink_ActivateOpenVPNExitNamespace_AgentNotConnectedErrors(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}}
	exit := &ExitSelectionResult{
		ExitID:   9,
		ExitName: "exit-c",
		AgentID:  "provider-agent-not-connected",
	}
	err := g.activateOpenVPNExitNamespace(context.Background(), exit)
	if err == nil {
		t.Fatal("expected an error when the exit's agent is not connected")
	}
	if !strings.Contains(err.Error(), "not connected") {
		t.Errorf("expected 'not connected' wording, got: %v", err)
	}
}
