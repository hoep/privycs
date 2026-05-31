package connection

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestMessageTypeConstants(t *testing.T) {
	t.Parallel()
	// Trivially exercises the constants so any rename surfaces in tests.
	types := []MessageType{
		MessageTypeHeartbeat, MessageTypeRegistration, MessageTypeCommand,
		MessageTypeResponse, MessageTypeMetrics, MessageTypeEvent, MessageTypeAck,
	}
	seen := make(map[MessageType]bool)
	for _, t := range types {
		if seen[t] {
			panic("duplicate")
		}
		seen[t] = true
	}
}

func TestNewManagerDefaults(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	if m.reconnectDelay != 5*time.Second {
		t.Errorf("default reconnectDelay = %s", m.reconnectDelay)
	}
	if m.heartbeatInterval != 30*time.Second {
		t.Errorf("default heartbeatInterval = %s", m.heartbeatInterval)
	}
	if m.maxRetries != 5 {
		t.Errorf("default maxRetries = %d", m.maxRetries)
	}
	if m.sendChan == nil || m.receiveChan == nil {
		t.Error("channels not initialised")
	}
	if cap(m.sendChan) != 100 {
		t.Errorf("sendChan cap = %d, want 100", cap(m.sendChan))
	}
}

func TestSetters(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	m.SetReconnectDelay(1 * time.Minute)
	if m.reconnectDelay != 1*time.Minute {
		t.Error("SetReconnectDelay")
	}
	m.SetHeartbeatInterval(15 * time.Second)
	if m.heartbeatInterval != 15*time.Second {
		t.Error("SetHeartbeatInterval")
	}
	m.SetMaxRetries(10)
	if m.maxRetries != 10 {
		t.Error("SetMaxRetries")
	}
}

func TestIsConnected_FreshManager(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	if m.IsConnected() {
		t.Error("fresh manager not connected")
	}
}

func TestRegisterHandler(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	called := false
	m.RegisterHandler(MessageTypeCommand, func(*Message) error {
		called = true
		return nil
	})

	m.handlersMutex.RLock()
	h, ok := m.handlers[MessageTypeCommand]
	m.handlersMutex.RUnlock()
	if !ok || h == nil {
		t.Fatal("handler not registered")
	}
	_ = h(&Message{}) // call to verify it's our func
	if !called {
		t.Error("handler not the one we registered")
	}
}

func TestSend_BufferFull(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	m.ctx = context.Background() // Send checks m.ctx -- set explicitly
	// Fill the buffer.
	for i := 0; i < cap(m.sendChan); i++ {
		if err := m.Send(MessageTypeEvent, map[string]interface{}{"i": i}); err != nil {
			t.Fatalf("fill iter %d: %v", i, err)
		}
	}
	// One more should fail with "send buffer full".
	err := m.Send(MessageTypeEvent, nil)
	if err == nil {
		t.Fatal("expected buffer-full error")
	}
}

func TestSend_ContextDone(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	// Fill the buffer directly (Send's select would race with the cancelled
	// context, so use channel writes to guarantee the buffer is full).
	for i := 0; i < cap(m.sendChan); i++ {
		m.sendChan <- &Message{}
	}
	// Now cancel the context. With a full buffer, Send's select can only
	// fire the ctx.Done() or default branch — both return an error.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	m.ctx = ctx

	err := m.Send(MessageTypeEvent, nil)
	if err == nil {
		t.Error("expected error")
	}
}

func TestRegister_WrapsSend(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	m.ctx = context.Background()
	if err := m.Register(map[string]interface{}{"agent": "1"}); err != nil {
		t.Fatal(err)
	}
	msg := <-m.sendChan
	if msg.Type != MessageTypeRegistration {
		t.Errorf("type = %q", msg.Type)
	}
	if msg.Payload["agent"] != "1" {
		t.Error("payload not preserved")
	}
}

func TestSendMetrics_WrapsSend(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	m.ctx = context.Background()
	if err := m.SendMetrics(map[string]int{"cpu": 50}); err != nil {
		t.Fatal(err)
	}
	msg := <-m.sendChan
	if msg.Type != MessageTypeMetrics {
		t.Errorf("type = %q", msg.Type)
	}
	if msg.Payload["metrics"] == nil {
		t.Error("metrics payload missing")
	}
}

func TestSendCommandResponse_WrapsSend(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	m.ctx = context.Background()
	if err := m.SendCommandResponse("cmd-1", map[string]string{"ok": "yes"}); err != nil {
		t.Fatal(err)
	}
	msg := <-m.sendChan
	if msg.Type != MessageTypeResponse {
		t.Errorf("type = %q", msg.Type)
	}
	if msg.Payload["command_id"] != "cmd-1" {
		t.Error("command_id missing")
	}
}

func TestGetReceiveChannel(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	if ch := m.GetReceiveChannel(); ch == nil {
		t.Error("nil channel")
	}
}

func TestDisconnect_NoConn(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	m.ctx, m.cancel = context.WithCancel(context.Background())
	// Disconnect without an active conn should not panic.
	if err := m.Disconnect(); err != nil {
		t.Errorf("disconnect without conn: %v", err)
	}
}

func TestHandleMessage_NoHandlerSendsAck(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	m.ctx = context.Background()
	// Non-heartbeat, non-ack -> handleMessage tries to send an ack via
	// m.Send. With no registered handler, the unhandled-message log fires
	// and then Send queues an ack.
	m.handleMessage(&Message{ID: "x", Type: MessageTypeCommand})
	select {
	case ack := <-m.sendChan:
		if ack.Type != MessageTypeAck {
			t.Errorf("expected ack, got %q", ack.Type)
		}
		if ack.Payload["message_id"] != "x" {
			t.Error("ack should reference original ID")
		}
	default:
		t.Error("no ack sent")
	}
}

func TestHandleMessage_HeartbeatNoAck(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	m.ctx = context.Background()
	m.handleMessage(&Message{ID: "x", Type: MessageTypeHeartbeat})
	select {
	case <-m.sendChan:
		t.Error("heartbeat should NOT generate ack")
	default:
		// Expected.
	}
}

func TestHandleMessage_HandlerExecuted(t *testing.T) {
	t.Parallel()
	m := NewManager("wss://example/ws", nil)
	m.ctx = context.Background()
	var wg sync.WaitGroup
	wg.Add(1)
	m.RegisterHandler(MessageTypeEvent, func(msg *Message) error {
		defer wg.Done()
		if msg.ID != "evt-1" {
			t.Errorf("wrong msg ID: %s", msg.ID)
		}
		return nil
	})
	m.handleMessage(&Message{ID: "evt-1", Type: MessageTypeEvent})
	wg.Wait()
}
