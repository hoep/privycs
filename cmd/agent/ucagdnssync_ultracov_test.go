package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// This suite exercises the cleanly reachable, side-effect-free branches of
// cmd/agent/service_dns_sync.go:
//
//   - handleServiceDNSSync's early-return validation branches (missing/invalid
//     dns_entries), which produce a negative ack WITHOUT touching the real
//     filesystem or shelling out to sudo.
//   - sendServiceDNSSyncAck, driven through the buffered prioritySendCh so no
//     live WebSocket connection is required.
//   - writeStrongSwanDNSDomainAttr's empty-input guard, which returns nil
//     before any file write or exec.
//
// The success paths of handleServiceDNSSync (writeServiceDNSConfigDnsmasq /
// writeDnsmasqCoreDNSForwarding / writeStrongSwanDNSDomainAttr with data) are
// intentionally NOT covered: they call writeFileWithSudo / mkdirWithSudo /
// execCommand against fixed absolute paths (/etc/dnsmasq.d, /etc/strongswan.d)
// and would mutate the host or invoke sudo, so they are out of scope for a safe
// unit test.

// ucAgDnsSyncNewAgent builds a WebSocketAgent whose prioritySendCh is buffered,
// so sendMessage enqueues successfully instead of needing a real connection.
func ucAgDnsSyncNewAgent(buffer int) *WebSocketAgent {
	return &WebSocketAgent{
		prioritySendCh: make(chan []byte, buffer),
	}
}

// ucAgDnsSyncDrainAck reads one enqueued message off prioritySendCh and decodes
// it back into a GatewayMessage for assertions.
func ucAgDnsSyncDrainAck(t *testing.T, w *WebSocketAgent) GatewayMessage {
	t.Helper()
	select {
	case data := <-w.prioritySendCh:
		var msg GatewayMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			t.Fatalf("failed to decode enqueued ack: %v", err)
		}
		return msg
	default:
		t.Fatalf("expected an ack on prioritySendCh, found none")
		return GatewayMessage{}
	}
}

func TestUcAgDnsSyncHandleMissingEntries(t *testing.T) {
	w := ucAgDnsSyncNewAgent(4)

	w.handleServiceDNSSync(GatewayMessage{
		Type: "service_dns_sync",
		Data: map[string]interface{}{
			// no "dns_entries" key at all
			"domain_suffix": "privycs.internal",
		},
	})

	msg := ucAgDnsSyncDrainAck(t, w)
	if msg.Type != "service_dns_sync_ack" {
		t.Errorf("expected ack type service_dns_sync_ack, got %q", msg.Type)
	}
	if ok, _ := msg.Data["success"].(bool); ok {
		t.Errorf("expected success=false for missing dns_entries, got true")
	}
	if s, _ := msg.Data["message"].(string); !strings.Contains(s, "missing dns_entries") {
		t.Errorf("expected message about missing dns_entries, got %q", s)
	}
}

func TestUcAgDnsSyncHandleUnmarshalError(t *testing.T) {
	w := ucAgDnsSyncNewAgent(4)

	// dns_entries present but not an array -> json.Unmarshal into
	// []ServiceDNSEntry fails, hitting the unmarshal-error branch without
	// reaching any filesystem write.
	w.handleServiceDNSSync(GatewayMessage{
		Type: "service_dns_sync",
		Data: map[string]interface{}{
			"dns_entries": "this-is-not-an-array",
		},
	})

	msg := ucAgDnsSyncDrainAck(t, w)
	if ok, _ := msg.Data["success"].(bool); ok {
		t.Errorf("expected success=false for invalid dns_entries, got true")
	}
	if s, _ := msg.Data["message"].(string); !strings.Contains(s, "unmarshal error") {
		t.Errorf("expected an unmarshal error message, got %q", s)
	}
}

func TestUcAgDnsSyncHandleUnmarshalErrorFromObject(t *testing.T) {
	w := ucAgDnsSyncNewAgent(4)

	// A JSON object also cannot decode into []ServiceDNSEntry.
	w.handleServiceDNSSync(GatewayMessage{
		Type: "service_dns_sync",
		Data: map[string]interface{}{
			"dns_entries": map[string]interface{}{"unexpected": "shape"},
		},
	})

	msg := ucAgDnsSyncDrainAck(t, w)
	if ok, _ := msg.Data["success"].(bool); ok {
		t.Errorf("expected success=false for object-shaped dns_entries, got true")
	}
}

func TestUcAgDnsSyncSendAckSuccess(t *testing.T) {
	w := ucAgDnsSyncNewAgent(1)

	w.sendServiceDNSSyncAck(true, "synced 3 DNS entries via CoreDNS")

	msg := ucAgDnsSyncDrainAck(t, w)
	if msg.Type != "service_dns_sync_ack" {
		t.Errorf("expected type service_dns_sync_ack, got %q", msg.Type)
	}
	if ok, _ := msg.Data["success"].(bool); !ok {
		t.Errorf("expected success=true, got false")
	}
	if s, _ := msg.Data["message"].(string); s != "synced 3 DNS entries via CoreDNS" {
		t.Errorf("unexpected message: %q", s)
	}
	if msg.Timestamp.IsZero() {
		t.Errorf("expected a non-zero timestamp on the ack")
	}
}

func TestUcAgDnsSyncSendAckFailure(t *testing.T) {
	w := ucAgDnsSyncNewAgent(1)

	w.sendServiceDNSSyncAck(false, "write error: boom")

	msg := ucAgDnsSyncDrainAck(t, w)
	if ok, _ := msg.Data["success"].(bool); ok {
		t.Errorf("expected success=false, got true")
	}
	if s, _ := msg.Data["message"].(string); s != "write error: boom" {
		t.Errorf("unexpected message: %q", s)
	}
}

func TestUcAgDnsSyncSendAckChannelFull(t *testing.T) {
	// Unbuffered channel with no reader: sendMessage takes the default branch
	// and returns an error, which sendServiceDNSSyncAck only logs. The call
	// must not panic or block.
	w := &WebSocketAgent{prioritySendCh: make(chan []byte)}

	done := make(chan struct{})
	go func() {
		defer close(done)
		w.sendServiceDNSSyncAck(true, "no reader present")
	}()

	select {
	case <-done:
		// completed without blocking
	default:
		// Give the goroutine a moment; if it blocked it would not close done.
		<-done
	}
}

func TestUcAgDnsSyncStrongSwanEmptyReturnsNil(t *testing.T) {
	if err := writeStrongSwanDNSDomainAttr(nil); err != nil {
		t.Errorf("expected nil for nil suffixes, got %v", err)
	}
	if err := writeStrongSwanDNSDomainAttr([]string{}); err != nil {
		t.Errorf("expected nil for empty suffixes, got %v", err)
	}
}
