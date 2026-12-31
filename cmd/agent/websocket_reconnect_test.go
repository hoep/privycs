package main

import "testing"

// The messageHandler of the connection that is closed asks for a new one when it
// ends. That request used to close the new connection.
func TestReconnectForgetsRequestsAboutTheOldConnection(t *testing.T) {
	w := &WebSocketAgent{stopCh: make(chan bool), reconnectCh: make(chan bool, 1), config: &GatewayClientConfig{}}
	w.reconnectCh <- true // arrives during the pause

	if !w.reconnect(func() error {
		if len(w.reconnectCh) != 0 {
			t.Error("a request about the old connection is still waiting")
		}
		w.reconnectCh <- true // the new connection breaks at once
		return nil
	}) {
		t.Fatal("reconnect says the agent is stopping")
	}
	if len(w.reconnectCh) != 1 {
		t.Error("the request about the new connection got lost")
	}

	close(w.stopCh)
	if w.reconnect(func() error { t.Error("connected while stopping"); return nil }) {
		t.Error("reconnect does not say that the agent is stopping")
	}
}

func TestConnectKeepsAWorkingConnection(t *testing.T) {
	w := &WebSocketAgent{stopCh: make(chan bool), config: &GatewayClientConfig{GatewayURL: "://invalid"}, authenticated: true}
	if err := w.connect(); err != nil {
		t.Errorf("a second connect replaced the connection: %v", err)
	}
	w.authenticated = false
	if err := w.connect(); err == nil {
		t.Error("connect did nothing without a connection")
	}
}

func TestAdapterPassesOnTheLogin(t *testing.T) {
	w := &WebSocketAgent{}
	a := &WebSocketAgentAdapter{wsAgent: w}
	if a.LoggedIn() {
		t.Error("logged in without a login")
	}
	w.authenticated = true
	if !a.LoggedIn() {
		t.Error("login not passed on")
	}
}
