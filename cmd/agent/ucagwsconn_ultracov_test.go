package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"testing"
)

// These tests cover the cleanly-reachable, side-effect-light functions in
// websocket_agent_connection.go: the JSON/gzip serialization + channel-enqueue
// send helpers and the conn==nil guard paths. Everything else in that file
// requires a live WebSocket connection, root privileges, kernel/netns work, or
// un-injected exec and is intentionally not tested here.

// UcAgWsConnDecodePriority reads one queued message off prioritySendCh (JSON
// TextMessage bytes) and unmarshals it into a GatewayMessage.
func UcAgWsConnDecodePriority(t *testing.T, ch chan []byte) GatewayMessage {
	t.Helper()
	select {
	case data := <-ch:
		var msg GatewayMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			t.Fatalf("failed to unmarshal queued priority message: %v", err)
		}
		return msg
	default:
		t.Fatal("expected a message on prioritySendCh, found none")
		return GatewayMessage{}
	}
}

// TestUcAgWsConnSendMessageSuccess verifies sendMessage serializes and enqueues
// onto the priority channel when capacity is available.
func TestUcAgWsConnSendMessageSuccess(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}

	msg := GatewayMessage{
		Type:      "heartbeat",
		RequestID: "req-1",
		Data:      map[string]interface{}{"k": "v"},
	}
	if err := w.sendMessage(msg); err != nil {
		t.Fatalf("sendMessage returned error: %v", err)
	}

	got := UcAgWsConnDecodePriority(t, w.prioritySendCh)
	if got.Type != "heartbeat" || got.RequestID != "req-1" {
		t.Fatalf("unexpected decoded message: %+v", got)
	}
	if got.Data["k"] != "v" {
		t.Fatalf("expected data k=v, got %+v", got.Data)
	}
}

// TestUcAgWsConnSendMessageChannelFull verifies sendMessage returns an error
// (never blocks) when the priority channel has no free capacity.
func TestUcAgWsConnSendMessageChannelFull(t *testing.T) {
	// Unbuffered channel with no reader -> select default fires immediately.
	w := &WebSocketAgent{prioritySendCh: make(chan []byte)}

	err := w.sendMessage(GatewayMessage{Type: "metrics"})
	if err == nil {
		t.Fatal("expected error when priority channel is full, got nil")
	}
}

// TestUcAgWsConnSendMessageMarshalError verifies sendMessage surfaces a JSON
// serialization error when Data contains an unmarshalable value.
func TestUcAgWsConnSendMessageMarshalError(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}

	msg := GatewayMessage{
		Type: "bad",
		Data: map[string]interface{}{"fn": func() {}}, // funcs are not JSON-serializable
	}
	if err := w.sendMessage(msg); err == nil {
		t.Fatal("expected serialization error for unmarshalable Data, got nil")
	}
}

// TestUcAgWsConnSendMessageBulkSuccess verifies sendMessageBulk gzip-compresses
// the payload and enqueues it onto the bulk channel, and that the compressed
// bytes round-trip back to the original JSON.
func TestUcAgWsConnSendMessageBulkSuccess(t *testing.T) {
	w := &WebSocketAgent{bulkSendCh: make(chan []byte, 1)}

	msg := GatewayMessage{
		Type: "vpn_metrics",
		Data: map[string]interface{}{"count": float64(169)},
	}
	if err := w.sendMessageBulk(msg); err != nil {
		t.Fatalf("sendMessageBulk returned error: %v", err)
	}

	var compressed []byte
	select {
	case compressed = <-w.bulkSendCh:
	default:
		t.Fatal("expected a message on bulkSendCh, found none")
	}

	gz, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatalf("failed to create gzip reader: %v", err)
	}
	raw, err := io.ReadAll(gz)
	if err != nil {
		t.Fatalf("failed to read gzip stream: %v", err)
	}
	var got GatewayMessage
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("failed to unmarshal decompressed payload: %v", err)
	}
	if got.Type != "vpn_metrics" {
		t.Fatalf("unexpected decoded bulk message: %+v", got)
	}
}

// TestUcAgWsConnSendMessageBulkChannelFull verifies sendMessageBulk returns an
// error rather than blocking when the bulk channel is full.
func TestUcAgWsConnSendMessageBulkChannelFull(t *testing.T) {
	w := &WebSocketAgent{bulkSendCh: make(chan []byte)}

	if err := w.sendMessageBulk(GatewayMessage{Type: "vpn_metrics"}); err == nil {
		t.Fatal("expected error when bulk channel is full, got nil")
	}
}

