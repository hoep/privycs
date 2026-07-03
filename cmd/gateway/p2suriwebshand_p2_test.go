package main

import (
	"testing"
)

func TestP2SuriWebsHandNewSuricataRateLimiter(t *testing.T) {
	rl := NewSuricataRateLimiter()
	if rl == nil {
		t.Fatal("expected non-nil rate limiter")
	}
	if rl.agents == nil {
		t.Error("expected agents map to be initialized")
	}
}

func TestP2SuriWebsHandAllowMessage_NewAgentAllowed(t *testing.T) {
	rl := NewSuricataRateLimiter()
	if !rl.AllowMessage("agent-1") {
		t.Error("expected first message from new agent to be allowed")
	}
}

func TestP2SuriWebsHandAllowMessage_ExhaustsTokens(t *testing.T) {
	rl := NewSuricataRateLimiter()
	agentID := "agent-exhaust"

	allowedCount := 0
	for i := 0; i < 100; i++ {
		if rl.AllowMessage(agentID) {
			allowedCount++
		}
	}
	if allowedCount != 100 {
		t.Errorf("expected 100 allowed messages, got %d", allowedCount)
	}

	// The 101st message should be rate-limited.
	if rl.AllowMessage(agentID) {
		t.Error("expected 101st message to be rate-limited")
	}
}

func TestP2SuriWebsHandGetStats_UnknownAgent(t *testing.T) {
	rl := NewSuricataRateLimiter()
	tokens, msgs := rl.GetStats("never-seen-agent")
	if tokens != 100 || msgs != 0 {
		t.Errorf("expected (100, 0) for unknown agent, got (%d, %d)", tokens, msgs)
	}
}

func TestP2SuriWebsHandGetStats_AfterMessages(t *testing.T) {
	rl := NewSuricataRateLimiter()
	agentID := "agent-stats"

	rl.AllowMessage(agentID)
	rl.AllowMessage(agentID)
	rl.AllowMessage(agentID)

	tokens, msgs := rl.GetStats(agentID)
	if tokens != 97 {
		t.Errorf("expected 97 tokens remaining, got %d", tokens)
	}
	if msgs != 3 {
		t.Errorf("expected 3 messages received, got %d", msgs)
	}
}
