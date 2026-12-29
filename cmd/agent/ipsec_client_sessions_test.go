package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Two clients share the interface's connection name; one of them holds two
// SAs (IPv4 and IPv6 transport), and one is on another interface.
const twoClientsListSAs = `ipsShield1: #750, ESTABLISHED, IKEv2, 0a_i 0b_r*
  local  'vpn.example.com' @ 192.0.2.1[4500]
  remote 'alice@vpn.example.com' @ 198.51.100.7[4500] [10.9.0.2 fd00:9::2]
  AES_GCM_16-256/PRF_HMAC_SHA2_384/ECP_384
  ipsShield1-child: #335, reqid 2, INSTALLED, TUNNEL, ESP:AES_GCM_16-256
    in  c107b80f,    922 bytes,     6 packets,  4615s ago
    local  0.0.0.0/0
    remote 10.9.0.2/32
ipsShield1: #751, ESTABLISHED, IKEv2, 1a_i 1b_r*
  local  'vpn.example.com' @ 2001:db8::1[4500]
  remote 'alice@vpn.example.com' @ 2001:db8::7[4500] [10.9.0.3]
ipsShield1: #752, ESTABLISHED, IKEv2, 2a_i 2b_r*
  local  'vpn.example.com' @ 192.0.2.1[4500]
  remote 'O=Privycs, CN=bob' @ 198.51.100.8[4500] [10.9.0.4]
ipsMobile1: #753, ESTABLISHED, IKEv2, 3a_i 3b_r*
  local  'vpn.example.com' @ 192.0.2.1[4500]
  remote 'alice@vpn.example.com' @ 198.51.100.9[4500] [10.8.0.2]
`

func sessionIDs(sessions []ikeSession) []string {
	var ids []string
	for _, s := range sessions {
		ids = append(ids, s.UniqueID)
	}
	return ids
}

