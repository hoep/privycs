package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/dnsname"
	"github.com/hoep/privycs/pkg/logger"
)

const (
	dnsmasqServiceConfPath = "/etc/dnsmasq.d/privycs-services.conf"
)

// ServiceDNSEntry represents a DNS entry received from the gateway
type ServiceDNSEntry struct {
	ServiceID  int    `json:"service_id"`
	DNSName    string `json:"dns_name"`
	InternalIP string `json:"internal_ip"`
	Direct     bool   `json:"direct"` // not behind the reverse proxy
}

// address returns what the name of the service resolves to: the reverse proxy on
// the gateway, or the service itself if the proxy does not serve it.
func (e ServiceDNSEntry) address(nginxIP string) string {
	if e.Direct || nginxIP == "" {
		return e.InternalIP
	}
	return nginxIP
}

// handleServiceDNSSync processes service_dns_sync messages from the gateway's
// LEGACY msg.Type router.
//
// The work now lives in serviceDNSSyncCommand, which the tracked path reaches
// through executeCommand. This wrapper keeps discarding the result, so an OLDER
// gateway that still pushes the bare msg.Type frame behaves exactly as before --
// including the service_dns_sync_ack it has always sent.
func (w *WebSocketAgent) handleServiceDNSSync(msg GatewayMessage) {
	_ = w.serviceDNSSyncCommand(msg.Data)
}

