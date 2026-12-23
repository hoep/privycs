package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/websocket"
)

// Stop must close the database only after every agent connection has recorded
// its disconnect. It used to close it right after the sockets, and the
// teardown failed with "sql: database is closed" on every restart.
func TestStop_ClosesDatabaseAfterAgentTeardown(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	gw.agents = map[string]*AgentConnection{}
	gw.shutdownCh = make(chan struct{})
	gw.config = &GatewayConfig{HeartbeatInterval: time.Minute}

	// Ordered: a Close before these statements would leave them unmet.
	mock.ExpectQuery(`SELECT interface_name FROM wireguard_interfaces`).
		WillDelayFor(150 * time.Millisecond).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}))
	mock.ExpectExec(`UPDATE wireguard_peers SET is_connected = false`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectClose()

	up := websocket.Upgrader{}
	registered := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		agent := NewAgentConnection(conn, r.RemoteAddr)
		agent.ID = "agent-stop"
		gw.agentsMutex.Lock()
		gw.agents[agent.ID] = agent
		gw.agentsMutex.Unlock()
		go func() {
			for { // the handler counts as running once it is entered
				gw.agentConns.mu.Lock()
				n := gw.agentConns.active
				gw.agentConns.mu.Unlock()
				if n > 0 {
					close(registered)
					return
				}
				time.Sleep(time.Millisecond)
			}
		}()
		gw.handleAgentConnection(agent)
	}))
	defer srv.Close()
	client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	<-registered

	if err := gw.Stop(); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("the disconnect was not stored before the database closed: %v", err)
	}
	gw.agentsMutex.RLock()
	defer gw.agentsMutex.RUnlock()
	if len(gw.agents) != 0 {
		t.Fatal("agent still registered after Stop")
	}

	// A connection that arrives during the shutdown is dropped, not handled.
	late := NewAgentConnection(nil, "late")
	gw.handleAgentConnection(late)
	if !late.closed.Load() {
		t.Fatal("late connection was not closed")
	}
}
