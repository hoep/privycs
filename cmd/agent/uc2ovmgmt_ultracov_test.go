package main

import (
	"bufio"
	"net"
	"strconv"
	"strings"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/openvpn_management_client.go
//
// This file's client talks to OpenVPN's management interface over a line-based
// TCP protocol (net.Conn), NOT via the swappable shell-out primitives. So the
// tests here spin up an in-process TCP fake server (127.0.0.1:0) that scripts
// the management-interface exchange. This is not root-gated and needs no live
// WebSocket / kernel state, so it exercises Connect, SendCommand, GetStatus,
// KillClient, GetLoadStats, GetVersion and Close for real.
//
// All identifiers are prefixed Uc2OvMgmt to avoid collisions. None of these
// tests use t.Parallel() (they own goroutines/connections).
// ============================================================================

// uc2OvMgmtClient starts a scripted TCP fake and returns a client pointed at it.
// The handler runs in a goroutine over the accepted connection; when it returns
// the connection is closed (buffered data is still delivered to the client).
func uc2OvMgmtClient(t *testing.T, password string, handler func(conn net.Conn, r *bufio.Reader)) *OpenVPNManagementClient {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		r := bufio.NewReader(conn)
		handler(conn, r)
		_ = conn.Close()
	}()

	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	return NewOpenVPNManagementClient(host, port, password)
}

func uc2OvMgmtBanner(conn net.Conn) {
	_, _ = conn.Write([]byte(">INFO:OpenVPN Management Interface Version 1 -- type 'help' for more info\n"))
}

// ---------------------------------------------------------------------------
// Constructor
// ---------------------------------------------------------------------------

func TestUc2OvMgmtNewClient(t *testing.T) {
	c := NewOpenVPNManagementClient("127.0.0.1", 7505, "secret")
	if c == nil {
		t.Fatal("nil client")
	}
	if c.address != "127.0.0.1" || c.port != 7505 || c.password != "secret" {
		t.Fatalf("unexpected fields: %+v", c)
	}
	if c.conn != nil {
		t.Fatal("conn should be nil before Connect")
	}
}

// ---------------------------------------------------------------------------
// Connect
// ---------------------------------------------------------------------------

