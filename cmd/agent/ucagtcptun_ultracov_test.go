package main

import (
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"
)

// ============================================================================
// Coverage for cmd/agent/tcp_tunnel_server.go
//
// Strategy: every exercised function here is either pure (the constructor) or
// operates only on loopback/ephemeral sockets under our full control. We bind
// to 127.0.0.1:0 (kernel-assigned ephemeral ports) so the tests are
// deterministic and require no privileges. The gateway-message handlers are
// driven directly with in-memory GatewayMessage values and a zero-value
// WebSocketAgent, covering the invalid-input early returns plus the
// start/stop lifecycle branches.
//
// Skipped deliberately: nothing here depends on a live WebSocket, root, kernel
// netns, or an un-injected exec, so no such paths exist to skip in this file.
// ============================================================================

// UcAgTcpTunFreeTCPPort returns a currently-free TCP port on the loopback
// interface. There is an inherent (tiny) TOCTOU window, but for a local test
// binding immediately afterwards it is reliable in practice.
func UcAgTcpTunFreeTCPPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("could not reserve a free TCP port: %v", err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()
	return port
}

// UcAgTcpTunStartUDPEcho starts a loopback UDP echo server and returns its
// port plus a cleanup func. It echoes every datagram back to its sender.
func UcAgTcpTunStartUDPEcho(t *testing.T) (int, func()) {
	t.Helper()
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatalf("could not start UDP echo server: %v", err)
	}
	port := conn.LocalAddr().(*net.UDPAddr).Port
	done := make(chan struct{})
	go func() {
		buf := make([]byte, 65535)
		for {
			_ = conn.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
			n, addr, err := conn.ReadFromUDP(buf)
			if err != nil {
				select {
				case <-done:
					return
				default:
					continue
				}
			}
			_, _ = conn.WriteToUDP(buf[:n], addr)
		}
	}()
	return port, func() {
		close(done)
		_ = conn.Close()
	}
}

// UcAgTcpTunTestConstructor verifies NewTCPTunnelServer wiring and the initial
// state reported by IsRunning / ActiveConnections.
func UcAgTcpTunTestConstructor(t *testing.T) {
	s := NewTCPTunnelServer(9443, 51820)
	if s == nil {
		t.Fatal("expected non-nil server")
	}
	if s.listenPort != 9443 {
		t.Errorf("listenPort = %d, want 9443", s.listenPort)
	}
	if s.wgPort != 51820 {
		t.Errorf("wgPort = %d, want 51820", s.wgPort)
	}
	if s.listenAddr != "0.0.0.0" {
		t.Errorf("listenAddr = %q, want 0.0.0.0", s.listenAddr)
	}
	if s.IsRunning() {
		t.Error("newly constructed server should not be running")
	}
	if got := s.ActiveConnections(); got != 0 {
		t.Errorf("ActiveConnections = %d, want 0", got)
	}
}

// UcAgTcpTunTestLifecycle covers Start / IsRunning / double-Start / Stop and
// the Stop-when-not-running short circuit.
func UcAgTcpTunTestLifecycle(t *testing.T) {
	port := UcAgTcpTunFreeTCPPort(t)
	s := NewTCPTunnelServer(port, 51820)

	// Stop before Start is a no-op returning nil.
	if err := s.Stop(); err != nil {
		t.Errorf("Stop before Start = %v, want nil", err)
	}

	if err := s.Start(); err != nil {
		t.Fatalf("Start = %v, want nil", err)
	}
	if !s.IsRunning() {
		t.Error("IsRunning = false after Start, want true")
	}

	// Second Start must fail because the server is already running.
	if err := s.Start(); err == nil {
		t.Error("second Start = nil, want already-running error")
	}

	if err := s.Stop(); err != nil {
		t.Errorf("Stop = %v, want nil", err)
	}
	if s.IsRunning() {
		t.Error("IsRunning = true after Stop, want false")
	}
}

// UcAgTcpTunTestStartBindFailure covers the net.Listen error branch of Start
// by pre-occupying the target port.
func UcAgTcpTunTestStartBindFailure(t *testing.T) {
	// Occupy a port on 0.0.0.0 so the server's own 0.0.0.0 bind collides.
	blocker, err := net.Listen("tcp4", "0.0.0.0:0")
	if err != nil {
		t.Fatalf("could not create blocker listener: %v", err)
	}
	defer func() { _ = blocker.Close() }()
	port := blocker.Addr().(*net.TCPAddr).Port

	s := NewTCPTunnelServer(port, 51820)
	if err := s.Start(); err == nil {
		_ = s.Stop()
		t.Fatal("Start on an occupied port = nil, want bind error")
	}
	if s.IsRunning() {
		t.Error("server should not be marked running after a failed Start")
	}
}