// serviceDNSSyncCommand writes CoreDNS zone files for split-DNS resolution of
// internal services, with a dnsmasq fallback for agents without CoreDNS, and
// reports the real outcome.
//
// This is the body that used to sit inline in handleServiceDNSSync; the logic,
// the ordering and every log line are unchanged. Two things about it are worth
// knowing:
//
//   - Its gate is ARGS-dependent: a payload without `dns_entries` is rejected
//     before coreDNSManager.IsInstalled() -- the first thing that would probe the
//     host. That is what makes it safe for TestTrackedBridgeTargetsAreAllLive.
//   - Every sendServiceDNSSyncAck call is RETAINED alongside the new return. The
//     ack and the tracker's command_result are different message types and the
//     gateway's ack handler only LOGS (websocket_message_router.go) -- it writes
//     no state, so unlike config_updated's reportActualState there is no second
//     completion protocol to compete with. Keeping the ack is what lets an older
//     gateway, which knows only the ack, keep working unchanged.
func (w *WebSocketAgent) serviceDNSSyncCommand(args map[string]interface{}) *CommandResult {
	entriesRaw, ok := args["dns_entries"]
	if !ok {
		logger.Error("Invalid service_dns_sync message - missing dns_entries field")
		w.sendServiceDNSSyncAck(false, "missing dns_entries field")
		return &CommandResult{
			Success: false,
			Error:   "dns_entries is required; no DNS configuration was changed",
		}
	}

	entriesJSON, err := json.Marshal(entriesRaw)
	if err != nil {
		logger.Error("Failed to marshal DNS entries: %v", err)
		w.sendServiceDNSSyncAck(false, fmt.Sprintf("marshal error: %v", err))
		return &CommandResult{Success: false, Error: fmt.Sprintf("marshal error: %v", err)}
	}

	var entries []ServiceDNSEntry
	if err := json.Unmarshal(entriesJSON, &entries); err != nil {
		logger.Error("Failed to unmarshal DNS entries: %v", err)
		w.sendServiceDNSSyncAck(false, fmt.Sprintf("unmarshal error: %v", err))
		return &CommandResult{Success: false, Error: fmt.Sprintf("unmarshal error: %v", err)}
	}

	domainSuffix, _ := args["domain_suffix"].(string)
	if domainSuffix == "" {
		domainSuffix = "privycs.internal"
	}

	// Parse domain_suffixes array (new multi-suffix support)
	var domainSuffixes []string
	if suffixesRaw, ok := args["domain_suffixes"]; ok && suffixesRaw != nil {
		suffixesJSON, err := json.Marshal(suffixesRaw)
		if err == nil {
			_ = json.Unmarshal(suffixesJSON, &domainSuffixes)
		}
	}
	if len(domainSuffixes) == 0 {
		domainSuffixes = []string{domainSuffix}
	}

	// Parse global internal records if present
	var globalRecords []GlobalInternalDNSRecord
	if globalRecordsRaw, ok := args["global_internal_records"]; ok && globalRecordsRaw != nil {
		globalJSON, err := json.Marshal(globalRecordsRaw)
		if err == nil {
			_ = json.Unmarshal(globalJSON, &globalRecords)
		}
	}

	// nginx_ip is the gateway server IP where Nginx reverse proxy runs.
	// All service DNS names resolve to this IP so clients connect to Nginx,
	// which then proxies to the actual service internal_ip:port.
	nginxIP, _ := args["nginx_ip"].(string)

	logger.Info("Received service DNS sync: %d entries, %d global records (suffixes: %v, nginx_ip: %s)",
		len(entries), len(globalRecords), domainSuffixes, nginxIP)

	// Prefer CoreDNS zone file if CoreDNS is available
	if m := w.ensureCoreDNSManager(); m != nil && m.IsInstalled() {
		// Write zone file for each domain suffix, matching service entries by suffix
		for _, suffix := range domainSuffixes {
			var serviceZoneEntries []ServiceDNSZoneEntry
			sfx := "." + suffix
			for _, entry := range entries {
				if entry.DNSName == "" {
					continue
				}
				// Match service to this suffix by checking if dns_name ends with .suffix
				if !strings.HasSuffix(entry.DNSName, sfx) {
					continue
				}
				hostname := strings.TrimSuffix(entry.DNSName, sfx)
				serviceZoneEntries = append(serviceZoneEntries, ServiceDNSZoneEntry{
					Hostname: hostname,
					IP:       entry.address(nginxIP),
				})
			}

			if err := w.coreDNSManager.UpdateServiceZone(suffix, globalRecords, serviceZoneEntries); err != nil {
				logger.Error("Failed to write CoreDNS zone file for %s: %v", suffix, err)
				w.sendServiceDNSSyncAck(false, fmt.Sprintf("zone file write error for %s: %v", suffix, err))
				return &CommandResult{
					Success: false,
					Error:   fmt.Sprintf("zone file write error for %s: %v", suffix, err),
				}
			}
		}

		// The dnsmasq fallback file (written when this sync once took the
		// fallback on a CoreDNS host) answers service names before the
		// forwarding to CoreDNS and would keep removed or changed services.
		removeStaleServiceDNSFallback()

		// Write dnsmasq forwarding rules so dnsmasq delegates .internal queries to CoreDNS
		coreDNSPort := coreDNSDefaultPort
		if cfg := w.coreDNSManager.GetCurrentConfig(); cfg != nil {
			coreDNSPort = effectiveCoreDNSPort(cfg.CoreDNSPort)
		}
		if err := writeDnsmasqCoreDNSForwarding(domainSuffixes, coreDNSPort); err != nil {
			logger.Warning("Failed to write dnsmasq CoreDNS forwarding rules: %v", err)
		}

		// CoreDNS picks up zone file changes via reload plugin (5s interval)
		logger.Info("Service DNS sync complete via CoreDNS: %d suffixes, %d service + %d global records",
			len(domainSuffixes), len(entries), len(globalRecords))

		// Update strongSwan INTERNAL_DNS_DOMAIN (attribute 25) so iOS/macOS
		// system resolver (getaddrinfo, used by ping/Safari) routes these
		// domains through VPN DNS. Without this, iOS ignores VPN DNS for
		// the system resolver even with IncludeAllNetworks=true.
		if err := writeStrongSwanDNSDomainAttr(domainSuffixes); err != nil {
			logger.Warning("Failed to update strongSwan DNS domain attributes: %v", err)
		}

		w.sendServiceDNSSyncAck(true, fmt.Sprintf("synced %d DNS entries via CoreDNS (%d suffixes)", len(entries), len(domainSuffixes)))
		return &CommandResult{
			Success: true,
			Result: map[string]interface{}{
				"backend":  "coredns",
				"entries":  len(entries),
				"suffixes": len(domainSuffixes),
			},
		}
	}

	// Fallback: write dnsmasq configuration for agents without CoreDNS
	logger.Info("CoreDNS not available, falling back to dnsmasq for service DNS")
	changed, err := writeServiceDNSConfigDnsmasq(entries, domainSuffix, nginxIP, globalRecords, domainSuffixes)
	if err != nil {
		logger.Error("Failed to write service DNS config: %v", err)
		w.sendServiceDNSSyncAck(false, fmt.Sprintf("write error: %v", err))
		return &CommandResult{Success: false, Error: fmt.Sprintf("write error: %v", err)}
	}

	// address= and host-record= are configuration lines: a reload (SIGHUP)
	// only re-reads hosts files, so the new names stayed unresolved until
	// dnsmasq happened to restart. Restart it, but only when the file changed.
	if changed {
		if err := restartDnsmasq(); err != nil {
			logger.Warning("Failed to restart dnsmasq: %v (config written but not active)", err)
		}
	}

	logger.Info("Service DNS sync complete via dnsmasq: %d service + %d global records applied", len(entries), len(globalRecords))
	w.sendServiceDNSSyncAck(true, fmt.Sprintf("synced %d DNS entries via dnsmasq", len(entries)))
	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"backend": "dnsmasq",
			"entries": len(entries),
		},
	}
}

