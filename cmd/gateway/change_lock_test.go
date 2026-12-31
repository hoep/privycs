package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/websocket"
)

func TestFinishChangesMiddleware(t *testing.T) {
	for _, c := range []struct {
		method, path string
		wantErr      bool
	}{
		{http.MethodPut, "/api/v1/openvpn/interfaces/1", false},
		{http.MethodDelete, "/api/v1/peers/1", false},
		{http.MethodGet, "/api/v1/peers", true},
		{http.MethodPost, systemUpgradePath, true},
	} {
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // the browser is gone
		var got error
		FinishChangesMiddleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.Context().Err() })).
			ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(c.method, c.path, nil).WithContext(ctx))
		if (got != nil) != c.wantErr {
			t.Errorf("%s %s: context error %v, want one: %v", c.method, c.path, got, c.wantErr)
		}
	}
}

func TestLockChange_OneObjectAtATime(t *testing.T) {
	unlock := lockChange("test-kind", 1)
	lockChange("test-kind", 2)() // another object is not held up
	entered := make(chan struct{})
	go func() {
		defer lockChange("test-kind", 1)()
		close(entered)
	}()
	select {
	case <-entered:
		t.Fatal("two changes to one object at the same time")
	case <-time.After(50 * time.Millisecond):
	}
	unlock()
	<-entered
}

// A change waited its full 30 or 60 seconds for a site that was already gone.
func TestSendCommandWithTimeout_EndsWithTheConnection(t *testing.T) {
	hold := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		<-hold // takes the command and never answers
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(hold) })
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	g := &Gateway{}
	agent := &AgentConnection{ID: "site-a", Conn: conn, done: make(chan struct{})}
	go func() {
		time.Sleep(50 * time.Millisecond)
		agent.Close()
	}()
	start := time.Now()
	_, err = g.sendCommandWithTimeout(agent, GatewayMessage{Type: "command", RequestID: "gone"}, 30*time.Second)
	if !errors.Is(err, ErrCommandTimeout) || isAgentOffline(err) || time.Since(start) > 10*time.Second {
		t.Fatalf("err = %v after %v", err, time.Since(start))
	}
}

// A client that left while the site was not connected is only noticed by its
// absence from the list the site sends after the login.
func TestHandleIPSecLiveClients_DisconnectsTheMissingOne(t *testing.T) {
	g, mock := ipsecStartTestGateway(t)
	g.ipsecDisconnectTimers = map[int]*ipsecPendingDisconnect{}
	mock.MatchExpectationsInOrder(true)
	found := func(id int) *sqlmock.Rows { return sqlmock.NewRows([]string{"id", "virtual_ip"}).AddRow(id, nil) }
	mock.ExpectQuery(`ic.remote_id = \$3`).WithArgs("ips1", "site-a", "phone@example.com").WillReturnRows(found(1))
	mock.ExpectQuery(`ic.is_connected = true`).WithArgs("site-a").WillReturnRows(
		sqlmock.NewRows([]string{"id", "interface_name", "remote_id", "v4", "v6"}).
			AddRow(1, "ips1", "phone@example.com", "10.9.0.2/32", "").
			AddRow(2, "ips1", "laptop@example.com", "10.9.0.3/32", ""))
	mock.ExpectQuery(`ic.remote_id = \$3`).WithArgs("ips1", "site-a", "laptop@example.com").WillReturnRows(found(2))
	mock.ExpectExec(`SET is_connected = false`).WithArgs(2).WillReturnResult(sqlmock.NewResult(0, 1))

	g.handleIPSecLiveClients(&AgentConnection{ID: "site-a"}, GatewayMessage{Data: map[string]interface{}{
		"clients": []interface{}{map[string]interface{}{"connection_name": "ips1", "remote_id": "phone@example.com"}},
	}})
	g.ipsecDisconnectMu.Lock()
	defer g.ipsecDisconnectMu.Unlock()
	if g.ipsecDisconnectTimers[2] == nil || len(g.ipsecDisconnectTimers) != 1 {
		t.Fatalf("pending disconnects = %v, want only client 2", g.ipsecDisconnectTimers)
	}
	g.ipsecDisconnectTimers[2].Timer.Stop()
}
