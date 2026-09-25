package main

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

const nginxFixture = `
server {
    listen 80;
    server_name app.example.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name app.example.com api.example.com;
    ssl_certificate /etc/letsencrypt/live/example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/example.com/privkey.pem;

    location / {
        proxy_pass http://127.0.0.1:8090;
    }
}

server {
    listen 443 ssl;
    server_name internal.vpn;
    # the old vhost block ended here }
    ssl_certificate /etc/privycs/web-pki/internal.vpn/fullchain.pem;
}
`

// TestParseNginxTLSServers covers the three shapes in sites-enabled: a port-80
// redirect with no certificate, a TLS block with several names, and a block whose
// commented-out directive must not win over the live one.
func TestParseNginxTLSServers(t *testing.T) {
	got := parseNginxTLSServers(nginxFixture)
	if len(got) != 2 {
		t.Fatalf("got %d TLS blocks, want 2 (the port-80 redirect is not one): %+v", len(got), got)
	}

	if got[0].certificatePath != "/etc/letsencrypt/live/example.com/fullchain.pem" {
		t.Errorf("first block certificate = %q", got[0].certificatePath)
	}
	if len(got[0].serverNames) != 2 || got[0].serverNames[0] != "app.example.com" {
		t.Errorf("first block names = %v, want both names in order", got[0].serverNames)
	}

	// ssl_certificate_key must not be read as ssl_certificate, and a brace inside a
	// comment must not move the depth count. Without comment stripping the "}" in
	// "# the old vhost block ended here }" closes the block early, before its
	// ssl_certificate line, and the block is lost. A first version of this fixture used
	// a commented-out ssl_certificate line instead, which the anchored regex ignores on
	// its own -- so it passed with comment stripping removed and proved nothing.
	if got[1].certificatePath != "/etc/privycs/web-pki/internal.vpn/fullchain.pem" {
		t.Errorf("second block certificate = %q; a brace inside a comment must not "+
			"end the block", got[1].certificatePath)
	}
}

// withProbe replaces the TLS handshake for one test.
func withProbe(t *testing.T, fn func(ctx context.Context, sni string) (string, error)) {
	t.Helper()
	orig := tlsServedSerial
	tlsServedSerial = fn
	t.Cleanup(func() { tlsServedSerial = orig })
}

// TestObserveServingDetectsRenewedButNotReloaded is the case the table exists for:
// certbot renewed the file, nginx still serves the old certificate from memory.
func TestObserveServingDetectsRenewedButNotReloaded(t *testing.T) {
	withProbe(t, func(context.Context, string) (string, error) { return "111", nil })

	obs := observeServing(context.Background(), "app.example.com", "222")
	if obs.deploymentStatus != "stale" || obs.healthStatus != "serving_other_certificate" {
		t.Errorf("served 111 while disk holds 222 = %+v, want stale / "+
			"serving_other_certificate", obs)
	}
	if obs.serviceName != "nginx:app.example.com" {
		t.Errorf("service name = %q", obs.serviceName)
	}
}

func TestObserveServingMatchingSerialIsDeployed(t *testing.T) {
	withProbe(t, func(context.Context, string) (string, error) { return "222", nil })

	obs := observeServing(context.Background(), "app.example.com", "222")
	if obs.deploymentStatus != "deployed" || obs.healthStatus != "serving" {
		t.Errorf("matching serial = %+v, want deployed / serving", obs)
	}
}

// TestObserveServingUnreachableIsNotClaimedAsDeployed: a failed handshake proves
// nothing about which certificate is served, so it must not read as deployed.
func TestObserveServingUnreachableIsNotClaimedAsDeployed(t *testing.T) {
	withProbe(t, func(context.Context, string) (string, error) {
		return "", errors.New("connection refused")
	})

	obs := observeServing(context.Background(), "app.example.com", "222")
	if obs.deploymentStatus == "deployed" {
		t.Error("an unreachable service was recorded as deployed")
	}
	if obs.healthStatus != "unreachable" {
		t.Errorf("health = %q, want unreachable", obs.healthStatus)
	}
}

// TestSNIForWildcardServerName: a literal "*." is valid in a server_name and never
// valid as SNI, so the probe needs a concrete label under the wildcard.
func TestSNIForWildcardServerName(t *testing.T) {
	if got := sniForServerName("*.example.com"); got != "privycs-sni-probe.example.com" {
		t.Errorf("wildcard SNI = %q", got)
	}
	if got := sniForServerName("app.example.com"); got != "app.example.com" {
		t.Errorf("a concrete name must be probed as itself, got %q", got)
	}
}

// TestUpsertCastsTheReusedParameter pins the fix for the first live run, which failed
// every write with "inconsistent types deduced for parameter $3": the parameter is used
// as a column value and in a comparison, and needs one explicit type for both.
func TestUpsertCastsTheReusedParameter(t *testing.T) {
	src, err := os.ReadFile("ssl_service_deployments_recorder.go")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	text := string(src)
	idx := strings.Index(text, "func upsertServiceDeployment(")
	if idx < 0 {
		t.Fatal("upsertServiceDeployment not found")
	}
	body := text[idx:]
	if end := strings.Index(body, "\n}"); end > 0 {
		body = body[:end]
	}
	if strings.Count(body, "$3::text") < 2 {
		t.Error("$3 is used as a value and in a comparison; both uses need ::text or " +
			"PostgreSQL rejects the statement")
	}
}
