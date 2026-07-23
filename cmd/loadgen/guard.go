package main

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
)

// prodHostDenylist is the built-in set of hostnames/IPs loadgen must never
// target. Operators can extend it via the PRIVYCS_LOADTEST_PROD_HOSTS env var
// (comma-separated) without recompiling. The dev gateway (10.100.10.150:8443)
// is deliberately NOT listed.
var prodHostDenylist = []string{
	"privycs.com",
	"www.privycs.com",
	"app.privycs.com",
	"gateway.privycs.com",
}

// prodDBNamePattern matches a PostgreSQL DSN whose database is literally
// "privycs" (the production database name) -- either a URL path segment
// (postgres://.../privycs) or a keyword DSN (dbname=privycs). The word boundary
// stops it from matching "privycs_loadtest" / "privycs_scratch".
var prodDBNamePattern = regexp.MustCompile(`(?i)(?:/privycs(?:$|[?/\s])|dbname\s*=\s*privycs(?:$|[\s&]))`)

// checkIsolation refuses to run against anything that looks like production.
// It returns a descriptive error (and the caller exits non-zero) when:
//   - the gateway URL uses the production port :8090, or
//   - the gateway host is on the prod denylist or resolves to a denylisted IP, or
//   - the gateway URL or secrets-file path references a database literally
//     named "privycs" (the prod DB).
func checkIsolation(cfg *loadgenConfig) error {
	if isProdPort(cfg.gateway) {
		return fmt.Errorf("gateway URL %q uses the production gateway port :8090", cfg.gateway)
	}

	u, err := url.Parse(cfg.gateway)
	if err != nil {
		return fmt.Errorf("cannot parse --gateway URL %q: %w", cfg.gateway, err)
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("--gateway URL %q has no host", cfg.gateway)
	}

	deny := prodHostDenylist
	if extra := os.Getenv("PRIVYCS_LOADTEST_PROD_HOSTS"); extra != "" {
		for _, h := range strings.Split(extra, ",") {
			if h = strings.TrimSpace(h); h != "" {
				deny = append(deny, h)
			}
		}
	}

	// Direct hostname match.
	for _, d := range deny {
		if strings.EqualFold(host, d) {
			return fmt.Errorf("gateway host %q is on the production denylist", host)
		}
	}

	// Resolve the target and compare against the resolved IPs of every
	// denylisted host. This catches a prod host reached via a different DNS
	// name or a raw IP.
	targetIPs := resolveIPset(host)
	for _, d := range deny {
		for dip := range resolveIPset(d) {
			if _, ok := targetIPs[dip]; ok {
				return fmt.Errorf("gateway host %q resolves to %s, which is a known production host (%s)", host, dip, d)
			}
		}
	}

	// Prod-database references in any operator-supplied target string.
	for label, val := range map[string]string{"--gateway": cfg.gateway, "--secrets-file": cfg.secretsFile} {
		if prodDBNamePattern.MatchString(val) {
			return fmt.Errorf("%s value %q references a database literally named \"privycs\" (production)", label, val)
		}
	}

	return nil
}

// resolveIPset returns the set of IP strings a host resolves to. A raw IP
// resolves to itself; resolution failures yield an empty set (fail-open on DNS
// but the denylist/name checks above still apply).
func resolveIPset(host string) map[string]struct{} {
	out := make(map[string]struct{})
	if ip := net.ParseIP(host); ip != nil {
		out[ip.String()] = struct{}{}
		return out
	}
	addrs, err := net.LookupHost(host)
	if err != nil {
		return out
	}
	for _, a := range addrs {
		if ip := net.ParseIP(a); ip != nil {
			out[ip.String()] = struct{}{}
		}
	}
	return out
}

// devTLSConfig returns the TLS config used to dial the dev gateway's
// self-signed cert. InsecureSkipVerify is acceptable here: loadgen is a
// throwaway test tool that (per checkIsolation) may only ever target a
// non-production gateway.
func devTLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion:         tls.VersionTLS13,
		InsecureSkipVerify: true, // #nosec G402 -- dev/loadtest gateway self-signed cert only
	}
}

// sortedAgentIDs returns the secret map's keys in deterministic (sorted) order
// so --agents N always selects the same stable subset across runs.
func sortedAgentIDs(secrets map[string]string) []string {
	ids := make([]string, 0, len(secrets))
	for id := range secrets {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
