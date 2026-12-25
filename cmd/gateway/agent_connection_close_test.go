package main

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// An agent reconnects right after its enrollment while the gateway still sends it
// the configuration. That used to end the gateway: send on closed channel.
func TestAgentConnectionSendWhileClosing(t *testing.T) {
	for i := 0; i < 50; i++ {
		agent := NewAgentConnection(nil, "192.0.2.1:1")
		var wg sync.WaitGroup
		for j := 0; j < 4; j++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for k := 0; k < 20; k++ {
					_ = agent.TrySendCommand(GatewayMessage{Type: "x"})
				}
			}()
		}
		agent.Close()
		wg.Wait()
	}
}

func TestAgentConnectionClosedIsReported(t *testing.T) {
	agent := NewAgentConnection(nil, "192.0.2.1:1")
	writer := make(chan struct{})
	go func() {
		(&Gateway{}).sendCommandsToAgent(agent)
		close(writer)
	}()
	agent.Close()
	agent.Close()
	if err := agent.TrySendCommand(GatewayMessage{}); !errors.Is(err, ErrConnectionClosed) {
		t.Errorf("TrySendCommand = %v", err)
	}
	if err := agent.SendCommand(GatewayMessage{}); !errors.Is(err, ErrConnectionClosed) {
		t.Errorf("SendCommand = %v", err)
	}
	select {
	case <-writer:
	case <-time.After(5 * time.Second):
		t.Error("the command writer does not end with the connection")
	}

	full := &AgentConnection{commandChannel: make(chan GatewayMessage)}
	if err := full.TrySendCommand(GatewayMessage{}); !errors.Is(err, ErrCommandQueueFull) {
		t.Errorf("full queue: %v", err)
	}
}

// The heartbeat monitor used to run on for minutes and then report a timeout of a
// connection that was closed long ago.
func TestMonitorAgentHeartbeatEndsWithTheConnection(t *testing.T) {
	g := &Gateway{config: &GatewayConfig{HeartbeatInterval: time.Hour}}
	agent := NewAgentConnection(nil, "192.0.2.1:1")
	ended := make(chan struct{})
	go func() {
		g.monitorAgentHeartbeat(agent)
		close(ended)
	}()
	agent.Close()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the monitor is still running")
	}
}