func TestUc2OvMgmtConnectNoAuth(t *testing.T) {
	c := uc2OvMgmtClient(t, "", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if c.conn == nil || c.reader == nil {
		t.Fatal("conn/reader not set after Connect")
	}
	_ = c.Close()
}

func TestUc2OvMgmtConnectWithAuthSuccess(t *testing.T) {
	got := make(chan string, 1)
	c := uc2OvMgmtClient(t, "hunter2", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
		pw, _ := r.ReadString('\n')
		got <- strings.TrimSpace(pw)
		_, _ = conn.Write([]byte("SUCCESS: password is correct\n"))
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if pw := <-got; pw != "hunter2" {
		t.Fatalf("server received password %q, want hunter2", pw)
	}
	_ = c.Close()
}

func TestUc2OvMgmtConnectWithAuthFail(t *testing.T) {
	c := uc2OvMgmtClient(t, "wrong", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
		_, _ = r.ReadString('\n')
		_, _ = conn.Write([]byte("ERROR: bad password\n"))
	})
	err := c.Connect()
	if err == nil || !strings.Contains(err.Error(), "authentication failed") {
		t.Fatalf("want authentication failed error, got %v", err)
	}
}

func TestUc2OvMgmtConnectBannerReadError(t *testing.T) {
	// Server closes immediately without sending a banner.
	c := uc2OvMgmtClient(t, "", func(conn net.Conn, r *bufio.Reader) {
		_ = conn.Close()
	})
	err := c.Connect()
	if err == nil || !strings.Contains(err.Error(), "failed to read banner") {
		t.Fatalf("want banner read error, got %v", err)
	}
}

func TestUc2OvMgmtConnectDialError(t *testing.T) {
	// Reserve then release a port so nothing is listening -> connection refused.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	_, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	_ = ln.Close()

	c := NewOpenVPNManagementClient("127.0.0.1", port, "")
	if err := c.Connect(); err == nil {
		t.Fatal("expected dial error, got nil")
	}
}

// ---------------------------------------------------------------------------
// SendCommand
// ---------------------------------------------------------------------------

func TestUc2OvMgmtSendCommandNotConnected(t *testing.T) {
	c := NewOpenVPNManagementClient("127.0.0.1", 7505, "")
	_, err := c.SendCommand("status")
	if err == nil || !strings.Contains(err.Error(), "not connected") {
		t.Fatalf("want not connected, got %v", err)
	}
}

func TestUc2OvMgmtSendCommandEndMarker(t *testing.T) {
	c := uc2OvMgmtClient(t, "", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
		_, _ = r.ReadString('\n') // command
		_, _ = conn.Write([]byte("line1\nline2\nEND\n"))
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	resp, err := c.SendCommand("anything")
	if err != nil {
		t.Fatalf("SendCommand: %v", err)
	}
	if resp != "line1\nline2\n" {
		t.Fatalf("resp = %q", resp)
	}
}

func TestUc2OvMgmtSendCommandSuccessMarker(t *testing.T) {
	c := uc2OvMgmtClient(t, "", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
		_, _ = r.ReadString('\n')
		_, _ = conn.Write([]byte("payload\nSUCCESS: done\n"))
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	resp, err := c.SendCommand("go")
	if err != nil {
		t.Fatalf("SendCommand: %v", err)
	}
	if resp != "payload\n" {
		t.Fatalf("resp = %q (SUCCESS terminator should be excluded)", resp)
	}
}

func TestUc2OvMgmtSendCommandErrorMarker(t *testing.T) {
	c := uc2OvMgmtClient(t, "", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
		_, _ = r.ReadString('\n')
		_, _ = conn.Write([]byte("ERROR: unknown command\n"))
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	resp, err := c.SendCommand("bogus")
	if err != nil {
		t.Fatalf("SendCommand: %v", err)
	}
	if resp != "" {
		t.Fatalf("resp = %q, want empty (ERROR terminator)", resp)
	}
}

func TestUc2OvMgmtSendCommandReadError(t *testing.T) {
	// Server closes after banner without answering the command -> read error.
	c := uc2OvMgmtClient(t, "", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
		_, _ = r.ReadString('\n')
		_ = conn.Close()
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	_, err := c.SendCommand("status")
	if err == nil || !strings.Contains(err.Error(), "failed to read response") {
		t.Fatalf("want read response error, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// GetStatus
// ---------------------------------------------------------------------------

func TestUc2OvMgmtGetStatus(t *testing.T) {
	c := uc2OvMgmtClient(t, "", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
		cmd, _ := r.ReadString('\n')
		if strings.TrimSpace(cmd) != "status 2" {
			t.Errorf("server got command %q, want 'status 2'", strings.TrimSpace(cmd))
		}
		var b strings.Builder
		// Valid client (>=9 fields).
		b.WriteString("CLIENT_LIST,client1,1.2.3.4:5678,10.8.0.2,,1024,2048,Wed Jul 1,1700000000\n")
		// Too-few fields -> skipped.
		b.WriteString("CLIENT_LIST,short,1.2.3.4\n")
		// Valid route (>=6 fields).
		b.WriteString("ROUTING_TABLE,10.8.0.2,client1,1.2.3.4:5678,Wed Jul 1,1700000001\n")
		// Line with <2 parts -> skipped.
		b.WriteString("HEADER\n")
		b.WriteString("END\n")
		_, _ = conn.Write([]byte(b.String()))
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	st, err := c.GetStatus()
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if len(st.Clients) != 1 {
		t.Fatalf("clients = %d, want 1", len(st.Clients))
	}
	cl := st.Clients[0]
	if cl.CommonName != "client1" || cl.RealAddress != "1.2.3.4:5678" || cl.VirtualAddress != "10.8.0.2" {
		t.Fatalf("client fields wrong: %+v", cl)
	}
	if cl.BytesReceived != 1024 || cl.BytesSent != 2048 || cl.ConnectedSince != 1700000000 {
		t.Fatalf("client numerics wrong: %+v", cl)
	}
	if len(st.Routes) != 1 {
		t.Fatalf("routes = %d, want 1", len(st.Routes))
	}
	rt := st.Routes[0]
	if rt.VirtualAddress != "10.8.0.2" || rt.CommonName != "client1" || rt.LastRef != 1700000001 {
		t.Fatalf("route fields wrong: %+v", rt)
	}
}

func TestUc2OvMgmtGetStatusCommandError(t *testing.T) {
	c := NewOpenVPNManagementClient("127.0.0.1", 7505, "")
	if _, err := c.GetStatus(); err == nil {
		t.Fatal("expected error when not connected")
	}
}

// ---------------------------------------------------------------------------
// KillClient
// ---------------------------------------------------------------------------

func TestUc2OvMgmtKillClientSuccess(t *testing.T) {
	c := uc2OvMgmtClient(t, "", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
		cmd, _ := r.ReadString('\n')
		if strings.TrimSpace(cmd) != "kill client1" {
			t.Errorf("server got %q, want 'kill client1'", strings.TrimSpace(cmd))
		}
		// A non-terminator line containing "killed", then END.
		_, _ = conn.Write([]byte("common name 'client1' found, 1 client(s) killed\nEND\n"))
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if err := c.KillClient("client1"); err != nil {
		t.Fatalf("KillClient: %v", err)
	}
}

func TestUc2OvMgmtKillClientFailure(t *testing.T) {
	c := uc2OvMgmtClient(t, "", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
		_, _ = r.ReadString('\n')
		// Empty body (only a terminator) -> KillClient can't confirm.
		_, _ = conn.Write([]byte("END\n"))
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	err := c.KillClient("ghost")
	if err == nil || !strings.Contains(err.Error(), "failed to kill client") {
		t.Fatalf("want failed to kill client, got %v", err)
	}
}

func TestUc2OvMgmtKillClientCommandError(t *testing.T) {
	c := NewOpenVPNManagementClient("127.0.0.1", 7505, "")
	if err := c.KillClient("x"); err == nil {
		t.Fatal("expected error when not connected")
	}
}

// ---------------------------------------------------------------------------
// GetLoadStats
// ---------------------------------------------------------------------------

func TestUc2OvMgmtGetLoadStats(t *testing.T) {
	c := uc2OvMgmtClient(t, "", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
		cmd, _ := r.ReadString('\n')
		if strings.TrimSpace(cmd) != "load-stats" {
			t.Errorf("server got %q, want 'load-stats'", strings.TrimSpace(cmd))
		}
		_, _ = conn.Write([]byte("SUCCESS: nclients=3,bytesin=111111,bytesout=222222\n"))
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	stats, err := c.GetLoadStats()
	if err != nil {
		t.Fatalf("GetLoadStats: %v", err)
	}
	if stats.NumClients != 3 || stats.BytesIn != 111111 || stats.BytesOut != 222222 {
		t.Fatalf("stats wrong: %+v", stats)
	}
}

func TestUc2OvMgmtGetLoadStatsNoSuccess(t *testing.T) {
	c := uc2OvMgmtClient(t, "", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
		_, _ = r.ReadString('\n')
		_, _ = conn.Write([]byte("ERROR: no stats\n"))
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	stats, err := c.GetLoadStats()
	if err != nil {
		t.Fatalf("GetLoadStats: %v", err)
	}
	if stats.NumClients != 0 || stats.BytesIn != 0 || stats.BytesOut != 0 {
		t.Fatalf("expected zero stats on non-SUCCESS line, got %+v", stats)
	}
}

func TestUc2OvMgmtGetLoadStatsNotConnected(t *testing.T) {
	c := NewOpenVPNManagementClient("127.0.0.1", 7505, "")
	if _, err := c.GetLoadStats(); err == nil || !strings.Contains(err.Error(), "not connected") {
		t.Fatalf("want not connected, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// GetVersion
// ---------------------------------------------------------------------------

func TestUc2OvMgmtGetVersion(t *testing.T) {
	c := uc2OvMgmtClient(t, "", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
		cmd, _ := r.ReadString('\n')
		if strings.TrimSpace(cmd) != "version" {
			t.Errorf("server got %q, want 'version'", strings.TrimSpace(cmd))
		}
		_, _ = conn.Write([]byte("OpenVPN Version: OpenVPN 2.6.8 x86_64-pc-linux-gnu\nManagement Version: 5\nEND\n"))
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	v, err := c.GetVersion()
	if err != nil {
		t.Fatalf("GetVersion: %v", err)
	}
	if v != "OpenVPN Version: OpenVPN 2.6.8 x86_64-pc-linux-gnu" {
		t.Fatalf("version = %q", v)
	}
}

func TestUc2OvMgmtGetVersionCommandError(t *testing.T) {
	c := NewOpenVPNManagementClient("127.0.0.1", 7505, "")
	if _, err := c.GetVersion(); err == nil {
		t.Fatal("expected error when not connected")
	}
}

// ---------------------------------------------------------------------------
// Close
// ---------------------------------------------------------------------------

func TestUc2OvMgmtCloseNilConn(t *testing.T) {
	c := NewOpenVPNManagementClient("127.0.0.1", 7505, "")
	if err := c.Close(); err != nil {
		t.Fatalf("Close on unconnected client: %v", err)
	}
}

func TestUc2OvMgmtCloseConnected(t *testing.T) {
	c := uc2OvMgmtClient(t, "", func(conn net.Conn, r *bufio.Reader) {
		uc2OvMgmtBanner(conn)
		_, _ = r.ReadString('\n') // drain the quit command
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}
