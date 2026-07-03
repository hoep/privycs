package main

import (
	"bufio"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// This file adds coverage for cmd/agent/openvpn_management_client.go.
//
// The OpenVPNManagementClient talks a line-based text protocol over a real TCP
// socket (OpenVPN's management interface). None of its methods take an injected
// CommandRunner, but they operate over net.Conn, so we drive them against a
// scripted loopback TCP server (127.0.0.1:0) instead of a live OpenVPN. This is
// deterministic and hermetic: no root, no real network, no external process.
//
// Every top-level identifier is prefixed with "UcAgOvMgmt" per the task rules.

// ucAgOvMgmtServer is a scripted fake OpenVPN management interface. It sends a
// banner on connect, optionally performs password auth, then answers commands
// via the supplied handler until the client sends "quit" or disconnects.
type ucAgOvMgmtServer struct {
	ln         net.Listener
	banner     string
	expectAuth bool
	authFail   bool
	handler    func(cmd string) string
	wg         sync.WaitGroup
}

// ucAgOvMgmtStartServer starts a scripted server on a loopback port and returns
// it together with the host and port a client should dial.
func ucAgOvMgmtStartServer(t *testing.T, srv *ucAgOvMgmtServer) (host string, port int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start loopback listener: %v", err)
	}
	srv.ln = ln
	h, p, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("failed to split listener addr: %v", err)
	}
	pn, err := strconv.Atoi(p)
	if err != nil {
		t.Fatalf("failed to parse port: %v", err)
	}
	srv.wg.Add(1)
	go srv.serve()
	t.Cleanup(func() {
		_ = ln.Close()
		srv.wg.Wait()
	})
	return h, pn
}

func (s *ucAgOvMgmtServer) serve() {
	defer s.wg.Done()
	conn, err := s.ln.Accept()
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()

	r := bufio.NewReader(conn)

	banner := s.banner
	if banner == "" {
		banner = ">INFO:OpenVPN Management Interface Version 5"
	}
	_, _ = conn.Write([]byte(banner + "\n"))

	if s.expectAuth {
		// Read the password line the client sends.
		if _, err := r.ReadString('\n'); err != nil {
			return
		}
		if s.authFail {
			_, _ = conn.Write([]byte("ERROR: bad password\n"))
			return
		}
		_, _ = conn.Write([]byte("SUCCESS: password is correct\n"))
	}

	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		cmd := strings.TrimSpace(line)
		if cmd == "quit" {
			return
		}
		resp := ""
		if s.handler != nil {
			resp = s.handler(cmd)
		}
		if resp != "" {
			_, _ = conn.Write([]byte(resp))
		}
	}
}

// ucAgOvMgmtDefaultHandler answers the commands exercised by the tests.
func ucAgOvMgmtDefaultHandler(cmd string) string {
	switch {
	case cmd == "status 2":
		// CLIENT_LIST: 0=tag 1=CN 2=RealAddr 3=VirtAddr 4=VirtIPv6 5=BytesRx
		//              6=BytesTx 7=ConnSince 8=ConnSince_t
		// ROUTING_TABLE: 0=tag 1=VirtAddr 2=CN 3=RealAddr 4=LastRef 5=LastRef_t
		return "TITLE,OpenVPN 2.6.0\n" +
			"CLIENT_LIST,alice,1.2.3.4:5678,10.8.0.2,,1000,2000,Mon Jan 1,1600000000,extra\n" +
			"CLIENT_LIST,bob,5.6.7.8:9012,10.8.0.3,,3000,4000,Tue Jan 2,1600000100,extra\n" +
			"SHORT_LINE\n" +
			"ROUTING_TABLE,10.8.0.2,alice,1.2.3.4:5678,Mon Jan 1,1600000001\n" +
			"END\n"
	case strings.HasPrefix(cmd, "kill "):
		// SendCommand swallows a leading SUCCESS/ERROR/END terminator line, so
		// the "killed" token KillClient looks for must appear in a body line
		// that precedes the END marker.
		return "common name found, 1 client(s) killed\nEND\n"
	case cmd == "load-stats":
		return "SUCCESS: nclients=2,bytesin=123456,bytesout=654321\n"
	case cmd == "version":
		return "OpenVPN Version: OpenVPN 2.6.0 x86_64\n" +
			"Management Version: 5\n" +
			"END\n"
	default:
		return "END\n"
	}
}

// ---------------------------------------------------------------------------
// NewOpenVPNManagementClient (pure constructor)
// ---------------------------------------------------------------------------

