//go:build integration

package main

// Automatic renewal: the certificate a device holds stays valid, and is refused
// together with the new one once the device loses its access.

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
)

func renewalTestGateway(t *testing.T) (*Gateway, *sql.DB) {
	t.Helper()
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agentKeyManager = NewAgentKeyManager(func() *sql.DB { return db }, "cert-renewal-test")
	g.unifiedVPNRepo = NewUnifiedVPNRepository(db)
	g.commandTracker = NewCommandTracker(db)
	g.agents = map[string]*AgentConnection{}
	return g, db
}

func renewalCall(t *testing.T, h http.HandlerFunc, id int, body string) map[string]interface{} {
	t.Helper()
	r := mux.SetURLVars(httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body)), map[string]string{"id": strconv.Itoa(id), "protocol": "ipsec"})
	w := httptest.NewRecorder()
	h(w, r)
	if w.Code >= 300 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	out := map[string]interface{}{}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return out
}

func mustExec(t *testing.T, db *sql.DB, query string, args ...interface{}) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func eventTitles(events []NotificationEvent) string {
	var titles []string
	for _, e := range events {
		titles = append(titles, e.Title)
	}
	return strings.Join(titles, " | ")
}

func TestOpenVPNCertificateRenewal_Integration(t *testing.T) {
	g, db := renewalTestGateway(t)
	ctx := context.Background()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "ca"}, IsCA: true, BasicConstraintsValid: true,
		KeyUsage:  x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(10, 0, 0)}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	site := connectOVPNTestSite(t, g, "site-a", ca, key)
	connectOVPNTestSite(t, g, "site-b", ca, key)
	keyDER, _ := x509.MarshalECPrivateKey(key)
	sealed, err := g.agentKeyManager.EncryptKey(string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})))
	if err != nil {
		t.Fatal(err)
	}
	caPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	mustExec(t, db, `INSERT INTO openvpn_certificate_authorities (id, name, agent_id, ca_cert, ca_key_encrypted, common_name)
		VALUES (50,'ca','site-a',$1,$2,'ca'), (51,'ca-clone','site-b',$1,$2,'ca')`, caPEM, sealed)
	mustExec(t, db, `INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role, listen_port, server_network, ca_id) VALUES
		(200,'site-a','ovA','server',1194,'10.200.0.1/24',50), (201,'site-b','ovB','server',1194,'10.200.0.1/24',51)`)
	mustExec(t, db, `INSERT INTO interface_twins (source_interface_id, clone_interface_id, protocol) VALUES (200,201,'openvpn')`)

	serial := func(id int) string {
		t.Helper()
		var certPEM string
		if err := db.QueryRow(`SELECT certificate_pem FROM openvpn_clients WHERE id=$1`, id).Scan(&certPEM); err != nil {
			t.Fatal(err)
		}
		return certificateSerial(certPEM).String()
	}
	refused := func(caID int) map[string]bool {
		t.Helper()
		var crl sql.NullString
		if err := db.QueryRow(`SELECT crl FROM openvpn_certificate_authorities WHERE id=$1`, caID).Scan(&crl); err != nil {
			t.Fatal(err)
		}
		if crl.String == "" {
			return map[string]bool{}
		}
		return crlSerials(parseTestCRL(t, crl.String))
	}

	id := int(renewalCall(t, g.HandleCreateOpenVPNClient, 200, `{"client_name":"laptop"}`)["id"].(float64))
	issued := site.take("openvpn_create_client")
	if days := issued[len(issued)-1]["days_valid"].(float64); days < 1825 || days > 1827 {
		t.Errorf("validity of a new certificate: %v days, want 5 years", days)
	}
	var cloneID int
	if err := db.QueryRow(`INSERT INTO openvpn_clients (interface_id, client_name, certificate_pem, certificate_expires_at, certificate_cn)
		SELECT 201, client_name, certificate_pem, certificate_expires_at, certificate_cn FROM openvpn_clients WHERE id=$1 RETURNING id`, id).Scan(&cloneID); err != nil {
		t.Fatal(err)
	}
	first := serial(id)

	// The test site issues certificates that end tomorrow, so the client is due.
	alerted := map[string]bool{}
	site.reset("")
	events := g.renewDeviceCertificates(ctx, alerted)
	second := serial(id)
	if len(events) != 1 || events[0].Title != "New VPN Profile Needed: laptop" {
		t.Fatalf("messages: %s", eventTitles(events))
	}
	if second == first || serial(cloneID) != second {
		t.Errorf("serials: %s -> %s, clone %s", first, second, serial(cloneID))
	}
	if len(site.take("openvpn_create_client")) != 1 {
		t.Error("the clone's copy was renewed on its own")
	}
	if len(refused(50))+len(refused(51)) != 0 || len(site.take("openvpn_disconnect_client")) != 0 {
		t.Error("the renewal blocked the certificate in use")
	}

	// A day later the old one is about to end: one reminder.
	mustExec(t, db, `UPDATE openvpn_clients SET certificate_issued_at=NOW()-interval '2 days', certificate_expires_at=NOW()+interval '5 years'`)
	if events := g.renewDeviceCertificates(ctx, alerted); eventTitles(events) != "Old VPN Profile Ends Soon: laptop" {
		t.Errorf("reminder: %q", eventTitles(events))
	}
	if events := g.renewDeviceCertificates(ctx, alerted); len(events) != 0 {
		t.Errorf("reminded twice: %q", eventTitles(events))
	}
	saveReportedCerts(ctx, db, reportedDeviceCertsKey, alerted)
	if events := g.renewDeviceCertificates(ctx, loadReportedCerts(ctx, db, reportedDeviceCertsKey)); len(events) != 0 {
		t.Errorf("reminded again after a restart: %q", eventTitles(events))
	}

	// Renewed by hand: everything before is refused, on the clone as well.
	renewalCall(t, g.HandleRegenerateOpenVPNClientCert, id, `{}`)
	third := serial(id)
	if r := refused(50); !r[first] || !r[second] || r[third] {
		t.Errorf("source refuses %v", r)
	}
	deadline := time.Now().Add(10 * time.Second)
	for !refused(51)[second] && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if r := refused(51); !r[first] || !r[second] || r[third] {
		t.Errorf("clone refuses %v", r)
	}

	// Removed after an automatic renewal: old and new are refused.
	mustExec(t, db, `UPDATE openvpn_clients SET certificate_expires_at=NOW()+interval '1 day' WHERE id=$1`, id)
	g.renewDeviceCertificates(ctx, alerted)
	fourth := serial(id)
	if _, err := g.revokeOpenVPNClientForRemoval(ctx, id); err != nil {
		t.Fatal(err)
	}
	if r := refused(50); !r[third] || !r[fourth] || fourth == third {
		t.Errorf("after the removal: %v, want %s and %s", r, third, fourth)
	}
}

