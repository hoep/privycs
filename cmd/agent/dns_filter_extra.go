package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// dnsAllowlistConfPath is the managed dnsmasq drop-in holding user allow rules.
// It is loaded alongside privycs-blocklist.conf; a `server=/domain/#` rule forces
// normal upstream resolution and therefore OVERRIDES an `address=/domain/` block
// entry for the same name (dnsmasq applies the most specific server= match).
const dnsAllowlistConfPath = "/etc/dnsmasq.d/privycs-allowlist.conf"

// parseCustomSourceURLs splits a newline/comma-separated list of user blocklist
// source URLs, keeping only http(s) URLs, trimmed and de-duplicated.
func parseCustomSourceURLs(s string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, part := range strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == '\r' || r == ',' }) {
		u := strings.TrimSpace(part)
		if u == "" || seen[u] {
			continue
		}
		if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			continue
		}
		seen[u] = true
		out = append(out, u)
	}
	return out
}

// parseAllowlistDomains splits a newline/comma/space-separated domain list,
// lower-casing, stripping a leading "*." wildcard (dnsmasq server=/domain/ already
// covers subdomains), validating, and de-duplicating.
func parseAllowlistDomains(s string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, part := range strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == '\r' || r == ',' || r == ' ' || r == '\t' }) {
		d := strings.ToLower(strings.TrimSpace(part))
		d = strings.TrimPrefix(d, "*.")
		if d == "" || seen[d] || !isPlausibleDomain(d) {
			continue
		}
		seen[d] = true
		out = append(out, d)
	}
	return out
}

// isPlausibleDomain is a cheap sanity check (not a full RFC validator) so junk
// lines from downloaded lists or user input never reach the dnsmasq config.
func isPlausibleDomain(d string) bool {
	if len(d) < 3 || len(d) > 253 || !strings.Contains(d, ".") {
		return false
	}
	for _, r := range d {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '.' || r == '-' || r == '_':
		default:
			return false
		}
	}
	return true
}

// toDnsmasqFormat normalizes a downloaded blocklist body into dnsmasq
// `address=/domain/` block lines. It passes through native dnsmasq lines
// (address=/server=/local=), converts hosts-format lines ("0.0.0.0 domain") and
// bare-domain lines, and drops comments/blanks/junk. This lets users add custom
// lists in any of the common formats.
func toDnsmasqFormat(body []byte) []byte {
	var out bytes.Buffer
	sc := bufio.NewScanner(bytes.NewReader(body))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		if strings.HasPrefix(line, "address=/") || strings.HasPrefix(line, "server=/") || strings.HasPrefix(line, "local=/") {
			out.WriteString(line)
			out.WriteByte('\n')
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 && (fields[0] == "0.0.0.0" || fields[0] == "127.0.0.1" || fields[0] == "::" || fields[0] == "::1") {
			for _, d := range fields[1:] {
				if isPlausibleDomain(d) {
					fmt.Fprintf(&out, "address=/%s/\n", strings.ToLower(d))
				}
			}
			continue
		}
		if len(fields) == 1 && isPlausibleDomain(fields[0]) {
			fmt.Fprintf(&out, "address=/%s/\n", strings.ToLower(fields[0]))
		}
	}
	return out.Bytes()
}

// applyDNSAllowlist (re)writes the dnsmasq allowlist drop-in from the given
// newline/comma-separated domain list and restarts dnsmasq. An empty list
// removes the drop-in.
func applyDNSAllowlist(domains string) error {
	list := parseAllowlistDomains(domains)
	if len(list) == 0 {
		return removeDNSAllowlist()
	}

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "# Managed by Privycs DNS allowlist — DO NOT EDIT.\n")
	fmt.Fprintf(&buf, "# These domains are forced to normal resolution, overriding the blocklist.\n")
	for _, d := range list {
		// server=/domain/# -> resolve via the standard upstream servers, which
		// beats an address=/domain/ block entry for the same name.
		fmt.Fprintf(&buf, "server=/%s/#\n", d)
	}

	// Applied on every blocklist config push (agent start, reconnect): an
	// unchanged list must not restart dnsmasq.
	if existing, err := readFileWithSudo(dnsAllowlistConfPath); err == nil && string(existing) == buf.String() {
		logger.Debug("DNS allowlist unchanged (%d domain(s)); dnsmasq not restarted", len(list))
		return nil
	}

	if err := writeFileWithSudo(dnsAllowlistConfPath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("write allowlist conf: %w", err)
	}
	if _, err := dnsmasqService("restart"); err != nil {
		return fmt.Errorf("restart dnsmasq: %w", err)
	}
	logger.Info("DNS allowlist applied: %d domain(s)", len(list))
	return nil
}

// removeDNSAllowlist removes the allowlist drop-in and restarts dnsmasq only if
// the file actually existed (no pointless restart on the common empty case).
func removeDNSAllowlist() error {
	if _, err := os.Stat(dnsAllowlistConfPath); os.IsNotExist(err) {
		return nil
	}
	if err := execCommand("rm", "-f", dnsAllowlistConfPath).Run(); err != nil {
		return fmt.Errorf("remove allowlist conf: %w", err)
	}
	if _, err := dnsmasqService("restart"); err != nil {
		return fmt.Errorf("restart dnsmasq: %w", err)
	}
	return nil
}