func TestUcAgOvMgmtNewClient(t *testing.T) {
	c := NewOpenVPNManagementClient("127.0.0.1", 7505, "secret")
	if c == nil {
		t.Fatal("expected non-nil client")
	}
	if c.address != "127.0.0.1" {
		t.Errorf("address = %q, want 127.0.0.1", c.address)
	}
	if c.port != 7505 {
		t.Errorf("port = %d, want 7505", c.port)
	}
	if c.password != "secret" {
		t.Errorf("password = %q, want secret", c.password)
	}
	if c.conn != nil {
		t.Error("expected conn to be nil before Connect")
	}
}

// ---------------------------------------------------------------------------
// Connect
// ---------------------------------------------------------------------------

func TestUcAgOvMgmtConnectNoAuth(t *testing.T) {
	srv := &ucAgOvMgmtServer{handler: ucAgOvMgmtDefaultHandler}
	host, port := ucAgOvMgmtStartServer(t, srv)

	c := NewOpenVPNManagementClient(host, port, "")
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect returned error: %v", err)
	}
	if c.conn == nil {
		t.Error("expected conn to be set after Connect")
	}
	_ = c.Close()
}

func TestUcAgOvMgmtConnectWithAuth(t *testing.T) {
	srv := &ucAgOvMgmtServer{expectAuth: true, handler: ucAgOvMgmtDefaultHandler}
	host, port := ucAgOvMgmtStartServer(t, srv)

	c := NewOpenVPNManagementClient(host, port, "hunter2")
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect with auth returned error: %v", err)
	}
	_ = c.Close()
}

func TestUcAgOvMgmtConnectAuthFail(t *testing.T) {
	srv := &ucAgOvMgmtServer{expectAuth: true, authFail: true, handler: ucAgOvMgmtDefaultHandler}
	host, port := ucAgOvMgmtStartServer(t, srv)

	c := NewOpenVPNManagementClient(host, port, "wrong")
	err := c.Connect()
	if err == nil {
		t.Fatal("expected auth failure error, got nil")
	}
	if !strings.Contains(err.Error(), "authentication failed") {
		t.Errorf("expected authentication failed error, got: %v", err)
	}
}

