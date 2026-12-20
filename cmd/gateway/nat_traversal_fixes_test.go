package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func ptrBool(v bool) *bool { return &v }

func natDefaults() *NATTraversalConfig {
	return &NATTraversalConfig{
		NATTraversalSTUNConfig: NATTraversalSTUNConfig{STUNEnabled: true, STUNPort: 3478},
		NATTraversalTURNConfig: NATTraversalTURNConfig{
			TURNEnabled: true, TURNRelayPortMin: 49152, TURNRelayPortMax: 65535,
			TURNTLSPort: 5349, TURNMaxAllocations: 500, TURNCredentialTTLSeconds: 86400,
		},
	}
}

func TestValidateNATConfig(t *testing.T) {
	cases := []struct {
		name string
		req  NATTraversalConfigUpdateRequest
		want string // substring; "" = valid
	}{
		{"valid", NATTraversalConfigUpdateRequest{STUNPort: ptrInt(3478)}, ""},
		{"stun port", NATTraversalConfigUpdateRequest{STUNPort: ptrInt(0)}, "STUN port"},
		{"tls port", NATTraversalConfigUpdateRequest{TURNTLSPort: ptrInt(70000)}, "TLS port must be between"},
		{"relay below 1024", NATTraversalConfigUpdateRequest{TURNRelayPortMin: ptrInt(500)}, "Relay ports"},
		{"relay min above stored max", NATTraversalConfigUpdateRequest{TURNRelayPortMin: ptrInt(65535)}, "min must be less"},
		{"stun inside relay range", NATTraversalConfigUpdateRequest{STUNPort: ptrInt(50000)}, "outside the relay"},
		{"tls equals stun", NATTraversalConfigUpdateRequest{TURNTLSPort: ptrInt(3478)}, "differ"},
		{"ttl", NATTraversalConfigUpdateRequest{TURNCredentialTTLSeconds: ptrInt(10)}, "TTL"},
		{"allocations", NATTraversalConfigUpdateRequest{TURNMaxAllocations: ptrInt(0)}, "allocations"},
		{"external ip", NATTraversalConfigUpdateRequest{TURNExternalIP: ptrStr("not-an-ip")}, "External IP"},
		{"external ipv6", NATTraversalConfigUpdateRequest{TURNExternalIP: ptrStr("2001:db8::1")}, "IPv4"},
		{"hostname ip", NATTraversalConfigUpdateRequest{TURNTLSHostname: ptrStr("203.0.113.7")}, "DNS name"},
		{"hostname wildcard", NATTraversalConfigUpdateRequest{TURNTLSHostname: ptrStr("*.example.com")}, "DNS name"},
		{"tls without hostname", NATTraversalConfigUpdateRequest{TURNTLSEnabled: ptrBool(true)}, "needs a TLS hostname"},
		{"tls with hostname", NATTraversalConfigUpdateRequest{TURNTLSEnabled: ptrBool(true), TURNTLSHostname: ptrStr(" Turn.Example.COM ")}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := c.req
			got := validateNATConfigValues(&req)
			if got == "" {
				got = validateNATConfigUpdate(&req, natDefaults())
			}
			if c.want == "" && got != "" {
				t.Fatalf("want valid, got %q", got)
			}
			if c.want != "" && !strings.Contains(got, c.want) {
				t.Fatalf("want %q, got %q", c.want, got)
			}
		})
	}
	req := NATTraversalConfigUpdateRequest{TURNTLSHostname: ptrStr(" Turn.Example.COM ")}
	if validateNATConfigUpdate(&req, natDefaults()) != "" || *req.TURNTLSHostname != "turn.example.com" {
		t.Errorf("hostname not normalised: %q", *req.TURNTLSHostname)
	}
}

func TestNATServer_TURNOffRefusesAuth(t *testing.T) {
	s := NewNATTraversalServer(NATTraversalConfig{}, nil)
	s.turnEnabled.Store(false)
	// credSvc is nil: the switched-off check must come first.
	key, ok := s.authenticate("user", "privycs", nil, "")
	if ok || key != nil {
		t.Fatal("TURN switched off must refuse every TURN request")
	}
}

func TestNATServer_AllocationLimit(t *testing.T) {
	s := NewNATTraversalServer(NATTraversalConfig{}, nil)
	s.maxAllocations.Store(2)
	if !s.allowAllocation(1) {
		t.Error("1 of 2 must be allowed")
	}
	if s.allowAllocation(2) {
		t.Error("limit reached must refuse")
	}
	s.maxAllocations.Store(0)
	if !s.allowAllocation(1000) {
		t.Error("0 = no limit")
	}
}

func TestNATServer_ReloadStartsStoppedServerAndReportsErrors(t *testing.T) {
	cfg := NATTraversalConfig{NATTraversalSTUNConfig: NATTraversalSTUNConfig{STUNEnabled: true, STUNPort: 0}}
	cfg.TURNExternalIP = "not-an-ip"
	s := NewNATTraversalServer(NATTraversalConfig{}, nil) // not running: both off
	err := s.Reload(cfg)
	if err == nil || !strings.Contains(err.Error(), "invalid TURN external IP") {
		t.Fatalf("Reload of a stopped server must start it and return its error, got %v", err)
	}
	if s.IsRunning() {
		t.Error("server must not report running after a failed start")
	}
}

