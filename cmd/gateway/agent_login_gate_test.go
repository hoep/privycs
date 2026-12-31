package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestAcceptIncomingOnlyLoginsBeforeTheLogin(t *testing.T) {
	a := &AgentConnection{}
	for _, typ := range []string{MessageTypeHeartbeat, MessageTypeMetrics, "suricata_alert", "crowdsec_alert", ""} {
		if a.acceptIncoming(&GatewayMessage{Type: typ, AgentID: "site-a"}) {
			t.Errorf("message type %q accepted without a login", typ)
		}
	}
	for _, typ := range []string{MessageTypeAuth, "enroll_auth"} {
		if !a.acceptIncoming(&GatewayMessage{Type: typ}) {
			t.Errorf("login %q refused", typ)
		}
	}

	a.ID = "site-a"
	a.loggedIn.Store(true)
	msg := GatewayMessage{Type: "suricata_alert", AgentID: "site-b"}
	if !a.acceptIncoming(&msg) {
		t.Fatal("message refused after the login")
	}
	if msg.AgentID != "site-a" {
		t.Errorf("message of site-a kept the agent ID %q", msg.AgentID)
	}
}

// The gateway answers heartbeats, so an answer shows that the message was
// processed.
func TestUnauthenticatedConnectionGetsNoAnswerToAHeartbeat(t *testing.T) {
	for _, loggedIn := range []bool{false, true} {
		g := &Gateway{}
		upgrader := websocket.Upgrader{}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				t.Error(err)
				return
			}
			agent := NewAgentConnection(conn, r.RemoteAddr)
			if loggedIn {
				agent.ID = "site-a"
				agent.loggedIn.Store(true)
			}
			agent.messageQueue <- GatewayMessage{Type: MessageTypeHeartbeat, Timestamp: time.Now()}
			close(agent.messageQueue)
			g.processMessageQueue(agent)
			_ = conn.Close()
		}))
		client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		_ = client.SetReadDeadline(time.Now().Add(5 * time.Second))
		_, _, err = client.ReadMessage()
		if answered := err == nil; answered != loggedIn {
			t.Errorf("logged in %v: heartbeat answered %v (%v)", loggedIn, answered, err)
		}
		_ = client.Close()
		srv.Close()
	}
}

func TestSecondLoginCannotChangeTheAgent(t *testing.T) {
	a := &AgentConnection{ID: "site-a", Authenticated: true, RemoteAddr: "192.0.2.1:1"}
	(&Gateway{}).handleAgentAuth(a, GatewayMessage{Type: MessageTypeAuth, Data: map[string]interface{}{"agent_id": "site-b"}})
	if a.ID != "site-a" {
		t.Errorf("connection of site-a became %q", a.ID)
	}
}
