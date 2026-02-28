package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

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
}

// handleServiceDNSSync processes service_dns_sync messages from the gateway
// It writes dnsmasq address= entries for split-DNS resolution of internal services
func (w *WebSocketAgent) handleServiceDNSSync(msg GatewayMessage) {
	entriesRaw, ok := msg.Data["dns_entries"]
	if !ok {
		logger.Error("Invalid service_dns_sync message - missing dns_entries field")
		w.sendServiceDNSSyncAck(false, "missing dns_entries field")
		return
	}

	entriesJSON, err := json.Marshal(entriesRaw)
	if err != nil {
		logger.Error("Failed to marshal DNS entries: %v", err)
		w.sendServiceDNSSyncAck(false, fmt.Sprintf("marshal error: %v", err))
		return
	}

	var entries []ServiceDNSEntry
	if err := json.Unmarshal(entriesJSON, &entries); err != nil {
		logger.Error("Failed to unmarshal DNS entries: %v", err)
		w.sendServiceDNSSyncAck(false, fmt.Sprintf("unmarshal error: %v", err))
		return
	}

	domainSuffix, _ := msg.Data["domain_suffix"].(string)
	if domainSuffix == "" {
		domainSuffix = "privycs.internal"
	}

	logger.Info("Received service DNS sync: %d entries (suffix: %s)", len(entries), domainSuffix)

	// Build dnsmasq configuration
	if err := writeServiceDNSConfig(entries, domainSuffix); err != nil {
		logger.Error("Failed to write service DNS config: %v", err)
		w.sendServiceDNSSyncAck(false, fmt.Sprintf("write error: %v", err))
		return
	}

	// Reload dnsmasq to pick up changes
	if err := reloadDnsmasq(); err != nil {
		logger.Warning("Failed to reload dnsmasq: %v (config written but not active)", err)
		// Still send success - the config is written for next dnsmasq restart
	}

	logger.Info("Service DNS sync complete: %d entries applied", len(entries))
	w.sendServiceDNSSyncAck(true, fmt.Sprintf("synced %d DNS entries", len(entries)))
}

// writeServiceDNSConfig writes dnsmasq address= entries for service DNS resolution
func writeServiceDNSConfig(entries []ServiceDNSEntry, domainSuffix string) error {
	var lines []string
	lines = append(lines, "# Privycs Service Discovery DNS entries")
	lines = append(lines, fmt.Sprintf("# Auto-generated at %s", time.Now().Format(time.RFC3339)))
	lines = append(lines, fmt.Sprintf("# Domain suffix: %s", domainSuffix))
	lines = append(lines, "")

	for _, entry := range entries {
		if entry.DNSName == "" || entry.InternalIP == "" {
			continue
		}
		// dnsmasq address= directive: returns the IP for any query matching the domain
		lines = append(lines, fmt.Sprintf("address=/%s/%s", entry.DNSName, entry.InternalIP))
	}

	lines = append(lines, "")

	content := strings.Join(lines, "\n")

	// Ensure directory exists
	if err := mkdirWithSudo("/etc/dnsmasq.d", 0755); err != nil {
		logger.Warning("Failed to create dnsmasq.d directory: %v", err)
	}

	if err := writeFileWithSudo(dnsmasqServiceConfPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", dnsmasqServiceConfPath, err)
	}

	logger.Info("Wrote %d DNS entries to %s", len(entries), dnsmasqServiceConfPath)
	return nil
}

// reloadDnsmasq sends SIGHUP to dnsmasq to reload configuration
func reloadDnsmasq() error {
	// Try systemctl reload first
	cmd := execCommand("systemctl", "reload", "dnsmasq")
	if output, err := cmd.CombinedOutput(); err == nil {
		logger.Debug("Reloaded dnsmasq via systemctl: %s", string(output))
		return nil
	}

	// Fallback: send SIGHUP via kill
	cmd = execCommand("bash", "-c", "kill -HUP $(pidof dnsmasq) 2>/dev/null || true")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to reload dnsmasq: %w (output: %s)", err, string(output))
	}

	logger.Debug("Reloaded dnsmasq via SIGHUP")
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

