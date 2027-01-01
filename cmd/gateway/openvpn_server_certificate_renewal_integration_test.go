//go:build integration

package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"testing"
	"time"
)

func TestOpenVPNServerCertificateRenewal_Integration(t *testing.T) {
	g, db := renewalTestGateway(t)
	ctx := context.Background()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	site := connectOVPNTestSite(t, g, "site-a", nil, key)
	mustExec(t, db, `INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role, interface_mode, listen_port, server_network) VALUES
		(300,'site-a','ovA','server','server',1194,'10.200.0.1/24'),
		(301,'site-a','ovClient','client','client',1195,'10.201.0.1/24'),
		(302,'site-gone','ovGone','server','server',1194,'10.202.0.1/24')`)
	alerted := map[string]bool{}
	run := func(answer map[string]interface{}) string {
		t.Helper()
		site.mu.Lock()
		site.renewed = answer
		site.mu.Unlock()
		events := g.renewDeviceCertificates(ctx, alerted)
		if n := len(site.take("openvpn_renew_server_cert")); n == 0 {
			t.Error("the site was not asked")
		}
		return eventTitles(events)
	}
	in := func(days int) string { return time.Now().AddDate(0, 0, days).UTC().Format(time.RFC3339) }

	if got := run(map[string]interface{}{"expires_at": in(300), "renewed": false}); got != "" {
		t.Errorf("not due: %q", got)
	}
	if got := run(map[string]interface{}{"expires_at": in(20), "renewed": false, "renew_error": "no"}); got != "" {
		t.Errorf("failed with time left: %q", got)
	}
	failing := map[string]interface{}{"expires_at": in(3), "renewed": false, "renew_error": "no"}
	if got := run(failing); got != "Certificate Not Renewed: ovA" {
		t.Errorf("failed shortly before the end: %q", got)
	}
	if got := run(failing); got != "" {
		t.Errorf("reported twice: %q", got)
	}
	if got := run(map[string]interface{}{"expires_at": in(20), "renewed": true, "server_cert": "new cert", "server_key": "new key"}); got != "Server Certificate Renewed: ovA" {
		t.Errorf("renewed: %q", got)
	}
	var cert, sealed string
	if err := db.QueryRow(`SELECT server_cert, server_key_encrypted FROM openvpn_interfaces WHERE id=300`).Scan(&cert, &sealed); err != nil {
		t.Fatal(err)
	}
	if plain, err := g.agentKeyManager.decryptKey(sealed); cert != "new cert" || err != nil || plain != "new key" || sealed == "new key" {
		t.Errorf("stored %q, key readable: %v", cert, err)
	}
	for _, c := range site.commands {
		if c.name == "openvpn_renew_server_cert" && c.args["interface_name"] != "ovA" {
			t.Errorf("asked about %v", c.args["interface_name"])
		}
	}
}
