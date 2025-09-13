package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewGateway(t *testing.T) {
	config := &GatewayConfig{
		Host:               "localhost",
		Port:               8443,
		DatabaseURL:        "postgres://test:test@localhost:5432/test?sslmode=disable",
		HeartbeatInterval:  30 * time.Second,
		MetricsWriteBuffer: 5,
	}

	// Skip if database not available
	t.Skip("Database required for this test")

	gateway, err := NewGateway(config)
	require.NoError(t, err)
	assert.NotNil(t, gateway)
	assert.NotNil(t, gateway.dbManager)
	assert.NotNil(t, gateway.agents)
	assert.Equal(t, config, gateway.config)
}

func TestRegisterUnregisterAgent(t *testing.T) {
	gateway := &Gateway{
		agents: make(map[string]*AgentConnection),
	}

	agent := &AgentConnection{
		ID:       "test-agent-001",
		Location: "test-location",
	}

	// Test registration
	gateway.RegisterAgent(agent)
	assert.Len(t, gateway.agents, 1)
	assert.Equal(t, agent, gateway.agents["test-agent-001"])

	// Test unregistration
	gateway.UnregisterAgent("test-agent-001")
	assert.Len(t, gateway.agents, 0)
}

func TestSendCommandToAgent(t *testing.T) {
	gateway := &Gateway{
		agents: make(map[string]*AgentConnection),
	}

	agent := &AgentConnection{
		ID:             "test-agent-001",
		commandChannel: make(chan GatewayMessage, 1),
	}

	gateway.RegisterAgent(agent)

	// Test successful command send
	command := map[string]interface{}{
		"action": "restart",
		"target": "service",
	}

	go func() {
		err := gateway.SendCommandToAgent("test-agent-001", command)
		assert.NoError(t, err)
	}()

	select {
	case msg := <-agent.commandChannel:
		assert.Equal(t, MessageTypeCommand, msg.Type)
		assert.Equal(t, command, msg.Data)
	case <-time.After(1 * time.Second):
		t.Fatal("Command not received")
	}

	// Test agent not found
	err := gateway.SendCommandToAgent("non-existent", command)
	assert.Equal(t, ErrAgentNotFound, err)
}

func TestGetConnectedAgents(t *testing.T) {
	gateway := &Gateway{
		agents: make(map[string]*AgentConnection),
	}

	// Add test agents
	agent1 := &AgentConnection{
		ID:            "agent-001",
		Location:      "location-1",
		ConnectedAt:   time.Now(),
		LastHeartbeat: time.Now(),
		Authenticated: true,
		RemoteAddr:    "192.168.1.100:5000",
	}

	agent2 := &AgentConnection{
		ID:            "agent-002",
		Location:      "location-2",
		ConnectedAt:   time.Now(),
		LastHeartbeat: time.Now(),
		Authenticated: false,
		RemoteAddr:    "192.168.1.101:5001",
	}

	gateway.RegisterAgent(agent1)
	gateway.RegisterAgent(agent2)

	agents := gateway.GetConnectedAgents()
	assert.Len(t, agents, 2)

	// Check agent data
	for _, agent := range agents {
		id := agent["id"].(string)
		if id == "agent-001" {
			assert.Equal(t, "location-1", agent["location"])
			assert.True(t, agent["authenticated"].(bool))
		} else if id == "agent-002" {
			assert.Equal(t, "location-2", agent["location"])
			assert.False(t, agent["authenticated"].(bool))
		}
	}
}

func TestGetDashboardStats(t *testing.T) {
	gateway := &Gateway{
		agents:    make(map[string]*AgentConnection),
		dbManager: &DatabaseManager{}, // Mock database manager
	}

	// Add test agents
	for i := 0; i < 3; i++ {
		agent := &AgentConnection{
			ID: fmt.Sprintf("agent-%03d", i),
		}
		gateway.RegisterAgent(agent)
	}

	stats := gateway.GetDashboardStats()
	assert.Equal(t, 3, stats["active_agents"])
	assert.Equal(t, 3, stats["total_servers"])
	assert.Equal(t, "operational", stats["gateway_status"])
}

func TestWebSocketUpgrade(t *testing.T) {
	gateway := &Gateway{
		agents: make(map[string]*AgentConnection),
		config: &GatewayConfig{
			HeartbeatInterval: 1 * time.Second,
		},
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}

	// Create test server
	server := httptest.NewServer(http.HandlerFunc(gateway.HandleWebSocket))
	defer server.Close()

	// Connect WebSocket client
	wsURL := "ws" + server.URL[4:] + "/ws/agent"
	ws, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	require.NoError(t, err)
	defer ws.Close()

	// Send auth message
	authMsg := GatewayMessage{
		Type: MessageTypeAuth,
		Data: map[string]interface{}{
			"agent_id": "test-agent",
			"location": "test-location",
			"token":    "test-token",
		},
	}

	err = ws.WriteJSON(authMsg)
	require.NoError(t, err)

	// Read auth response
	var response GatewayMessage
	err = ws.ReadJSON(&response)
	require.NoError(t, err)
	assert.Equal(t, MessageTypeAuth, response.Type)
}