// serviceDNSFallbackPresent reports whether the dnsmasq fallback file exists;
// a seam so tests do not depend on the host's /etc/dnsmasq.d.
var serviceDNSFallbackPresent = func() bool {
	if testing.Testing() {
		return false // fail closed: a test never removes the host's file
	}
	_, err := os.Stat(dnsmasqServiceConfPath)
	return !os.IsNotExist(err)
}

// removeStaleServiceDNSFallback deletes the dnsmasq fallback file on a host
// whose service names are served by CoreDNS, and restarts dnsmasq only then.
func removeStaleServiceDNSFallback() {
	if !serviceDNSFallbackPresent() {
		return
	}
	if err := execCommand("rm", "-f", dnsmasqServiceConfPath).Run(); err != nil {
		logger.Warning("Failed to remove stale %s: %v", dnsmasqServiceConfPath, err)
		return
	}
	logger.Info("Removed stale dnsmasq service DNS fallback %s (CoreDNS serves the service names)", dnsmasqServiceConfPath)
	if err := restartDnsmasq(); err != nil {
		logger.Warning("Failed to restart dnsmasq after removing %s: %v", dnsmasqServiceConfPath, err)
	}
}

// writeServiceDNSConfigDnsmasq writes dnsmasq address= entries for service DNS resolution
// This is the fallback path when CoreDNS is not installed
//
// globalRecords are the custom records from Settings, DNS ("Internal DNS
// Records"). The CoreDNS path writes them into its zone file; this fallback
// used to drop them, so on an agent without CoreDNS (dnsmasq only) no custom
// name resolved. They are written as host-record lines: an exact name, A or
// AAAA. A record without a domain belongs to every suffix, as in CoreDNS.
// It reports whether the file content changed (no timestamp in the file, so an
// identical sync does not count as a change and does not restart dnsmasq).
func writeServiceDNSConfigDnsmasq(entries []ServiceDNSEntry, domainSuffix, nginxIP string, globalRecords []GlobalInternalDNSRecord, domainSuffixes []string) (bool, error) {
	var lines []string
	lines = append(lines, "# Privycs Service Discovery DNS entries (generated by the agent)")
	lines = append(lines, fmt.Sprintf("# Domain suffix: %s", domainSuffix))
	lines = append(lines, "")

	for _, entry := range entries {
		if entry.DNSName == "" {
			continue
		}
		// dnsmasq address= directive: returns the IP for any query matching the domain
		lines = append(lines, fmt.Sprintf("address=/%s/%s", entry.DNSName, entry.address(nginxIP)))
	}

	lines = append(lines, dnsmasqGlobalRecordLines(globalRecords, domainSuffix, domainSuffixes)...)
	lines = append(lines, "")

	content := strings.Join(lines, "\n")

	if current, err := readFileWithSudo(dnsmasqServiceConfPath); err == nil && string(current) == content {
		return false, nil
	}

	// Ensure directory exists
	if err := mkdirWithSudo("/etc/dnsmasq.d", 0755); err != nil {
		logger.Warning("Failed to create dnsmasq.d directory: %v", err)
	}

	if err := writeFileWithSudo(dnsmasqServiceConfPath, []byte(content), 0644); err != nil {
		return false, fmt.Errorf("failed to write %s: %w", dnsmasqServiceConfPath, err)
	}

	logger.Info("Wrote %d DNS entries to %s", len(entries), dnsmasqServiceConfPath)
	return true, nil
}