// UcAgTcpTunTestEndToEnd drives a full TCP->UDP->TCP round trip through the
// tunnel, exercising acceptLoop and handleConnection against a loopback UDP
// echo server.
func UcAgTcpTunTestEndToEnd(t *testing.T) {
	wgPort, cleanupEcho := UcAgTcpTunStartUDPEcho(t)
	defer cleanupEcho()

	tcpPort := UcAgTcpTunFreeTCPPort(t)
	s := NewTCPTunnelServer(tcpPort, wgPort)
	if err := s.Start(); err != nil {
		t.Fatalf("Start = %v", err)
	}
	defer func() { _ = s.Stop() }()

	// Connect to the tunnel over TCP.
	var conn net.Conn
	var dialErr error
	for i := 0; i < 20; i++ {
		conn, dialErr = net.DialTimeout("tcp4", net.JoinHostPort("127.0.0.1", UcAgTcpTunItoaPort(tcpPort)), time.Second)
		if dialErr == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if dialErr != nil {
		t.Fatalf("could not dial tunnel: %v", dialErr)
	}
	defer func() { _ = conn.Close() }()

	// Send a length-prefixed WireGuard-shaped payload.
	payload := []byte("hello-wireguard-over-tcp")
	frame := make([]byte, 2+len(payload))
	binary.BigEndian.PutUint16(frame[:2], uint16(len(payload)))
	copy(frame[2:], payload)

	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if _, err := conn.Write(frame); err != nil {
		t.Fatalf("write frame: %v", err)
	}

	// Read the echoed length-prefixed frame back.
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	hdr := make([]byte, 2)
	if _, err := io.ReadFull(conn, hdr); err != nil {
		t.Fatalf("read response header: %v", err)
	}
	respLen := binary.BigEndian.Uint16(hdr)
	if int(respLen) != len(payload) {
		t.Fatalf("response length = %d, want %d", respLen, len(payload))
	}
	resp := make([]byte, respLen)
	if _, err := io.ReadFull(conn, resp); err != nil {
		t.Fatalf("read response payload: %v", err)
	}
	if string(resp) != string(payload) {
		t.Fatalf("response = %q, want %q", resp, payload)
	}

	// ActiveConnections should reflect the live connection.
	if got := s.ActiveConnections(); got < 1 {
		t.Errorf("ActiveConnections = %d during live conn, want >= 1", got)
	}
}

// UcAgTcpTunItoaPort is a tiny local helper to avoid importing strconv only for this.
func UcAgTcpTunItoaPort(p int) string {
	if p == 0 {
		return "0"
	}
	var buf [6]byte
	i := len(buf)
	for p > 0 {
		i--
		buf[i] = byte('0' + p%10)
		p /= 10
	}
	return string(buf[i:])
}

// UcAgTcpTunTestTunnelsSyncInvalid covers the early-return branches of
// handleTCPTunnelsSync for missing / malformed data.
func UcAgTcpTunTestTunnelsSyncInvalid(t *testing.T) {
	w := &WebSocketAgent{}

	// nil data
	w.handleTCPTunnelsSync(GatewayMessage{Data: nil})

	// missing / wrong-typed "tunnels" field
	w.handleTCPTunnelsSync(GatewayMessage{Data: map[string]interface{}{
		"tunnels": "not-a-slice",
	}})

	if len(w.tcpTunnelServers) != 0 {
		t.Errorf("no tunnels should have been created, got %d", len(w.tcpTunnelServers))
	}
}

// UcAgTcpTunTestTunnelsSyncValidation feeds tunnel entries with out-of-range
// ports and malformed entries; none should result in a started server.
func UcAgTcpTunTestTunnelsSyncValidation(t *testing.T) {
	w := &WebSocketAgent{}
	w.handleTCPTunnelsSync(GatewayMessage{Data: map[string]interface{}{
		"tunnels": []interface{}{
			"not-a-map", // skipped
			map[string]interface{}{ // tcp_port out of range (0)
				"tcp_port":       float64(0),
				"wg_port":        float64(51820),
				"interface_name": "wg0",
			},
			map[string]interface{}{ // tcp_port too large
				"tcp_port": float64(70000),
				"wg_port":  float64(51820),
			},
			map[string]interface{}{ // wg_port invalid (< 1)
				"tcp_port": float64(9443),
				"wg_port":  float64(0),
			},
		},
	}})

	if len(w.tcpTunnelServers) != 0 {
		t.Errorf("expected 0 tunnels after invalid entries, got %d", len(w.tcpTunnelServers))
	}
}

// UcAgTcpTunTestTunnelsSyncStartStop covers the full lifecycle inside
// handleTCPTunnelsSync: start a desired tunnel, keep it on a redundant sync,
// then remove it on an empty sync (stop + delete path).
func UcAgTcpTunTestTunnelsSyncStartStop(t *testing.T) {
	w := &WebSocketAgent{}
	port := UcAgTcpTunFreeTCPPort(t)

	// First sync: one desired tunnel -> started.
	w.handleTCPTunnelsSync(GatewayMessage{Data: map[string]interface{}{
		"tunnels": []interface{}{
			map[string]interface{}{
				"tcp_port":       float64(port),
				"wg_port":        float64(51820),
				"interface_name": "wg0",
			},
		},
	}})
	if len(w.tcpTunnelServers) != 1 {
		t.Fatalf("expected 1 tunnel started, got %d", len(w.tcpTunnelServers))
	}
	if s, ok := w.tcpTunnelServers[port]; !ok || !s.IsRunning() {
		t.Fatalf("tunnel on port %d not running", port)
	}

	// Second (idempotent) sync with identical config -> stays running.
	w.handleTCPTunnelsSync(GatewayMessage{Data: map[string]interface{}{
		"tunnels": []interface{}{
			map[string]interface{}{
				"tcp_port": float64(port),
				"wg_port":  float64(51820),
			},
		},
	}})
	if len(w.tcpTunnelServers) != 1 {
		t.Fatalf("expected tunnel to remain, got %d", len(w.tcpTunnelServers))
	}

	// Third sync: empty desired set -> tunnel stopped and removed.
	w.handleTCPTunnelsSync(GatewayMessage{Data: map[string]interface{}{
		"tunnels": []interface{}{},
	}})
	if len(w.tcpTunnelServers) != 0 {
		t.Errorf("expected all tunnels stopped, got %d", len(w.tcpTunnelServers))
	}
}

// UcAgTcpTunTestConfigSyncInvalid covers the nil-data and disabled branches of
// handleTCPTunnelConfigSync.
func UcAgTcpTunTestConfigSyncInvalid(t *testing.T) {
	w := &WebSocketAgent{}

	// nil data -> early return, no server created.
	w.handleTCPTunnelConfigSync(GatewayMessage{Data: nil})
	if w.tcpTunnelServer != nil {
		t.Error("no server should exist after nil-data config sync")
	}

	// disabled with no existing server -> nothing happens.
	w.handleTCPTunnelConfigSync(GatewayMessage{Data: map[string]interface{}{
		"tcp_tunnel_enabled": false,
	}})
	if w.tcpTunnelServer != nil {
		t.Error("no server should exist after disabled config sync")
	}
}

// UcAgTcpTunTestConfigSyncEnableDisable covers enabling (server started) and
// then disabling (server stopped and cleared) via handleTCPTunnelConfigSync.
func UcAgTcpTunTestConfigSyncEnableDisable(t *testing.T) {
	w := &WebSocketAgent{}
	port := UcAgTcpTunFreeTCPPort(t)

	// Enable -> server started.
	w.handleTCPTunnelConfigSync(GatewayMessage{Data: map[string]interface{}{
		"tcp_tunnel_enabled": true,
		"tcp_tunnel_port":    float64(port),
	}})
	if w.tcpTunnelServer == nil || !w.tcpTunnelServer.IsRunning() {
		t.Fatal("expected running TCP tunnel server after enable")
	}

	// Re-enable while running -> restart path (stop + start).
	port2 := UcAgTcpTunFreeTCPPort(t)
	w.handleTCPTunnelConfigSync(GatewayMessage{Data: map[string]interface{}{
		"tcp_tunnel_enabled": true,
		"tcp_tunnel_port":    float64(port2),
	}})
	if w.tcpTunnelServer == nil || !w.tcpTunnelServer.IsRunning() {
		t.Fatal("expected running TCP tunnel server after re-enable")
	}

	// Disable -> stopped and cleared.
	w.handleTCPTunnelConfigSync(GatewayMessage{Data: map[string]interface{}{
		"tcp_tunnel_enabled": false,
	}})
	if w.tcpTunnelServer != nil {
		t.Error("expected tcpTunnelServer to be nil after disable")
	}
}

// TestUcAgTcpTun is the single entry point aggregating all subtests so the
// -run 'UcAgTcpTun' filter picks them up.
func TestUcAgTcpTun(t *testing.T) {
	t.Run("Constructor", UcAgTcpTunTestConstructor)
	t.Run("Lifecycle", UcAgTcpTunTestLifecycle)
	t.Run("StartBindFailure", UcAgTcpTunTestStartBindFailure)
	t.Run("EndToEnd", UcAgTcpTunTestEndToEnd)
	t.Run("TunnelsSyncInvalid", UcAgTcpTunTestTunnelsSyncInvalid)
	t.Run("TunnelsSyncValidation", UcAgTcpTunTestTunnelsSyncValidation)
	t.Run("TunnelsSyncStartStop", UcAgTcpTunTestTunnelsSyncStartStop)
	t.Run("ConfigSyncInvalid", UcAgTcpTunTestConfigSyncInvalid)
	t.Run("ConfigSyncEnableDisable", UcAgTcpTunTestConfigSyncEnableDisable)
}