func TestSessionsOfClient(t *testing.T) {
	sessions := parseIKESessions(twoClientsListSAs)
	if len(sessions) != 4 {
		t.Fatalf("want 4 sessions, got %d", len(sessions))
	}
	for name, tc := range map[string]struct {
		client ipsecClientMatch
		want   []string
	}{
		"by identity, every session of it": {ipsecClientMatch{Identities: []string{"Alice@vpn.example.com"}}, []string{"750", "751"}},
		"by the certificate's name":        {ipsecClientMatch{Identities: []string{"bob@vpn.example.com"}, CommonName: "bob"}, []string{"752"}},
		"address when no identity matches": {ipsecClientMatch{Identities: []string{"carol"}, VirtualIPs: []string{"fd00:9::2"}}, []string{"750"}},
		"identity beats a stale address":   {ipsecClientMatch{CommonName: "bob", VirtualIPs: []string{"10.9.0.2"}}, []string{"752"}},
		"not connected":                    {ipsecClientMatch{Identities: []string{"carol"}}, nil},
	} {
		if got := sessionIDs(sessionsOfClient(sessions, "ipsShield1", tc.client)); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}

// The interface name alone would end the sessions of every client on it.
func TestIPSecTerminateCommand_NeedsTheClient(t *testing.T) {
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	w := &WebSocketAgent{}
	res := w.ipsecTerminateCommand(map[string]interface{}{"interface_name": "ipsShield1", "connection_name": "alice"})
	if res.Success || !strings.Contains(res.Error, "identity") {
		t.Fatalf("a terminate without the client must be refused, got %+v", res)
	}
	if res := w.terminateIPSecSACommand(map[string]interface{}{"interface_name": "ipsShield1"}); res.Success {
		t.Fatal("expiry without the client must be refused")
	}
	if res := w.ipsecTerminateCommand(map[string]interface{}{"interface_name": "ipsShield1", "identities": []interface{}{"alice"}}); !res.Success {
		t.Fatalf("a client without a session is success, got %+v", res)
	}
}

func ipsecTestCRL(t *testing.T, next time.Time, serials ...int64) *x509.RevocationList {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ca := &x509.Certificate{Subject: pkix.Name{CommonName: "test CA"}, SubjectKeyId: []byte{1}, KeyUsage: x509.KeyUsageCRLSign}
	tmpl := &x509.RevocationList{Number: big.NewInt(1), ThisUpdate: time.Now(), NextUpdate: next}
	for _, s := range serials {
		tmpl.RevokedCertificateEntries = append(tmpl.RevokedCertificateEntries, x509.RevocationListEntry{SerialNumber: big.NewInt(s), RevocationTime: time.Now()})
	}
	der, err := x509.CreateRevocationList(rand.Reader, tmpl, ca, key)
	if err != nil {
		t.Fatal(err)
	}
	list, err := x509.ParseRevocationList(der)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestCRLNeedsUpdate(t *testing.T) {
	now := time.Now()
	year := now.Add(365 * 24 * time.Hour)
	empty := ipsecTestCRL(t, year)
	one := ipsecTestCRL(t, year, 5)
	two := ipsecTestCRL(t, year, 5, 6)
	twoAgain := ipsecTestCRL(t, year, 6, 5)
	soon := ipsecTestCRL(t, now.Add(24*time.Hour), 5)
	for name, tc := range map[string]struct {
		current, next *x509.RevocationList
		want          bool
	}{
		"nothing installed, nothing revoked": {nil, empty, false},
		"nothing installed":                  {nil, one, true},
		"one more":                           {one, two, true},
		"same set, other order":              {two, twoAgain, false},
		"last one allowed again":             {one, empty, true},
		"runs out soon":                      {soon, one, true},
	} {
		if got := crlNeedsUpdate(tc.current, tc.next, now); got != tc.want {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}

func TestIPSecLoadCRLCommand_RefusesBadInput(t *testing.T) {
	w := &WebSocketAgent{}
	for name, args := range map[string]map[string]interface{}{
		"path in the name": {"name": "../x", "crl_pem": "x"},
		"not a list":       {"name": "privycs-ca", "crl_pem": "-----BEGIN X-----"},
	} {
		if w.ipsecLoadCRLCommand(args).Success {
			t.Errorf("%s must be refused", name)
		}
	}
}

// A session ended on purpose is forgotten at once: the client's next one must
// be reported as a new connection.
func TestReportIPSecSessionEnded(t *testing.T) {
	alice := &ipsecSAState{ConnectionName: "ips0", RemoteID: "alice"}
	bob := &ipsecSAState{ConnectionName: "ips0", RemoteID: "bob"}
	elsewhere := &ipsecSAState{ConnectionName: "ips1", RemoteID: "alice"}
	w := &WebSocketAgent{}
	w.reportIPSecSessionEnded(ikeSession{Connection: "ips0", RemoteID: "alice"}) // no monitor yet
	m := &ipsecSAMonitor{agent: w,
		known:              map[string]*ipsecSAState{"ips0:alice": alice, "ips0:bob": bob, "ips1:alice": elsewhere},
		pendingDisconnects: map[string]*pendingDisconnect{"ips0:bob": {SA: bob}},
	}
	w.ipsecSAMon = m
	w.reportIPSecSessionEnded(ikeSession{Connection: "ips0", RemoteID: "alice"})
	if len(m.known) != 2 || m.known["ips0:alice"] != nil || len(m.pendingDisconnects) != 1 {
		t.Errorf("after alice: %v, pending %v", m.known, m.pendingDisconnects)
	}
	w.reportIPSecSessionEnded(ikeSession{Connection: "ips0", RemoteID: "bob"})
	if len(m.known) != 1 || m.known["ips1:alice"] == nil || len(m.pendingDisconnects) != 0 {
		t.Errorf("after bob: %v, pending %v", m.known, m.pendingDisconnects)
	}
}

const companionListSAs = `ipsShield1: #1, ESTABLISHED, IKEv2, 0a_i 0b_r*
  remote 'alice' @ 198.51.100.7[4500] [10.9.0.2]
ipsShield1-eap: #2, ESTABLISHED, IKEv2, 0a_i 0b_r*
  remote 'laptop' @ 198.51.100.7[4500] EAP: 'laptop' [10.9.0.3]
ipsShield1-bypass-bob: #3, ESTABLISHED, IKEv2, 0a_i 0b_r*
  remote 'bob' @ 198.51.100.7[4500] [10.9.0.4]
ipsShield10: #4, ESTABLISHED, IKEv2, 0a_i 0b_r*
  remote 'bob' @ 198.51.100.7[4500] [10.7.0.4]
`

// Devices with EAP and clients with bypass networks are not on the
// interface's own connection; their sessions have to be found all the same.
func TestSessionsOnCompanionConnections(t *testing.T) {
	sessions := parseIKESessions(companionListSAs)
	for identity, want := range map[string]string{"alice": "1", "laptop": "2", "bob": "3"} {
		got := sessionIDs(sessionsOfClient(sessions, "ipsShield1", ipsecClientMatch{Identities: []string{identity}}))
		if !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("%s: %v, want %s", identity, got, want)
		}
	}
}

func TestEndCompanionSessions(t *testing.T) {
	origExec, origRead := execCommand, readFileWithSudo
	t.Cleanup(func() { execCommand, readFileWithSudo = origExec, origRead })
	var ended []string
	execCommand = func(name string, args ...string) *exec.Cmd {
		if args[0] == "--list-sas" {
			return exec.Command("printf", "%s", companionListSAs)
		}
		ended = append(ended, args[2])
		return exec.Command("true")
	}
	var ownInterface bool
	readFileWithSudo = func(path string) ([]byte, error) {
		if ownInterface && strings.HasSuffix(path, "/ipsShield1-eap.conf") {
			return []byte("x"), nil
		}
		return nil, errors.New("no such file")
	}
	endCompanionSessions("ipsShield1")
	if !reflect.DeepEqual(ended, []string{"2", "3"}) {
		t.Errorf("ended %v", ended)
	}
	ended, ownInterface = nil, true
	endCompanionSessions("ipsShield1")
	if !reflect.DeepEqual(ended, []string{"3"}) {
		t.Errorf("with an interface named ipsShield1-eap: ended %v", ended)
	}
}