func TestIPSecCertificateRenewal_Integration(t *testing.T) {
	g, db := renewalTestGateway(t)
	ctx := context.Background()
	caCert, caKey := testOpenVPNCA(t)
	site := connectOVPNTestSite(t, g, "site-ips", caCert, caKey)
	renewalCall(t, g.HandleCreateIPSecCA, 0, `{"agent_id":"site-ips","name":"ca1","common_name":"CA 1"}`)
	var caID int
	if err := db.QueryRow(`SELECT MAX(id) FROM ipsec_certificate_authorities`).Scan(&caID); err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, `INSERT INTO ipsec_interfaces (id, agent_id, interface_name, interface_type, interface_role, auth_method, local_id, rekey_time, ike_proposals, esp_proposals, status, ca_id)
		VALUES (400, 'site-ips', 'ips0', 'server', 'server', 'pubkey', 'vpn.example.org', 14400, '{aes256-sha256-ecp256}', '{aes256-sha256}', 'active', $1)`, caID)
	renewalCall(t, g.HandleIssueIPSecCertificate, caID, `{"common_name":"ips0-server","certificate_type":"server","validity_days":365,"subject_alt_names":["vpn.example.org"]}`)
	mustExec(t, db, `UPDATE ipsec_interfaces SET local_cert_id=(SELECT MAX(id) FROM ipsec_certificates) WHERE id=400`)
	conn := int(renewalCall(t, g.HandleCreateIPSecConnection, 400, `{"connection_name":"phone"}`)["id"].(float64))

	current := func(query string) (id int, serial string, cert *x509.Certificate) {
		t.Helper()
		var certPEM string
		if err := db.QueryRow(`SELECT id, certificate_pem FROM ipsec_certificates WHERE id=(`+query+`)`).Scan(&id, &certPEM); err != nil {
			t.Fatal(err)
		}
		cert = parseCertificatePEM(certPEM)
		return id, cert.SerialNumber.String(), cert
	}
	client := `SELECT remote_cert_id FROM ipsec_connections WHERE id=` + strconv.Itoa(conn)
	server := `SELECT local_cert_id FROM ipsec_interfaces WHERE id=400`
	refused := func() map[string]bool {
		t.Helper()
		if err := g.publishIPSecCRLs(ctx, "site-ips"); err != nil {
			t.Fatal(err)
		}
		lists := site.take("ipsec_load_crl")
		return crlSerials(parseTestCRL(t, lists[len(lists)-1]["crl_pem"].(string)))
	}

	_, oldClient, cert := current(client)
	if years := time.Until(cert.NotAfter).Hours() / 24 / 365; years < 4.9 || years > 5.1 {
		t.Errorf("validity of a new certificate: %.1f years", years)
	}
	_, oldServer, _ := current(server)
	if events := g.renewDeviceCertificates(ctx, map[string]bool{}); len(events) != 0 {
		t.Fatalf("nothing is due, got %q", eventTitles(events))
	}

	mustExec(t, db, `UPDATE ipsec_certificates SET issued_at=NOW()-interval '355 days', expires_at=NOW()+interval '10 days'`)
	// A server certificate the site refuses is reported and stays due.
	site.reset("ipsec_load_cert")
	if titles := eventTitles(g.renewDeviceCertificates(ctx, map[string]bool{})); !strings.Contains(titles, "Certificate Not Renewed: ips0") {
		t.Errorf("messages after a refusal: %q", titles)
	}
	if _, serial, _ := current(server); serial != oldServer {
		t.Error("the refused server certificate was assigned")
	}
	site.reset("")
	mustExec(t, db, `UPDATE ipsec_certificates SET issued_at=NOW()-interval '355 days', expires_at=NOW()+interval '10 days'`)
	mustExec(t, db, `UPDATE ipsec_connections SET remote_cert_id=(SELECT id FROM ipsec_certificates WHERE renewed_to_id=remote_cert_id) WHERE id=$1`, conn)
	mustExec(t, db, `UPDATE ipsec_certificates SET renewed_to_id=NULL`)
	// Its lifetime is not carried over when it was a short one.
	mustExec(t, db, `UPDATE ipsec_certificates SET issued_at=NOW() WHERE certificate_type='server'`)
	events := g.renewDeviceCertificates(ctx, map[string]bool{})
	if len(site.take("ipsec_start_interface")) != 1 {
		t.Error("the running interface was not loaded again with its new certificate")
	}
	if titles := eventTitles(events); len(events) != 2 || !strings.Contains(titles, "New VPN Profile Needed: phone") || !strings.Contains(titles, "Server Certificate Renewed: ips0") {
		t.Fatalf("messages: %q", titles)
	}
	_, newClient, _ := current(client)
	_, newServer, serverCert := current(server)
	if newClient == oldClient || newServer == oldServer {
		t.Error("not renewed")
	}
	if len(serverCert.DNSNames) != 1 || serverCert.DNSNames[0] != "vpn.example.org" || serverCert.ExtKeyUsage[0] != x509.ExtKeyUsageServerAuth {
		t.Errorf("server certificate: names %v, usage %v", serverCert.DNSNames, serverCert.ExtKeyUsage)
	}
	if days := time.Until(serverCert.NotAfter).Hours() / 24; days < 363 || days > 366 {
		t.Errorf("server certificate valid for %.0f days, want its old lifetime", days)
	}
	if r := refused(); len(r) != 0 {
		t.Errorf("the renewal blocked %v", r)
	}
	if events := g.renewDeviceCertificates(ctx, map[string]bool{}); len(events) != 0 {
		t.Errorf("renewed again: %q", eventTitles(events))
	}

	mustExec(t, db, `UPDATE ipsec_connections SET expires_at=NOW()-interval '1 minute' WHERE id=$1`, conn)
	if r := refused(); !r[oldClient] || !r[newClient] {
		t.Errorf("access ended, refused %v", r)
	}
	mustExec(t, db, `UPDATE ipsec_connections SET expires_at=NULL WHERE id=$1`, conn)
	if r := refused(); len(r) != 0 {
		t.Errorf("access is back, refused %v", r)
	}
	if err := g.removeIPSecClient(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if r := refused(); !r[oldClient] || !r[newClient] || r[newServer] {
		t.Errorf("removed, refused %v", r)
	}
}