func TestUcAgOvMgmtConnectDialError(t *testing.T) {
	// Port 1 on loopback is not listening -> dial fails fast.
	c := NewOpenVPNManagementClient("127.0.0.1", 1, "")
	err := c.Connect()
	if err == nil {
		t.Fatal("expected dial error for unreachable port, got nil")
	}
	if !strings.Contains(err.Error(), "failed to connect") {
		t.Errorf("expected connect error, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// SendCommand
// ---------------------------------------------------------------------------

func TestUcAgOvMgmtSendCommandNotConnected(t *testing.T) {
	c := NewOpenVPNManagementClient("127.0.0.1", 7505, "")
	_, err := c.SendCommand("version")
	if err == nil || !strings.Contains(err.Error(), "not connected") {
		t.Fatalf("expected 'not connected' error, got: %v", err)
	}
}

func TestUcAgOvMgmtSendCommandEndMarker(t *testing.T) {
	srv := &ucAgOvMgmtServer{handler: func(cmd string) string {
		return "line one\nline two\nEND\n"
	}}
	host, port := ucAgOvMgmtStartServer(t, srv)

	c := NewOpenVPNManagementClient(host, port, "")
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer c.Close()

	resp, err := c.SendCommand("anything")
	if err != nil {
		t.Fatalf("SendCommand: %v", err)
	}
	if !strings.Contains(resp, "line one") || !strings.Contains(resp, "line two") {
		t.Errorf("response missing expected lines: %q", resp)
	}
	if strings.Contains(resp, "END") {
		t.Errorf("END marker should not be in the response body: %q", resp)
	}
}

func TestUcAgOvMgmtSendCommandSuccessMarker(t *testing.T) {
	srv := &ucAgOvMgmtServer{handler: func(cmd string) string {
		return "SUCCESS: done\n"
	}}
	host, port := ucAgOvMgmtStartServer(t, srv)

	c := NewOpenVPNManagementClient(host, port, "")
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer c.Close()

	// SUCCESS is treated as an immediate terminator, so body is empty.
	resp, err := c.SendCommand("foo")
	if err != nil {
		t.Fatalf("SendCommand: %v", err)
	}
	if strings.TrimSpace(resp) != "" {
		t.Errorf("expected empty body on SUCCESS terminator, got: %q", resp)
	}
}

// ---------------------------------------------------------------------------
// GetStatus
// ---------------------------------------------------------------------------

func TestUcAgOvMgmtGetStatus(t *testing.T) {
	srv := &ucAgOvMgmtServer{handler: ucAgOvMgmtDefaultHandler}
	host, port := ucAgOvMgmtStartServer(t, srv)

	c := NewOpenVPNManagementClient(host, port, "")
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer c.Close()

	status, err := c.GetStatus()
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if len(status.Clients) != 2 {
		t.Fatalf("expected 2 clients, got %d", len(status.Clients))
	}
	alice := status.Clients[0]
	if alice.CommonName != "alice" {
		t.Errorf("client[0].CommonName = %q, want alice", alice.CommonName)
	}
	if alice.RealAddress != "1.2.3.4:5678" {
		t.Errorf("client[0].RealAddress = %q", alice.RealAddress)
	}
	if alice.VirtualAddress != "10.8.0.2" {
		t.Errorf("client[0].VirtualAddress = %q", alice.VirtualAddress)
	}
	if alice.BytesReceived != 1000 {
		t.Errorf("client[0].BytesReceived = %d, want 1000", alice.BytesReceived)
	}
	if alice.BytesSent != 2000 {
		t.Errorf("client[0].BytesSent = %d, want 2000", alice.BytesSent)
	}
	if alice.ConnectedSince != 1600000000 {
		t.Errorf("client[0].ConnectedSince = %d, want 1600000000", alice.ConnectedSince)
	}
	if len(status.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(status.Routes))
	}
	route := status.Routes[0]
	if route.VirtualAddress != "10.8.0.2" || route.CommonName != "alice" {
		t.Errorf("unexpected route: %+v", route)
	}
	if route.LastRef != 1600000001 {
		t.Errorf("route.LastRef = %d, want 1600000001", route.LastRef)
	}
}

// ---------------------------------------------------------------------------
// KillClient
// ---------------------------------------------------------------------------

func TestUcAgOvMgmtKillClientSuccess(t *testing.T) {
	srv := &ucAgOvMgmtServer{handler: ucAgOvMgmtDefaultHandler}
	host, port := ucAgOvMgmtStartServer(t, srv)

	c := NewOpenVPNManagementClient(host, port, "")
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer c.Close()

	if err := c.KillClient("alice"); err != nil {
		t.Fatalf("KillClient: %v", err)
	}
}

func TestUcAgOvMgmtKillClientFailure(t *testing.T) {
	srv := &ucAgOvMgmtServer{handler: func(cmd string) string {
		// No SUCCESS / killed token -> KillClient should report failure.
		return "ERROR: common name not found\n"
	}}
	host, port := ucAgOvMgmtStartServer(t, srv)

	c := NewOpenVPNManagementClient(host, port, "")
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer c.Close()

	err := c.KillClient("ghost")
	if err == nil {
		t.Fatal("expected failure error from KillClient, got nil")
	}
	if !strings.Contains(err.Error(), "failed to kill client") {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// GetLoadStats
// ---------------------------------------------------------------------------

func TestUcAgOvMgmtGetLoadStatsNotConnected(t *testing.T) {
	c := NewOpenVPNManagementClient("127.0.0.1", 7505, "")
	_, err := c.GetLoadStats()
	if err == nil || !strings.Contains(err.Error(), "not connected") {
		t.Fatalf("expected 'not connected' error, got: %v", err)
	}
}

func TestUcAgOvMgmtGetLoadStats(t *testing.T) {
	srv := &ucAgOvMgmtServer{handler: ucAgOvMgmtDefaultHandler}
	host, port := ucAgOvMgmtStartServer(t, srv)

	c := NewOpenVPNManagementClient(host, port, "")
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer c.Close()

	stats, err := c.GetLoadStats()
	if err != nil {
		t.Fatalf("GetLoadStats: %v", err)
	}
	if stats.NumClients != 2 {
		t.Errorf("NumClients = %d, want 2", stats.NumClients)
	}
	if stats.BytesIn != 123456 {
		t.Errorf("BytesIn = %d, want 123456", stats.BytesIn)
	}
	if stats.BytesOut != 654321 {
		t.Errorf("BytesOut = %d, want 654321", stats.BytesOut)
	}
}

// ---------------------------------------------------------------------------
// GetVersion
// ---------------------------------------------------------------------------

func TestUcAgOvMgmtGetVersion(t *testing.T) {
	srv := &ucAgOvMgmtServer{handler: ucAgOvMgmtDefaultHandler}
	host, port := ucAgOvMgmtStartServer(t, srv)

	c := NewOpenVPNManagementClient(host, port, "")
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer c.Close()

	version, err := c.GetVersion()
	if err != nil {
		t.Fatalf("GetVersion: %v", err)
	}
	if !strings.Contains(version, "OpenVPN Version") {
		t.Errorf("unexpected version string: %q", version)
	}
}

// ---------------------------------------------------------------------------
// Close (nil connection is a no-op)
// ---------------------------------------------------------------------------

func TestUcAgOvMgmtCloseNilConn(t *testing.T) {
	c := NewOpenVPNManagementClient("127.0.0.1", 7505, "")
	if err := c.Close(); err != nil {
		t.Errorf("Close on unconnected client should be nil, got: %v", err)
	}
}
