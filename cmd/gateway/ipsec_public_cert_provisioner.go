package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// IPSec public (ACME / Let's Encrypt) server-certificate provisioner.
//
// An IPSec interface with public_cert_domain set presents a publicly-trusted
// RSA server cert (so Apple's native IKEv2 client trusts it — see migration
// 006). This file automates the lifecycle of that cert: issue it via the
// configured Cloudflare DNS-01 challenge (reusing the API token already stored
// in ssl_configurations), renew it before expiry, and (re)deploy cert+key+chain
// to the agent's swanctl directories — all without operator intervention.
//
// Privilege model: the gateway runs as the privycs user, which has passwordless
// sudo, so certbot (root) and the root-owned /etc/letsencrypt tree are reached
// via `sudo`, exactly like the existing HTTPS-cert pipeline in
// ssl_certificate_handlers.go.

const (
	// ipsecPublicCertLineageSuffix names the dedicated certbot lineage per IKE
	// hostname so the IKE RSA cert never collides with the HTTPS (ECDSA) cert
	// for the same domain.
	ipsecPublicCertLineageSuffix = "-ike-rsa"
	// DNS-01 propagation wait — Cloudflare is usually fast, 25s is comfortable.
	ipsecPublicCertPropagationSecs = "25"
	ipsecPublicCertRSAKeySize      = "3072"
)

// startIPSecPublicCertRenewalWorker runs an initial reconcile shortly after
// startup and then daily. certbot --keep-until-expiring makes issuance a no-op
// until ~30 days before expiry, so the daily pass is cheap; the deploy keeps
// every agent in sync after a renewal without a manual redeploy.
func (g *Gateway) startIPSecPublicCertRenewalWorker(stop <-chan struct{}) {
	go func() {
		select {
		case <-time.After(3 * time.Minute):
		case <-stop:
			return
		}
		g.reconcileIPSecPublicCerts(context.Background())

		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				g.reconcileIPSecPublicCerts(context.Background())
			case <-stop:
				return
			}
		}
	}()
	logger.Info("IPSec public-cert renewal worker started (initial pass in 3m, then daily)")
}

