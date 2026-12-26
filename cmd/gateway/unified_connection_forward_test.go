package main

import (
	"bufio"
	"net"
	"net/mail"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestWireGuardPeerFromUnified(t *testing.T) {
	keepalive := 25
	got, err := wireGuardPeerFromUnified(CreateUnifiedConnectionRequest{
		ConnectionName: "phone", PublicKey: strp("K"), PersistentKeepalive: &keepalive,
		AllowedIPs:     strp("10.8.0.5/32, fd00::5/128, 192.168.7.0/24"),
		ProtocolConfig: map[string]interface{}{"preshared_key": "P", "user_id": "u1"},
	}, "server")
	if err != nil {
		t.Fatal(err)
	}
	if got.PeerName != "phone" || got.PublicKey != "K" || got.PresharedKey != "P" || got.PersistentKeepalive != 25 ||
		got.WgInterfaceIP != "10.8.0.5/32" || got.WgInterfaceIPv6 != "fd00::5/128" || got.PeerNetworks != "192.168.7.0/24" ||
		got.TunnelType != "full" || got.UserID == nil || *got.UserID != "u1" {
		t.Errorf("mapped to %+v", got)
	}

	got, err = wireGuardPeerFromUnified(CreateUnifiedConnectionRequest{ConnectionName: "a", PublicKey: strp("K"),
		ProtocolConfig: map[string]interface{}{"wg_interface_ip": "10.8.0.6", "server_networks": "10.1.0.0/16"}}, "server")
	if err != nil || got.TunnelType != "split" || got.WgInterfaceIP != "10.8.0.6" {
		t.Errorf("split tunnel: %+v, %v", got, err)
	}

	// An exit routes everything: 0.0.0.0/0 is no network behind a client.
	got, err = wireGuardPeerFromUnified(CreateUnifiedConnectionRequest{ConnectionName: "x", PublicKey: strp("K"),
		AllowedIPs: strp("0.0.0.0/0")}, "overlay_providers")
	if err != nil || got.PeerNetworks != "" || got.TunnelType != "" {
		t.Errorf("exit: %+v, %v", got, err)
	}
}

func TestUnifiedConnection_RefusesWhatItDoesNotStore(t *testing.T) {
	provider := 3
	for name, req := range map[string]CreateUnifiedConnectionRequest{
		"unknown field": {PublicKey: strp("K"), ProtocolConfig: map[string]interface{}{"ccd_config": "x"}},
		"provider":      {PublicKey: strp("K"), RoutingProviderPeerID: &provider},
		"policy":        {PublicKey: strp("K"), RoutingPolicy: strp("geo")},
	} {
		if _, err := wireGuardPeerFromUnified(req, "server"); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	got, err := wireGuardPeerFromUnified(CreateUnifiedConnectionRequest{PublicKey: strp("K"), RoutingPolicy: strp("geo")}, "overlay_clients")
	if err != nil || got.RoutingPolicy != "geo" {
		t.Errorf("policy of an overlay client: %+v, %v", got, err)
	}
}

func TestWireGuardUpdateFromUnified(t *testing.T) {
	got, err := wireGuardUpdateFromUnified(UpdateUnifiedConnectionRequest{ConnectionName: strp("new")}, "server")
	if err != nil || !reflect.DeepEqual(got, map[string]interface{}{"peer_name": "new"}) {
		t.Errorf("only the name: %v, %v", got, err)
	}
	got, err = wireGuardUpdateFromUnified(UpdateUnifiedConnectionRequest{AllowedIPs: strp("10.8.0.5/32,192.168.7.0/24")}, "server")
	if err != nil || !reflect.DeepEqual(got, map[string]interface{}{
		"allowed_ips": []string{"10.8.0.5/32"}, "peer_networks": "192.168.7.0/24"}) {
		t.Errorf("addresses: %v, %v", got, err)
	}
	if _, err := wireGuardUpdateFromUnified(UpdateUnifiedConnectionRequest{AllowedIPs: strp("192.168.7.0/24")}, "server"); err == nil {
		t.Error("a client without its own address was accepted")
	}
}

func TestBuildEmailMessage_DateMessageIDAndRecipientName(t *testing.T) {
	msg, err := (&EmailService{}).buildEmailMessage(
		&EmailQueueItem{ToEmail: "to@example.com", ToName: "Jürgen", Subject: "s", TextContent: "b"},
		&SMTPConfiguration{FromEmail: "from@example.com", FromName: "Privycs"})
	if err != nil {
		t.Fatal(err)
	}
	m, err := mail.ReadMessage(strings.NewReader(msg))
	if err != nil {
		t.Fatal(err)
	}
	if d, err := m.Header.Date(); err != nil || time.Since(d) > time.Minute {
		t.Errorf("Date: %v, %v", d, err)
	}
	if id := m.Header.Get("Message-ID"); !strings.HasSuffix(id, "@example.com>") || !strings.HasPrefix(id, "<") {
		t.Errorf("Message-ID: %q", id)
	}
	to, err := m.Header.AddressList("To")
	if err != nil || len(to) != 1 || to[0].Address != "to@example.com" || to[0].Name != "Jürgen" {
		t.Errorf("To: %v, %v", to, err)
	}
}

// The console stores STARTTLS in capitals. The connection test compared with
// small letters and went on without encryption, so it failed for every server
// with a sign-in.
func TestSMTPConnectionTest_UsesStartTLS(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	commands := make(chan string, 10)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_, _ = conn.Write([]byte("220 test\r\n"))
		lines := bufio.NewScanner(conn)
		for lines.Scan() {
			commands <- lines.Text()
			if strings.HasPrefix(lines.Text(), "STARTTLS") {
				_, _ = conn.Write([]byte("454 not now\r\n"))
				continue
			}
			_, _ = conn.Write([]byte("250-test\r\n250 STARTTLS\r\n"))
		}
	}()
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	n, _ := strconv.Atoi(port)
	err = (&EmailService{}).testSMTPConnection(&SMTPConfiguration{SMTPHost: host, SMTPPort: n, SecurityType: "STARTTLS", ConnectionTimeout: 5})
	if err == nil || !strings.Contains(err.Error(), "failed to start TLS") {
		t.Errorf("connection test: %v", err)
	}
	if first := <-commands; !strings.HasPrefix(first, "EHLO") {
		t.Errorf("first command: %q", first)
	}
	if second := <-commands; second != "STARTTLS" {
		t.Errorf("second command: %q, want STARTTLS", second)
	}
}