func TestNATServer_ReloadAppliesLimitAndSwitchLive(t *testing.T) {
	s := NewNATTraversalServer(NATTraversalConfig{}, nil)
	cfg := NATTraversalConfig{}
	cfg.TURNEnabled = false
	cfg.TURNMaxAllocations = 7
	_ = s.Reload(cfg) // both off: Start returns early
	if s.maxAllocations.Load() != 7 || s.turnEnabled.Load() {
		t.Errorf("limit %d enabled %v", s.maxAllocations.Load(), s.turnEnabled.Load())
	}
}

// selfSigned returns PEM cert and key for host, valid from nb to na.
func selfSigned(t *testing.T, host string, nb, na time.Time) ([]byte, []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: host},
		DNSNames: []string{host}, NotBefore: nb, NotAfter: na,
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	kder, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kder})
}

func TestCertificateForHost(t *testing.T) {
	now := time.Now()
	c, k := selfSigned(t, "turn.example.com", now.Add(-time.Hour), now.Add(time.Hour))
	if _, err := certificateForHost(c, k, "turn.example.com"); err != nil {
		t.Fatalf("valid cert rejected: %v", err)
	}
	if _, err := certificateForHost(c, k, "other.example.com"); err == nil {
		t.Error("cert for another host accepted")
	}
	c2, k2 := selfSigned(t, "turn.example.com", now.Add(-2*time.Hour), now.Add(-time.Hour))
	if _, err := certificateForHost(c2, k2, "turn.example.com"); err == nil {
		t.Error("expired cert accepted")
	}
}

func TestLoadLetsEncryptCertificate_RefusedUnderTest(t *testing.T) {
	if _, err := loadLetsEncryptCertificate("turn.example.com"); err == nil {
		t.Fatal("must not read /etc/letsencrypt under go test")
	}
}

func TestNATServer_TLSListenerServesCertificate(t *testing.T) {
	now := time.Now()
	c, k := selfSigned(t, "turn.example.com", now.Add(-time.Hour), now.Add(time.Hour))
	orig := turnTLSCertLoader
	turnTLSCertLoader = func(host string) (*tls.Certificate, error) { return certificateForHost(c, k, host) }
	t.Cleanup(func() { turnTLSCertLoader = orig })

	s := NewNATTraversalServer(NATTraversalConfig{}, nil)
	s.config.TURNTLSHostname = "turn.example.com"
	s.config.TURNTLSPort = 0
	l, err := s.openTLSListener()
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		conn, aerr := l.Accept()
		if aerr == nil {
			_ = conn.(*tls.Conn).Handshake()
			_ = conn.Close()
		}
	}()
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(c)
	port := l.Addr().(*net.TCPAddr).Port
	conn, err := tls.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), &tls.Config{RootCAs: pool, ServerName: "turn.example.com", MinVersion: tls.VersionTLS12})
	if err != nil {
		t.Fatalf("TLS handshake over IPv4 failed: %v", err)
	}
	_ = conn.Close()
	// The listener must take IPv6 too, where the host has it.
	if v6, lerr := net.Listen("tcp6", "[::1]:0"); lerr == nil {
		_ = v6.Close()
		go func() {
			if c, aerr := l.Accept(); aerr == nil {
				_ = c.(*tls.Conn).Handshake()
				_ = c.Close()
			}
		}()
		conn6, err := tls.Dial("tcp", net.JoinHostPort("::1", strconv.Itoa(port)), &tls.Config{RootCAs: pool, ServerName: "turn.example.com", MinVersion: tls.VersionTLS12})
		if err != nil {
			t.Fatalf("TLS handshake over IPv6 failed: %v", err)
		}
		_ = conn6.Close()
	}
}

func TestNATServer_TLSWithoutHostnameReportsWhy(t *testing.T) {
	s := NewNATTraversalServer(NATTraversalConfig{}, nil)
	if _, err := s.openTLSListener(); err == nil || !strings.Contains(err.Error(), "hostname") {
		t.Fatalf("want a hostname error, got %v", err)
	}
}

// Clients must get the gateway's relay address for STUN/TURN, and the
// agent's endpoint only for the agent's TCP tunnel.
func TestBuildNATTraversalInfo_UsesGatewayRelayAddress(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}
	now := time.Now()
	mock.ExpectQuery(`FROM nat_traversal_config`).WillReturnRows(sqlmock.NewRows(natTraversalConfigCols).AddRow(
		1, true, 3478, true, 49152, 65535, true, 5349, "203.0.113.7", "", 500, 86400, "", now, now))
	mock.ExpectQuery(`SELECT value FROM system_config`).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("turn.example.com"))

	info := g.buildNATTraversalInfo(context.Background(), "agent-1", "peer-1", "agent.example.com")
	if info == nil {
		t.Fatal("nil info")
	}
	if info.STUNServer != "203.0.113.7:3478" || info.TURNServer != "203.0.113.7:3478" {
		t.Errorf("STUN/TURN must point at the gateway relay address: %+v", info)
	}
	// No NAT server running here, so no TLS listener: nothing to announce.
	if info.TURNSServer != "" {
		t.Errorf("turns announced without a running TLS listener: %q", info.TURNSServer)
	}
}