// TestUcAgWsConnSendMessageBulkMarshalError verifies sendMessageBulk surfaces a
// serialization error before attempting compression.
func TestUcAgWsConnSendMessageBulkMarshalError(t *testing.T) {
	w := &WebSocketAgent{bulkSendCh: make(chan []byte, 1)}

	msg := GatewayMessage{Data: map[string]interface{}{"fn": func() {}}}
	if err := w.sendMessageBulk(msg); err == nil {
		t.Fatal("expected serialization error for unmarshalable Data, got nil")
	}
}

// TestUcAgWsConnSendMessageDirectNoConn verifies sendMessageDirect returns an
// error when there is no active connection (conn == nil).
func TestUcAgWsConnSendMessageDirectNoConn(t *testing.T) {
	w := &WebSocketAgent{} // conn is nil

	if err := w.sendMessageDirect(GatewayMessage{Type: "auth"}); err == nil {
		t.Fatal("expected error when connection is nil, got nil")
	}
}

// TestUcAgWsConnWriteRawToConnNoConn verifies writeRawToConn is a safe no-op
// (does not panic) when there is no active connection.
func TestUcAgWsConnWriteRawToConnNoConn(t *testing.T) {
	w := &WebSocketAgent{}
	// Must not panic even though conn is nil.
	w.writeRawToConn([]byte("hello"), 1)
}

// TestUcAgWsConnSendConfigUpdateResponse verifies the Suricata config-update
// response builder enqueues a well-formed message on the priority channel.
func TestUcAgWsConnSendConfigUpdateResponse(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}

	w.sendConfigUpdateResponse("cfg-req", true, "applied")

	got := UcAgWsConnDecodePriority(t, w.prioritySendCh)
	if got.Type != "suricata_config_update_result" {
		t.Fatalf("unexpected type: %q", got.Type)
	}
	if got.RequestID != "cfg-req" {
		t.Fatalf("unexpected request id: %q", got.RequestID)
	}
	if got.Data["success"] != true {
		t.Fatalf("expected success=true, got %+v", got.Data)
	}
	if got.Data["message"] != "applied" {
		t.Fatalf("expected message=applied, got %+v", got.Data)
	}
}

// TestUcAgWsConnSendHomeNetUpdateResponse verifies the HOME_NET update response
// builder enqueues a well-formed message on the priority channel.
func TestUcAgWsConnSendHomeNetUpdateResponse(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}

	w.sendHomeNetUpdateResponse("hn-req", false, "bad value")

	got := UcAgWsConnDecodePriority(t, w.prioritySendCh)
	if got.Type != "suricata_home_net_update_result" {
		t.Fatalf("unexpected type: %q", got.Type)
	}
	if got.RequestID != "hn-req" {
		t.Fatalf("unexpected request id: %q", got.RequestID)
	}
	if got.Data["success"] != false {
		t.Fatalf("expected success=false, got %+v", got.Data)
	}
}

// TestUcAgWsConnSendOpenvpnResponseSuccess verifies sendOpenvpnResponse maps a
// successful CommandResult onto the response message enqueued to the gateway.
func TestUcAgWsConnSendOpenvpnResponseSuccess(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}

	res := &CommandResult{Success: true, Result: "ok", Error: ""}
	w.sendOpenvpnResponse("ovpn-req", "start", res)

	got := UcAgWsConnDecodePriority(t, w.prioritySendCh)
	if got.Type != "response" {
		t.Fatalf("unexpected type: %q", got.Type)
	}
	if got.RequestID != "ovpn-req" {
		t.Fatalf("unexpected request id: %q", got.RequestID)
	}
	if got.Data["success"] != true {
		t.Fatalf("expected success=true, got %+v", got.Data)
	}
	if got.Data["result"] != "ok" {
		t.Fatalf("expected result=ok, got %+v", got.Data)
	}
}

// TestUcAgWsConnSendOpenvpnResponseFailure exercises the error-logging branch of
// sendOpenvpnResponse and verifies the failure fields are propagated.
func TestUcAgWsConnSendOpenvpnResponseFailure(t *testing.T) {
	w := &WebSocketAgent{prioritySendCh: make(chan []byte, 1)}

	res := &CommandResult{Success: false, Error: "boom"}
	w.sendOpenvpnResponse("ovpn-req2", "restart", res)

	got := UcAgWsConnDecodePriority(t, w.prioritySendCh)
	if got.Data["success"] != false {
		t.Fatalf("expected success=false, got %+v", got.Data)
	}
	if got.Data["error"] != "boom" {
		t.Fatalf("expected error=boom, got %+v", got.Data)
	}
}