// reconcileIPSecPublicCerts applies the uniform public-cert scheme to EVERY
// IPSec interface whose agent has a real public FQDN, then ensures each one's
// LE cert is issued and deployed.
//
// Uniform scheme: public_cert_domain == local_id == "<lowercase-iface>.<agent
// public_fqdn>" — a dedicated, exact-SAN-match hostname per interface. Setting
// public_cert_domain and local_id TOGETHER here is what keeps the cert SAN,
// remote.addr and remote.id from ever diverging (including across twin clones,
// which inherit the rule automatically the moment they exist). Multiple
// interfaces per agent get distinct subdomains and never collide on the apex.
// An interface whose hostname actually CHANGED here (a fresh twin clone is the
// only regular case) is re-deployed at the end of the pass so swanctl.conf is
// re-rendered with the new identity; for the already-aligned fleet the whole
// pass is a no-op.
func (g *Gateway) reconcileIPSecPublicCerts(ctx context.Context) {
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}
	rows, err := db.QueryContext(ctx,
		`SELECT i.id, i.agent_id, i.interface_name,
		        COALESCE(i.public_cert_domain, ''), COALESCE(a.public_fqdn, ''),
		        COALESCE(i.is_running, false),
		        COALESCE(a.public_ipv4, ''), COALESCE(a.public_ipv6, '')
		   FROM ipsec_interfaces i
		   LEFT JOIN agent_configurations a ON i.agent_id = a.agent_id`)
	if err != nil {
		logger.Warning("IPSec public-cert reconcile: query failed: %v", err)
		return
	}
	type job struct {
		id             int
		agentID, iface string
		current, fqdn  string
		running        bool
		ipv4, ipv6     string
	}
	var jobs []job
	for rows.Next() {
		var j job
		if scanErr := rows.Scan(&j.id, &j.agentID, &j.iface, &j.current, &j.fqdn, &j.running,
			&j.ipv4, &j.ipv6); scanErr == nil {
			jobs = append(jobs, j)
		}
	}
	if err := rows.Err(); err != nil {
		logger.Warning("IPSec public-cert reconcile: query failed: %v", err)
		return
	}
	_ = rows.Close()

	for _, j := range jobs {
		fqdn := strings.ToLower(strings.TrimSpace(j.fqdn))
		// Only interfaces whose agent has a real DNS hostname can present a
		// publicly-trusted cert; IP / empty endpoints keep the self-signed cert.
		if fqdn == "" || net.ParseIP(fqdn) != nil {
			continue
		}
		desired := strings.ToLower(strings.TrimSpace(j.iface)) + "." + fqdn

		domainChanged := j.current != desired
		if domainChanged {
			// public_cert_domain is text and local_id is character varying, so a single
			// $1 used for both leaves Postgres with two contradictory type deductions and
			// the statement does not even PARSE ("inconsistent types deduced for parameter
			// $1"). The failure surfaced only as a Warning and the loop continued, so the
			// uniform IKE hostname was never actually assigned. Same value, two parameters.
			if _, uerr := db.ExecContext(ctx,
				"UPDATE ipsec_interfaces SET public_cert_domain = $1, local_id = $2 WHERE id = $3",
				desired, desired, j.id); uerr != nil {
				logger.Warning("IPSec public-cert: assigning %q to interface %d failed: %v", desired, j.id, uerr)
				continue
			}
			logger.Info("IPSec public-cert: assigned uniform hostname %q to %s (id %d)", desired, j.iface, j.id)
		}

		// Make the hostname resolve BEFORE issuing the cert: an ACME DNS-01 challenge
		// does not need an A record, but the client does -- and a twin whose name does
		// not exist in DNS is indistinguishable from a broken config.
		if derr := g.ensureIKEDNSRecord(ctx, desired, j.ipv4, j.ipv6); derr != nil {
			logger.Warning("IPSec public-cert: DNS record for %s not ensured: %v — clients cannot resolve this interface", desired, derr)
		}

		if err := g.ensureIPSecPublicCert(ctx, j.agentID, desired); err != nil {
			logger.Warning("IPSec public-cert ensure failed for %s on %s: %v", desired, j.agentID, err)
			continue
		}
		logger.Info("IPSec public-cert ensured for %s on %s", desired, j.agentID)

		// A changed domain only reaches strongSwan through a full re-deploy:
		// ipsec_load_cert/ipsec_load_key (above) drop the new cert files on the
		// agent but do NOT re-render swanctl.conf, which still carries the old
		// local.certs/local.cacerts filenames and the old local_id (on a fresh
		// twin: the SOURCE's hostname plus the cloned self-signed cert). Without
		// this the interface keeps presenting an identity that no longer matches
		// the profiles the gateway hands out — the twin authenticates against
		// nothing. Only re-deploy running interfaces: ipsec_start_interface would
		// otherwise start one the operator has deliberately stopped.
		if !domainChanged || !j.running {
			continue
		}
		if derr := g.deployIPSecInterfaceToAgent(ctx, j.id); derr != nil {
			logger.Warning("IPSec public-cert: re-deploy of interface %d (%s) after hostname change failed: %v — the interface still presents its previous IKE identity", j.id, j.iface, derr)
			continue
		}
		logger.Info("IPSec public-cert: re-deployed interface %d (%s) with new IKE identity %q", j.id, j.iface, desired)
	}
}

// ensureIKEDNSRecord makes the interface's public-cert hostname actually RESOLVE.
//
// The uniform scheme "<iface>.<agent-fqdn>" is used three ways at once: as the
// server address in the client profile, as the cert SAN, and as the IKE remote.id.
// Nothing, however, ever created that name in DNS. It worked only where the agent's
// zone happened to carry a wildcard record: vpn1.example.com and
// vpn2.example.com have one, so ipsShield1/2 resolved by accident. On zones
// without a wildcard (vpn3.example.com, vpn4.example.com) a twin clone produced a
// perfectly correct hostname that no client on earth could look up -- the profile
// downloads fine and then fails to connect, with nothing wrong in the config.
//
// Points the record at the AGENT hosting the interface, not at this gateway: a twin
// lives on a different host. Cloudflare's upsert is idempotent, and proxied=false is
// mandatory -- IKE is UDP/500+4500 and must never be routed through the CDN.
// A missing token or zone is logged and skipped, never fatal: an unresolvable name is
// bad, but it must not block cert issuance or the deploy.
func (g *Gateway) ensureIKEDNSRecord(ctx context.Context, domain, ipv4, ipv6 string) error {
	domain = strings.ToLower(strings.TrimSpace(domain))
	if domain == "" || (ipv4 == "" && ipv6 == "") {
		return nil
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return fmt.Errorf("no database")
	}

	mgr, err := NewCloudflareDNSManager(db, domain)
	if err != nil {
		return fmt.Errorf("no Cloudflare credentials for %s: %w", domain, err)
	}
	zoneID, err := mgr.getZoneID(ctx, domain)
	if err != nil {
		return fmt.Errorf("no Cloudflare zone for %s: %w", domain, err)
	}

	for _, r := range []struct{ rtype, content string }{{"A", ipv4}, {"AAAA", ipv6}} {
		if r.content == "" {
			continue
		}
		if uerr := mgr.upsertDNSRecord(ctx, zoneID, r.rtype, domain, r.content); uerr != nil {
			return fmt.Errorf("upsert %s %s -> %s: %w", r.rtype, domain, r.content, uerr)
		}
	}
	return nil
}

