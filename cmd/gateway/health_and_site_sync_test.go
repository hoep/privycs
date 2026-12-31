package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/websocket"
)

// The gateway called itself healthy while its database was down.
func TestHealth_FollowsTheDatabase(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := NewAPIHandlers(&Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}})

	for _, tc := range []struct {
		pingErr error
		code    int
		status  string
	}{
		{nil, http.StatusOK, `"status":"healthy"`},
		{errors.New("connection refused"), http.StatusServiceUnavailable, `"status":"unhealthy"`},
		{nil, http.StatusOK, `"status":"healthy"`},
	} {
		mock.ExpectPing().WillReturnError(tc.pingErr)
		w := httptest.NewRecorder()
		h.HandleHealth(w, httptest.NewRequest(http.MethodGet, "/health", nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.status) {
			t.Errorf("ping error %v: %d %s, want %d %s", tc.pingErr, w.Code, w.Body.String(), tc.code, tc.status)
		}
	}
	w := httptest.NewRecorder()
	NewAPIHandlers(&Gateway{}).HandleHealth(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("without a database: %d, want 503", w.Code)
	}
}

// Several new exits lead to one list for the site, with all of them on it.
func TestNewExits_AreSentToTheSiteOnce(t *testing.T) {
	orig := overlayPeersSyncDelay
	overlayPeersSyncDelay = 50 * time.Millisecond
	t.Cleanup(func() { overlayPeersSyncDelay = orig })

	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery(`FROM wireguard_peers p`).WithArgs("site-exits").WillReturnRows(
		sqlmock.NewRows([]string{"id", "peer_name", "interface_id", "autostart", "public_key", "endpoint", "allowed_ips", "ka", "psk", "key", "veth", "ip"}).
			AddRow(7, "AT-NEW-1", 3, true, "pub", "192.0.2.7:51820", "0.0.0.0/0", 25, nil, nil, "10.99.0.0/30", "10.64.0.2/32"))

	received := make(chan string, 4)
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		agent := NewAgentConnection(conn, r.RemoteAddr)
		agent.ID = "site-exits"
		gw.agentsMutex.Lock()
		gw.agents = map[string]*AgentConnection{agent.ID: agent}
		gw.agentsMutex.Unlock()
		for range 3 {
			gw.requestOverlayPeersSync(agent.ID)
		}
	}))
	defer srv.Close()
	client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	go func() {
		for {
			_, msg, err := client.ReadMessage()
			if err != nil {
				return
			}
			received <- string(msg)
		}
	}()

	select {
	case msg := <-received:
		if !strings.Contains(msg, "overlay_config_sync") || !strings.Contains(msg, "AT-NEW-1") {
			t.Errorf("unexpected message: %s", msg)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the site got no exit list")
	}
	select {
	case msg := <-received:
		t.Errorf("a second message: %s", msg)
	case <-time.After(700 * time.Millisecond):
	}
}
