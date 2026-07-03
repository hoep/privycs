package main

import (
	"context"
	"net"
	"testing"
	"time"
)

// ----------------------------------------------------------------------------
// proxy.go
// ----------------------------------------------------------------------------

func TestCN1ProxNewProxy(t *testing.T) {
	log := NewLogger(false)
	cfg := &ConnectionConfig{ServerEndpoint: "127.0.0.1:51820", Timeout: time.Second}

	p := NewProxy(cfg, 12345, log)
	if p == nil {
		t.Fatal("NewProxy returned nil")
	}
	if p.cfg != cfg {
		t.Error("cfg not stored correctly")
	}
	if p.localPort != 12345 {
		t.Errorf("localPort = %d, want 12345", p.localPort)
	}
	if p.log != log {
		t.Error("log not stored correctly")
	}
	if p.method != "" {
		t.Errorf("method should start empty, got %q", p.method)
	}
}

// establishConnection with no NAT traversal configured only tries tryDirect,
// which will fail quickly against a loopback address with nothing listening
// (short timeout keeps this test fast and avoids any real network I/O).
func TestCN1ProxEstablishConnectionAllMethodsFail(t *testing.T) {
	log := NewLogger(false)
	cfg := &ConnectionConfig{
		ServerEndpoint: "127.0.0.1:1",
		Timeout:        100 * time.Millisecond,
	}
	p := NewProxy(cfg, 0, log)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, method, err := p.establishConnection(ctx)
	if err == nil {
		t.Fatalf("expected error, got method=%v conn=%v", method, conn)
	}
	if conn != nil {
		_ = conn.Close()
	}
	if method != "" {
		t.Errorf("method = %q, want empty on failure", method)
	}
}

// ----------------------------------------------------------------------------
// tcpTunnelConn (length-prefixed framing wrapper over net.Conn)
// ----------------------------------------------------------------------------

func TestCN1ProxTCPTunnelConnRoundTrip(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	t1 := &tcpTunnelConn{tcpConn: c1}
	t2 := &tcpTunnelConn{tcpConn: c2}

	payload := []byte("hello-tcp-tunnel")
	errCh := make(chan error, 1)
	go func() {
		_, werr := t1.Write(payload)
		errCh <- werr
	}()

	buf := make([]byte, 128)
	n, err := t2.Read(buf)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if string(buf[:n]) != string(payload) {
		t.Errorf("Read got %q, want %q", buf[:n], payload)
	}
	if werr := <-errCh; werr != nil {
		t.Fatalf("Write: %v", werr)
	}

	if t1.LocalAddr() == nil {
		t.Error("LocalAddr() returned nil")
	}
	if t1.RemoteAddr() == nil {
		t.Error("RemoteAddr() returned nil")
	}
	if err := t1.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Errorf("SetDeadline: %v", err)
	}
	if err := t1.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Errorf("SetReadDeadline: %v", err)
	}
	if err := t1.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		t.Errorf("SetWriteDeadline: %v", err)
	}
}

func TestCN1ProxTCPTunnelConnWriteOversizedFrame(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	t1 := &tcpTunnelConn{tcpConn: c1}
	big := make([]byte, 0x10000) // > 0xFFFF, must be rejected before writing anything

	n, err := t1.Write(big)
	if err == nil {
		t.Fatal("expected error for oversized frame")
	}
	if n != 0 {
		t.Errorf("n = %d, want 0 on error", n)
	}
}

func TestCN1ProxTCPTunnelConnReadOnClosedConn(t *testing.T) {
	c1, c2 := net.Pipe()
	t2 := &tcpTunnelConn{tcpConn: c2}

	_ = c1.Close()

	buf := make([]byte, 16)
	_, err := t2.Read(buf)
	if err == nil {
		t.Fatal("expected error reading from a closed pipe")
	}
	_ = t2.Close()
}

func TestCN1ProxTCPTunnelConnClose(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c2.Close()

	t1 := &tcpTunnelConn{tcpConn: c1}
	if err := t1.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
}

// ----------------------------------------------------------------------------
// turnRelayConn (wraps a net.PacketConn as a net.Conn) -- constructed with a
// nil *turn.Client since none of the methods under test dereference it.
// ----------------------------------------------------------------------------

func TestCN1ProxTurnRelayConnReadWrite(t *testing.T) {
	receiver, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("ListenPacket: %v", err)
	}
	defer receiver.Close()

	sender, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("ListenPacket: %v", err)
	}
	defer sender.Close()

	receiverAddr, ok := receiver.LocalAddr().(*net.UDPAddr)
	if !ok {
		t.Fatalf("expected *net.UDPAddr, got %T", receiver.LocalAddr())
	}
	senderAddr, ok := sender.LocalAddr().(*net.UDPAddr)
	if !ok {
		t.Fatalf("expected *net.UDPAddr, got %T", sender.LocalAddr())
	}

	log := NewLogger(false)

	// Wrapper writing towards the sender socket.
	writerWrap := &turnRelayConn{relayConn: receiver, serverAddr: senderAddr, log: log}
	payload := []byte("turn-relay-payload")
	n, err := writerWrap.Write(payload)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if n != len(payload) {
		t.Errorf("Write n = %d, want %d", n, len(payload))
	}

	buf := make([]byte, 128)
	_ = sender.SetReadDeadline(time.Now().Add(3 * time.Second))
	rn, _, err := sender.ReadFrom(buf)
	if err != nil {
		t.Fatalf("sender.ReadFrom: %v", err)
	}
	if string(buf[:rn]) != string(payload) {
		t.Errorf("received %q, want %q", buf[:rn], payload)
	}

	// Now exercise turnRelayConn.Read via the receiver-side wrapper.
	readerWrap := &turnRelayConn{relayConn: receiver, serverAddr: receiverAddr, log: log}
	if _, err := sender.WriteTo([]byte("back-to-receiver"), receiverAddr); err != nil {
		t.Fatalf("sender.WriteTo: %v", err)
	}
	_ = receiver.SetReadDeadline(time.Now().Add(3 * time.Second))
	rbuf := make([]byte, 128)
	rn2, err := readerWrap.Read(rbuf)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if string(rbuf[:rn2]) != "back-to-receiver" {
		t.Errorf("Read got %q", rbuf[:rn2])
	}

	if readerWrap.LocalAddr() == nil {
		t.Error("LocalAddr() returned nil")
	}
	if readerWrap.RemoteAddr() == nil {
		t.Error("RemoteAddr() returned nil")
	}
	if err := readerWrap.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Errorf("SetDeadline: %v", err)
	}
	if err := readerWrap.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Errorf("SetReadDeadline: %v", err)
	}
	if err := readerWrap.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		t.Errorf("SetWriteDeadline: %v", err)
	}
}