// ensureIPSecPublicCert issues/renews the public RSA server cert for the IKE
// hostname and (re)deploys cert+key+chain to the agent. Idempotent.
func (g *Gateway) ensureIPSecPublicCert(ctx context.Context, agentID, domain string) error {
	domain = strings.ToLower(strings.TrimSpace(domain))
	if domain == "" {
		return nil
	}
	if g.GetAgentByID(agentID) == nil {
		// Agent offline — the next daily pass (or its reconnect) retries.
		return fmt.Errorf("agent %s not connected", agentID)
	}

	lineage := domain + ipsecPublicCertLineageSuffix
	liveDir := "/etc/letsencrypt/live/" + lineage

	if err := g.runIKECertbot(ctx, domain, lineage); err != nil {
		return fmt.Errorf("certbot: %w", err)
	}

	// Deploy the FULLCHAIN (leaf + intermediates) as the server cert, not the
	// leaf alone: strongSwan only reliably transmits the intermediate chain in
	// IKE_AUTH when it lives in the local cert file. The x509ca trust-store path
	// builds and sends the chain too, but only until the next charon restart —
	// after a restart the daemon emits just the leaf, breaking clients that
	// can't fetch intermediates via AIA (notably the Android strongSwan client).
	cert, cerr := sudoReadFile(liveDir + "/fullchain.pem")
	key, kerr := sudoReadFile(liveDir + "/privkey.pem")
	chain, chErr := sudoReadFile(liveDir + "/chain.pem")
	if cerr != nil || kerr != nil || chErr != nil {
		return fmt.Errorf("read LE files (cert=%v key=%v chain=%v)", cerr, kerr, chErr)
	}

	// LE's chain.pem ends at the last intermediate; strongSwan only SENDS the
	// intermediate chain in IKE_AUTH if it can build a path to a loaded
	// self-signed anchor. Append ISRG Root X1 so the agent's x509ca/ store holds
	// the complete path (leaf -> intermediates -> self-signed root). Without it
	// strongSwan sends only the leaf and iOS/Android reject the server cert.
	if root, rerr := loadISRGRootX1(); rerr == nil {
		chain = strings.TrimRight(chain, "\n") + "\n" + root
	} else {
		logger.Warning("IKE public cert %s: %v — strongSwan may send only the leaf", domain, rerr)
	}

	return g.deployIKEPublicCertToAgent(agentID, domain, cert, key, chain)
}

// loadISRGRootX1 returns the self-signed Let's Encrypt root (ISRG Root X1) from
// the gateway host's system trust store. strongSwan needs this self-signed
// anchor (a) loaded in the agent's x509ca/ store to build and SEND the
// intermediate chain for the LE server cert, and (b) embedded as the trust
// anchor in strongSwan client profiles (.sswan/Linux/Windows). LE's chain.pem
// deliberately omits the self-signed root because clients normally have it.
func loadISRGRootX1() (string, error) {
	for _, p := range []string{
		"/etc/ssl/certs/ISRG_Root_X1.pem",
		"/usr/share/ca-certificates/mozilla/ISRG_Root_X1.crt",
		"/etc/pki/tls/certs/ISRG_Root_X1.pem",
	} {
		// #nosec G304 -- fixed system trust-store paths, not user input.
		if b, err := os.ReadFile(p); err == nil && len(b) > 0 {
			return string(b), nil
		}
	}
	return "", fmt.Errorf("ISRG Root X1 not found in system trust store")
}

