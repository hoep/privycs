package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// The Cloudflare DNS-01 credentials file, in one place.
//
// certbot does not merely read this file during issuance. It records the
// --dns-cloudflare-credentials path into /etc/letsencrypt/renewal/<lineage>.conf
// and re-reads that same path on every renewal, months later. A path that does
// not survive until then makes the certificate unrenewable from the moment it
// is issued: issuance reports success, renewal fails forever, and nothing says
// so until the certificate expires.
//
// That is not hypothetical. On 2026-08-04 all 13 renewal configs on the
// production gateway pointed at files that no longer existed -- nine at
// os.CreateTemp names removed by their own defer, three at a developer's source
// tree -- so every certificate had been issued successfully and none of them
// could ever renew. The daily timer had been failing for weeks with the same
// error, unread.
//
// Hence: one stable path, written by every code path that needs certbot, never
// deleted afterwards.

// cloudflareWildcardPropagationSecs is the DNS-01 propagation wait for wildcard
// certificates.
//
// A wildcard lineage covers both "domain" and "*.domain", and both challenges
// write a TXT record to the SAME name, _acme-challenge.domain. Let's Encrypt has
// to see both. certbot's default of 10 seconds is not enough for that: it reads
// back one record and reports "Incorrect TXT record found", which looks like a
// credentials or zone problem and is neither.
//
// Measured on 2026-08-04: with the default, all three wildcard lineages failed
// this way while ten single-name IKE lineages waiting 25 seconds all passed. 60
// leaves headroom; the cost is one minute per renewal, a few times a year.
const cloudflareWildcardPropagationSecs = "60"

// cloudflareCredentialsPath returns the single stable location of the
// credentials file. PRIVYCS_CLOUDFLARE_INI overrides it, matching the contract
// scripts/ssl/auto-renew.sh already honours.
func cloudflareCredentialsPath() string {
	if p := os.Getenv("PRIVYCS_CLOUDFLARE_INI"); p != "" {
		return p
	}
	return filepath.Join(privycsConfigDir, "cloudflare.ini")
}

// writeCloudflareCredentials writes token to the stable path at 0600 and returns
// that path for passing to certbot.
//
// Callers must NOT remove the file afterwards. certbot needs it again at every
// renewal, and deleting it is precisely the defect this function exists to end.
func writeCloudflareCredentials(token string) (string, error) {
	path := cloudflareCredentialsPath()

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("failed to create credentials directory %s: %w", filepath.Dir(path), err)
	}

	content := "# Cloudflare API credentials for the DNS-01 challenge.\n" +
		"# Written by the gateway from ssl_configurations.dns_credentials.\n" +
		"# certbot re-reads this path on every renewal -- do not delete it.\n" +
		"dns_cloudflare_api_token = " + token + "\n"

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return "", fmt.Errorf("failed to write cloudflare credentials to %s: %w", path, err)
	}

	return path, nil
}
