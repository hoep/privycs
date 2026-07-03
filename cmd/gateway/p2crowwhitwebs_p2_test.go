package main

import (
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

func TestP2CrowWhitWebsBroadcastWhitelistUpdateNilEntry(t *testing.T) {
	g := &Gateway{}
	// Zero-value Gateway has a nil browserClients map; broadcasting must not
	// panic when there are no connected frontend clients.
	g.broadcastWhitelistUpdate("agent-1", "created", nil)
}

func TestP2CrowWhitWebsBroadcastWhitelistUpdateWithEntry(t *testing.T) {
	g := &Gateway{}
	reason := "test reason"
	entry := &repository.WhitelistEntry{
		AgentID:      "agent-1",
		IPAddress:    "10.0.0.5",
		CIDRNotation: "10.0.0.5/32",
		Reason:       &reason,
	}
	g.broadcastWhitelistUpdate("agent-1", "updated", entry)
}

func TestP2CrowWhitWebsHandleWhitelistFileUpdateDBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"agent_id":    "agent-1",
			"entry_count": float64(1),
			"entries": []interface{}{
				map[string]interface{}{"cidr_notation": "10.0.0.5/32", "reason": "test"},
			},
		},
	}
	// mergeWhitelistFileEntries hits the mock DB (GetAllEntries fails), so the
	// handler logs the error and returns early without panicking.
	g.handleWhitelistFileUpdate(agent, msg)
}

func TestP2CrowWhitWebsParseWhitelistFileUpdateMessageValid(t *testing.T) {
	g := &Gateway{}
	data := map[string]interface{}{
		"agent_id":    "agent-42",
		"entry_count": float64(2),
		"entries": []interface{}{
			map[string]interface{}{"cidr_notation": "10.0.0.5/32", "reason": "manual entry"},
		},
	}
	parsed, err := g.parseWhitelistFileUpdateMessage(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.AgentID != "agent-42" {
		t.Errorf("AgentID: got %q want agent-42", parsed.AgentID)
	}
	if parsed.EntryCount != 2 {
		t.Errorf("EntryCount: got %d want 2", parsed.EntryCount)
	}
	if len(parsed.Entries) != 1 || parsed.Entries[0].CIDRNotation != "10.0.0.5/32" {
		t.Errorf("Entries not parsed correctly: %+v", parsed.Entries)
	}
}

func TestP2CrowWhitWebsParseWhitelistFileUpdateMessageUnmarshalable(t *testing.T) {
	g := &Gateway{}
	data := map[string]interface{}{
		"agent_id": func() {}, // not JSON-marshalable -> Marshal error
	}
	_, err := g.parseWhitelistFileUpdateMessage(data)
	if err == nil {
		t.Fatal("expected error for unmarshalable data")
	}
}

func TestP2CrowWhitWebsParseWhitelistFileUpdateMessageEmpty(t *testing.T) {
	g := &Gateway{}
	parsed, err := g.parseWhitelistFileUpdateMessage(map[string]interface{}{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.AgentID != "" {
		t.Errorf("expected empty AgentID, got %q", parsed.AgentID)
	}
}

func TestP2CrowWhitWebsDetermineWhitelistTypeEmpty(t *testing.T) {
	if got := determineWhitelistType(""); got != "cidr" {
		t.Errorf("empty string: got %q want cidr", got)
	}
}

func TestP2CrowWhitWebsDetermineWhitelistTypeIPv4Slash32(t *testing.T) {
	if got := determineWhitelistType("10.0.0.5/32"); got != "ip" {
		t.Errorf("/32: got %q want ip", got)
	}
}

func TestP2CrowWhitWebsDetermineWhitelistTypeIPv6Slash128(t *testing.T) {
	if got := determineWhitelistType("2001:db8::1/128"); got != "ip" {
		t.Errorf("/128: got %q want ip", got)
	}
}

func TestP2CrowWhitWebsDetermineWhitelistTypeNoSlash(t *testing.T) {
	if got := determineWhitelistType("10.0.0.5"); got != "ip" {
		t.Errorf("no slash: got %q want ip", got)
	}
}

func TestP2CrowWhitWebsDetermineWhitelistTypeCIDR(t *testing.T) {
	if got := determineWhitelistType("10.0.0.0/24"); got != "cidr" {
		t.Errorf("/24: got %q want cidr", got)
	}
}