// runIKECertbot issues or renews the RSA cert for an IKE hostname through the
// configured Cloudflare DNS-01 challenge. --keep-until-expiring keeps it a
// no-op until renewal is actually due.
func (g *Gateway) runIKECertbot(ctx context.Context, domain, lineage string) error {
	token, err := g.loadCloudflareTokenForIKE()
	if err != nil {
		return err
	}
	// This used to be an os.CreateTemp file removed by a defer. certbot writes
	// the credentials path into the renewal config and re-reads it months later,
	// so deleting the file made every IKE certificate unrenewable the moment it
	// was issued -- nine of the thirteen broken renewal configs found on
	// 2026-08-04 were these. See cloudflare_credentials.go.
	iniPath, err := writeCloudflareCredentials(token)
	if err != nil {
		return err
	}

	args := []string{"certbot", "certonly",
		"--authenticator", "dns-cloudflare",
		"--dns-cloudflare-credentials", iniPath,
		"--dns-cloudflare-propagation-seconds", ipsecPublicCertPropagationSecs,
		"--key-type", "rsa", "--rsa-key-size", ipsecPublicCertRSAKeySize,
		"--cert-name", lineage, "-d", domain,
		"--non-interactive", "--agree-tos", "--keep-until-expiring", "--no-eff-email"}
	// #nosec G204 -- domain/lineage are lowercased FQDNs from public_cert_domain,
	// not free-form user input; the credentials file is a 0600 temp file.
	out, err := exec.CommandContext(ctx, "sudo", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// loadCloudflareTokenForIKE returns the Cloudflare API token managed via the
// SSL settings UI, preferring the longest valid token across configured domains.
//
// The selection used to happen in SQL:
//
//	AND      length(dns_credentials::jsonb->>'apiToken') >= 30
//	ORDER BY length(dns_credentials::jsonb->>'apiToken') DESC
//
// which is precisely why the credential could not be encrypted: on ciphertext
// that filter matches every row and the ordering is meaningless, so the choice
// would have become silently arbitrary. It happens here now, after decryption.
func (g *Gateway) loadCloudflareTokenForIKE() (string, error) {
	db := g.dbManager.GetDB()
	if db == nil {
		return "", fmt.Errorf("no database")
	}

	rows, err := db.Query(
		`SELECT COALESCE(dns_credentials_encrypted, dns_credentials::text, '')
		 FROM ssl_configurations
		 WHERE dns_provider = 'cloudflare'
		   AND (dns_credentials_encrypted IS NOT NULL OR dns_credentials IS NOT NULL)
		 ORDER BY updated_at DESC`)
	if err != nil {
		return "", fmt.Errorf("no Cloudflare DNS token in ssl_configurations: %w", err)
	}
	defer func() { _ = rows.Close() }()

	// Same rule as the old SQL: the longest token wins, and anything under 30
	// characters is a placeholder rather than a credential.
	const minTokenLen = 30
	best := ""
	for rows.Next() {
		var stored string
		if serr := rows.Scan(&stored); serr != nil {
			return "", serr
		}
		creds, derr := decodeDNSCredentials(stored)
		if derr != nil {
			logger.Warning("IPSec public cert: skipping SSL config with unreadable DNS credentials: %v", derr)
			continue
		}
		if t := strings.TrimSpace(creds["apiToken"]); len(t) >= minTokenLen && len(t) > len(best) {
			best = t
		}
	}
	if rerr := rows.Err(); rerr != nil {
		return "", rerr
	}
	if best == "" {
		return "", fmt.Errorf("no Cloudflare apiToken of at least %d characters in ssl_configurations", minTokenLen)
	}
	return best, nil
}

// deployIKEPublicCertToAgent writes the LE cert, chain and key into the agent's
// swanctl x509 / x509ca / private directories via the existing
// ipsec_load_cert / ipsec_load_key commands (raw PEM, no DB round-trip). The
// filenames match ipsecPublicCertFileNames so buildIPSecStartPayload references
// them correctly.
func (g *Gateway) deployIKEPublicCertToAgent(agentID, domain, certPEM, keyPEM, chainPEM string) error {
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		return fmt.Errorf("agent %s not connected", agentID)
	}
	base := domain + "-ike"
	loadCert := func(typ, name, data string) error {
		return agent.SendMessage(GatewayMessage{
			Type:      "ipsec_load_cert",
			AgentID:   agentID,
			Timestamp: time.Now(),
			RequestID: uuid.New().String(),
			Data: map[string]interface{}{
				"type": typ,
				"name": services.SanitizeCertName(name),
				"data": data,
			},
		})
	}
	if err := loadCert("x509", base, certPEM); err != nil {
		return fmt.Errorf("deploy cert: %w", err)
	}
	if err := loadCert("x509ca", base+"-chain", chainPEM); err != nil {
		return fmt.Errorf("deploy chain: %w", err)
	}
	if err := agent.SendMessage(GatewayMessage{
		Type:      "ipsec_load_key",
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"type": "rsa",
			"name": services.SanitizeCertName(base),
			"data": keyPEM,
		},
	}); err != nil {
		return fmt.Errorf("deploy key: %w", err)
	}
	return nil
}

// sudoReadFile reads a root-owned file (the gateway runs as privycs with
// passwordless sudo, mirroring the HTTPS-cert pipeline).
func sudoReadFile(path string) (string, error) {
	// #nosec G204 -- path is an internal /etc/letsencrypt/live/<lineage>/... value
	out, err := exec.Command("sudo", "cat", path).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}