// reloadDnsmasq sends SIGHUP to dnsmasq to reload configuration
func reloadDnsmasq() error {
	// Try systemctl reload first
	if output, err := dnsmasqService("reload"); err == nil {
		logger.Debug("Reloaded dnsmasq via systemctl: %s", string(output))
		return nil
	}

	// Fallback: send SIGHUP via kill (using pidof as argument, not shell substitution)
	pidCmd := execCommand("pidof", "dnsmasq")
	pidOutput, pidErr := pidCmd.Output()
	if pidErr != nil {
		return fmt.Errorf("dnsmasq not running, cannot send SIGHUP: %w", pidErr)
	}
	pid := strings.TrimSpace(string(pidOutput))
	if pid != "" {
		killCmd := execCommand("kill", "-HUP", pid)
		if output, err := killCmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to reload dnsmasq: %w (output: %s)", err, string(output))
		}
	}

	logger.Debug("Reloaded dnsmasq via SIGHUP")
	return nil
}

// writeDnsmasqCoreDNSForwarding writes dnsmasq server= rules that delegate
// internal domain suffixes to the local CoreDNS instance.
// This allows dnsmasq to stay on port 53 (handling domain-routing ipsets)
// while transparently forwarding .internal queries to CoreDNS on its port.
func writeDnsmasqCoreDNSForwarding(suffixes []string, coreDNSPort int) error {
	const confPath = "/etc/dnsmasq.d/02-coredns-forwarding.conf"

	var lines []string
	lines = append(lines, "# Privycs CoreDNS forwarding rules")
	lines = append(lines, fmt.Sprintf("# Auto-generated at %s", time.Now().Format(time.RFC3339)))
	lines = append(lines, "# Delegates internal domain suffixes to local CoreDNS")
	lines = append(lines, "")

	for _, suffix := range suffixes {
		suffix = strings.TrimSuffix(suffix, ".")
		if !dnsname.Valid(suffix) {
			logger.Warning("Skipping dnsmasq forwarding for invalid domain suffix %q", suffix)
			continue
		}
		lines = append(lines, fmt.Sprintf("server=/%s/127.0.0.1#%d", suffix, coreDNSPort))
	}
	lines = append(lines, "")

	content := strings.Join(lines, "\n")

	// Unchanged rules: no rewrite and, above all, no dnsmasq restart.
	if existing, err := readFileWithSudo(confPath); err == nil && sameGeneratedContent(existing, content, forwardingVolatileLine) {
		logger.Debug("dnsmasq CoreDNS forwarding unchanged (%d suffixes); no restart", len(suffixes))
		return nil
	}

	if err := mkdirWithSudo("/etc/dnsmasq.d", 0755); err != nil {
		logger.Warning("Failed to create dnsmasq.d directory: %v", err)
	}

	if err := writeFileWithSudo(confPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", confPath, err)
	}

	logger.Info("Wrote dnsmasq CoreDNS forwarding: %d suffixes -> 127.0.0.1#%d", len(suffixes), coreDNSPort)

	// Restart dnsmasq (not just reload) because server= directives
	// require a full restart to take effect -- SIGHUP only reloads hosts
	if err := restartDnsmasq(); err != nil {
		logger.Warning("Failed to restart dnsmasq after CoreDNS forwarding update: %v", err)
	}

	return nil
}

// restartDnsmasq performs a full restart of dnsmasq.
// Required when server= directives change (reload/SIGHUP only reloads hosts files).
func restartDnsmasq() error {
	if output, err := dnsmasqService("restart"); err != nil {
		return fmt.Errorf("failed to restart dnsmasq: %w (output: %s)", err, string(output))
	}
	logger.Debug("Restarted dnsmasq via systemctl")
	return nil
}

