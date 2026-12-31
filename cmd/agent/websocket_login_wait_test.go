package main

import (
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestWaitForLogin(t *testing.T) {
	w := &WebSocketAgent{stopCh: make(chan bool)}
	waited := func() time.Duration {
		start := time.Now()
		w.waitForLogin()
		return time.Since(start)
	}

	if d := waited(); d > time.Second {
		t.Errorf("without a connection it waited %v", d)
	}

	w.conn = &websocket.Conn{}
	go func() {
		time.Sleep(200 * time.Millisecond)
		w.mutex.Lock()
		w.authenticated = true
		w.mutex.Unlock()
	}()
	if d := waited(); d < 150*time.Millisecond || d > 5*time.Second {
		t.Errorf("waited %v for a login after 200ms", d)
	}

	w.authenticated = false
	close(w.stopCh)
	if d := waited(); d > time.Second {
		t.Errorf("while stopping it waited %v", d)
	}
}
