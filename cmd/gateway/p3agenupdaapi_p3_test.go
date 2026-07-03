package main

// Coverage for cmd/gateway/agent_updates_api.go.
//
// PURE: safeWSConn.WriteMessage, safeWSConn.WriteJSON, safeWSConn.Close
//
// safeWSConn wraps a concrete *websocket.Conn (not an interface), so a real
// in-process websocket connection pair is used (same pattern as
// ucbrowserclient_ultracov_test.go's ucBrowserClientPair helper) rather than
// a mock. The httptest.Server + single Upgrade handler is the accepted way
// to exercise this transport in this package; no gateway background
// workers/tickers are started.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

var p3AgenUpdaApiUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// p3AgenUpdaApiConnPair spins up a real in-process websocket connection and
// returns the server-side *safeWSConn (wrapping the accepted connection)
// plus the client-side *websocket.Conn used to observe writes.
func p3AgenUpdaApiConnPair(t *testing.T) (*safeWSConn, *websocket.Conn) {
	t.Helper()

	connCh := make(chan *websocket.Conn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := p3AgenUpdaApiUpgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		connCh <- c
	}))
	t.Cleanup(srv.Close)

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	clientConn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial websocket: %v", err)
	}
	t.Cleanup(func() { _ = clientConn.Close() })

	serverConn := <-connCh
	t.Cleanup(func() { _ = serverConn.Close() })

	return &safeWSConn{conn: serverConn}, clientConn
}

func TestP3AgenUpdaApiSafeWSConn_WriteMessage(t *testing.T) {
	s, client := p3AgenUpdaApiConnPair(t)

	if err := s.WriteMessage(websocket.TextMessage, []byte(`{"hello":"world"}`)); err != nil {
		t.Fatalf("WriteMessage returned error: %v", err)
	}

	_ = client.SetReadDeadline(time.Now().Add(3 * time.Second))
	msgType, data, err := client.ReadMessage()
	if err != nil {
		t.Fatalf("expected a message on the client side, got error: %v", err)
	}
	if msgType != websocket.TextMessage {
		t.Errorf("msgType = %d, want %d (TextMessage)", msgType, websocket.TextMessage)
	}
	if string(data) != `{"hello":"world"}` {
		t.Errorf("data = %s, want the written payload", data)
	}
}

func TestP3AgenUpdaApiSafeWSConn_WriteJSON(t *testing.T) {
	s, client := p3AgenUpdaApiConnPair(t)

	payload := map[string]interface{}{"type": "update_check_result", "count": 3.0}
	if err := s.WriteJSON(payload); err != nil {
		t.Fatalf("WriteJSON returned error: %v", err)
	}

	_ = client.SetReadDeadline(time.Now().Add(3 * time.Second))
	var got map[string]interface{}
	if err := client.ReadJSON(&got); err != nil {
		t.Fatalf("expected a JSON message on the client side, got error: %v", err)
	}
	if got["type"] != "update_check_result" {
		t.Errorf("type = %v, want update_check_result", got["type"])
	}
	if got["count"] != 3.0 {
		t.Errorf("count = %v, want 3", got["count"])
	}
}

func TestP3AgenUpdaApiSafeWSConn_Close(t *testing.T) {
	s, client := p3AgenUpdaApiConnPair(t)

	if err := s.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}

	// After the server side closes, the client's next read must fail
	// (connection closed / EOF-style error), confirming Close actually tore
	// down the underlying transport.
	_ = client.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, _, err := client.ReadMessage(); err == nil {
		t.Error("expected a read error after Close(), got nil")
	}

	// A second WriteMessage on the now-closed connection must also fail,
	// confirming the wrapped conn is genuinely closed (not a no-op).
	if err := s.WriteMessage(websocket.TextMessage, []byte("x")); err == nil {
		t.Error("expected WriteMessage to fail after Close(), got nil")
	}
}