// sendServiceDNSSyncAck sends acknowledgment to gateway
func (w *WebSocketAgent) sendServiceDNSSyncAck(success bool, message string) {
	response := GatewayMessage{
		Type:      "service_dns_sync_ack",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"success": success,
			"message": message,
		},
	}
	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send service DNS sync ack: %v", err)
	}
}

// writeStrongSwanDNSDomainAttr writes INTERNAL_DNS_DOMAIN (attribute 25) and
// Cisco UNITY attributes (28674, 28675) to strongSwan's attr.conf.
// This tells iOS/macOS system resolver which domains to resolve via VPN DNS.
// Without attribute 25, iOS ignores VPN-pushed DNS for getaddrinfo() calls
// (ping, Safari, all apps) even though nslookup works.
func writeStrongSwanDNSDomainAttr(domainSuffixes []string) error {
	if len(domainSuffixes) == 0 {
		return nil
	}

	attrConfPath := "/etc/strongswan.d/charon/attr.conf"

	// Build comma-separated domain list
	domainList := strings.Join(domainSuffixes, ",")
	primaryDomain := domainSuffixes[0]

	content := fmt.Sprintf(`# Auto-generated by Privycs Agent - do not edit manually
# Updated: %s
attr {
    load = yes

    # INTERNAL_DNS_DOMAIN (IANA attribute 25) - iOS/macOS split DNS
    # Tells the system resolver which domains to resolve via VPN DNS.
    25 = %s

    # Cisco UNITY attributes for compatibility with older clients
    # 28674 = UNITY_DEF_DOMAIN (default domain)
    # 28675 = UNITY_SPLIT_DNS (comma-separated domain list)
    28674 = %s
    28675 = %s
}
`, time.Now().Format(time.RFC3339), domainList, primaryDomain, domainList)

	// Read current content to avoid unnecessary writes/reloads
	currentContent, err := os.ReadFile(attrConfPath)
	if err == nil && string(currentContent) == content {
		logger.Debug("strongSwan attr.conf unchanged, skipping write")
		return nil
	}

	if err := writeFileWithSudo(attrConfPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", attrConfPath, err)
	}

	logger.Info("Updated strongSwan INTERNAL_DNS_DOMAIN (attr 25): %s", domainList)

	// Reload strongSwan to pick up the new attributes
	// swanctl --load-all reloads connections and pools but not charon plugins.
	// For attr.conf changes, we need to reload the charon daemon.
	cmd := execCommand("swanctl", "--reload-settings")
	if output, err := cmd.CombinedOutput(); err != nil {
		logger.Warning("swanctl --reload-settings failed: %v (%s), trying ipsec reload", err, strings.TrimSpace(string(output)))
		// Fallback: full reload
		cmd2 := execCommand("systemctl", "reload", "strongswan-swanctl")
		if output2, err2 := cmd2.CombinedOutput(); err2 != nil {
			return fmt.Errorf("failed to reload strongSwan: %v (%s)", err2, strings.TrimSpace(string(output2)))
		}
	}

	logger.Info("strongSwan reloaded with DNS domain attributes")
	return nil
}

// dnsmasqGlobalRecordLines turns the custom DNS records into dnsmasq
// host-record lines. Records with an empty hostname or an invalid IP are
// skipped: a malformed line would stop dnsmasq from starting.
func dnsmasqGlobalRecordLines(records []GlobalInternalDNSRecord, domainSuffix string, domainSuffixes []string) []string {
	suffixes := domainSuffixes
	if len(suffixes) == 0 && domainSuffix != "" {
		suffixes = []string{domainSuffix}
	}
	var lines []string
	for _, rec := range records {
		host := strings.Trim(strings.TrimSpace(rec.Hostname), ".")
		ip := net.ParseIP(strings.TrimSpace(rec.IP))
		if host == "" || ip == nil || strings.ContainsAny(host, " ,/#") {
			continue
		}
		domains := suffixes
		if rec.Domain != "" {
			domains = []string{strings.Trim(rec.Domain, ".")}
		}
		for _, d := range domains {
			if d == "" {
				continue
			}
			lines = append(lines, fmt.Sprintf("host-record=%s.%s,%s", host, d, ip.String()))
		}
	}
	return lines
}
