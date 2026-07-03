package main

import (
	"testing"

	"github.com/google/uuid"
)

// p2WebsCommHandAgent builds a minimal AgentConnection sufficient to drive
// the command-ack/start/complete handlers up to (but not past) their first
// commandTracker call.
func p2WebsCommHandAgent() *AgentConnection {
	return &AgentConnection{ID: "agent-p2-test"}
}

func TestP2WebsCommHandAcknowledgmentMissingCommandID(t *testing.T) {
	g := &Gateway{}
	agent := p2WebsCommHandAgent()
	msg := GatewayMessage{Data: map[string]interface{}{}}
	// Missing command_id: function must return early without touching
	// g.commandTracker (nil) and without panicking.
	g.handleCommandAcknowledgment(agent, msg)
}

func TestP2WebsCommHandAcknowledgmentInvalidUUID(t *testing.T) {
	g := &Gateway{}
	agent := p2WebsCommHandAgent()
	msg := GatewayMessage{Data: map[string]interface{}{"command_id": "not-a-uuid"}}
	g.handleCommandAcknowledgment(agent, msg)
}

func TestP2WebsCommHandStartMissingCommandID(t *testing.T) {
	g := &Gateway{}
	agent := p2WebsCommHandAgent()
	msg := GatewayMessage{Data: map[string]interface{}{}}
	g.handleCommandStart(agent, msg)
}

func TestP2WebsCommHandStartInvalidUUID(t *testing.T) {
	g := &Gateway{}
	agent := p2WebsCommHandAgent()
	msg := GatewayMessage{Data: map[string]interface{}{"command_id": "bad-uuid"}}
	g.handleCommandStart(agent, msg)
}

func TestP2WebsCommHandCompleteMissingCommandID(t *testing.T) {
	g := &Gateway{}
	agent := p2WebsCommHandAgent()
	msg := GatewayMessage{Data: map[string]interface{}{}}
	g.handleCommandComplete(agent, msg)
}

func TestP2WebsCommHandCompleteInvalidUUID(t *testing.T) {
	g := &Gateway{}
	agent := p2WebsCommHandAgent()
	msg := GatewayMessage{Data: map[string]interface{}{"command_id": "invalid"}}
	g.handleCommandComplete(agent, msg)
}

func TestP2WebsCommHandBroadcastCompletionSuccess(t *testing.T) {
	g := &Gateway{}
	id := uuid.New()
	// Should only marshal + log; must not panic with a zero-value Gateway.
	g.broadcastCommandCompletion(id, true, "", map[string]interface{}{"foo": "bar"})
}

func TestP2WebsCommHandBroadcastCompletionFailure(t *testing.T) {
	g := &Gateway{}
	id := uuid.New()
	g.broadcastCommandCompletion(id, false, "something failed", nil)
}
