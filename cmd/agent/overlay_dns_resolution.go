package main

import (
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// resolveAndUpdateEndpoint parses DNS-Endpoint comment from config,
// resolves DNS in HOST context, and replaces Endpoint line with first IP
func resolveAndUpdateEndpoint(configPath string) ([]string, string, error) {
	// Read config file with sudo (WireGuard configs are owned by root)
	// #nosec G204 -- config path is derived from validated peer name
	cmd := execCommand("cat", configPath)
	configData, err := cmd.Output()
	if err != nil {
		return nil, "", fmt.Errorf("failed to read config: %w", err)
	}

	configContent := string(configData)
	lines := strings.Split(configContent, "\n")

	// Parse for DNS-Endpoint comment: # DNS-Endpoint: hostname:port
	var dnsEndpoint string
	var endpointLineIdx int = -1

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# DNS-Endpoint:") {
			dnsEndpoint = strings.TrimSpace(strings.TrimPrefix(trimmed, "# DNS-Endpoint:"))
		}
		if strings.HasPrefix(trimmed, "Endpoint =") || strings.HasPrefix(trimmed, "Endpoint=") {
			endpointLineIdx = i
		}
	}

	// If no DNS-Endpoint comment found, nothing to resolve
	if dnsEndpoint == "" {
		return nil, "", nil
	}

	// Split hostname:port
	var hostname, port string
	if colonIdx := strings.LastIndex(dnsEndpoint, ":"); colonIdx > 0 {
		hostname = dnsEndpoint[:colonIdx]
		port = dnsEndpoint[colonIdx+1:]
	} else {
		return nil, "", fmt.Errorf("invalid DNS endpoint format: %s", dnsEndpoint)
	}

	// Resolve DNS in HOST context (not in namespace)
	logger.Info("Resolving DNS for %s in HOST context...", hostname)
	ips, err := net.LookupIP(hostname)
	if err != nil {
		return nil, "", fmt.Errorf("failed to resolve %s: %w", hostname, err)
	}

	// Filter IPv4 addresses only
	var ipv4s []string
	for _, ip := range ips {
		if ipv4 := ip.To4(); ipv4 != nil {
			ipv4s = append(ipv4s, ipv4.String())
		}
	}

	if len(ipv4s) == 0 {
		return nil, "", fmt.Errorf("no IPv4 addresses found for %s", hostname)
	}

	// Replace Endpoint line with first resolved IP
	if endpointLineIdx >= 0 {
		newEndpoint := fmt.Sprintf("Endpoint = %s:%s", ipv4s[0], port)
		lines[endpointLineIdx] = newEndpoint

		// Write updated config back with sudo
		newConfig := strings.Join(lines, "\n")
		tmpPath := configPath + ".tmp"

		// /etc/wireguard is root-only, so the temp file is written through
		// sudo too, and made 0600 (it holds the private key) before the move.
		if err := writeFileAsRoot(tmpPath, newConfig); err != nil {
			return nil, "", fmt.Errorf("failed to write temp config: %w", err)
		}
		// #nosec G204 -- config path is derived from validated peer name
		if output, err := execCommand("chmod", "600", tmpPath).CombinedOutput(); err != nil {
			_ = execCommand("rm", "-f", tmpPath).Run()
			return nil, "", fmt.Errorf("failed to restrict temp config: %s", string(output))
		}

		// Use sudo to move temp file to final location
		// #nosec G204 -- config path is derived from validated peer name
		cmd := execCommand("mv", tmpPath, configPath)
		if output, err := cmd.CombinedOutput(); err != nil {
			_ = execCommand("rm", "-f", tmpPath).Run()
			return nil, "", fmt.Errorf("failed to update config with sudo: %s", string(output))
		}

		logger.Info("Updated %s: Endpoint = %s:%s (resolved from %s)", configPath, ipv4s[0], port, hostname)
	}

	return ipv4s, dnsEndpoint, nil
}

// verifyAndFailoverEndpoint verifies WireGuard handshake and implements failover
// through all resolved IPs using 'wg set' if initial endpoint doesn't work
func verifyAndFailoverEndpoint(namespace, peerName string, resolvedIPs []string, originalEndpoint string) error {
	// Extract port from original endpoint
	var port string
	if colonIdx := strings.LastIndex(originalEndpoint, ":"); colonIdx > 0 {
		port = originalEndpoint[colonIdx+1:]
	} else {
		return fmt.Errorf("invalid endpoint format: %s", originalEndpoint)
	}

	// Get peer public key. Variant-aware: tries wg, falls back to awg.
	output, err := wgShowInterface(namespace, peerName, "peers")
	if err != nil {
		return fmt.Errorf("failed to get peer public key: %v", err)
	}

	peerPublicKey := strings.TrimSpace(string(output))
	if peerPublicKey == "" {
		return fmt.Errorf("no peer public key found")
	}

	// Try each IP until we get a successful handshake.
	//
	// AWG note: this whole loop runs inside `ip netns exec <namespace>`
	// for an overlay per-peer namespace. Per-peer namespaces are
	// vanilla-WG by convention (the commercial VPN providers we exit
	// through do not ship AmneziaWG configs), so calling `wg set`
	// directly is correct and we deliberately don't add an awg fallback
	// here. If a future provider needs AWG-in-namespace, this needs to
	// become variant-aware alongside the namespace bring-up code.
	for i, ip := range resolvedIPs {
		logger.Info("Testing endpoint %s:%s (%d/%d) for %s...", ip, port, i+1, len(resolvedIPs), peerName)

		// If not first IP, update endpoint with wg set
		if i > 0 {
			// #nosec G204 -- validated parameters
			setCmd := execCommand("ip", "netns", "exec", namespace, "wg", "set", peerName,
				"peer", peerPublicKey, "endpoint", fmt.Sprintf("%s:%s", ip, port))
			if output, err := setCmd.CombinedOutput(); err != nil {
				logger.Warning("Failed to set endpoint %s:%s: %s", ip, port, string(output))
				continue
			}
			logger.Info("Updated endpoint to %s:%s", ip, port)
		}

		// Wait for handshake (5-10 seconds)
		time.Sleep(8 * time.Second)

		// Check for handshake and transfer. Variant-aware.
		showOutput, err := wgShowInterface(namespace, peerName)
		if err != nil {
			logger.Warning("Failed to check WireGuard status: %v", err)
			continue
		}

		wgOutput := string(showOutput)
		hasHandshake := strings.Contains(wgOutput, "latest handshake:")
		hasTransfer := strings.Contains(wgOutput, "transfer:")

		// Parse handshake time to verify it's recent (not from previous connection)
		handshakeRecent := false
		for _, line := range strings.Split(wgOutput, "\n") {
			if strings.Contains(line, "latest handshake:") {
				// If line doesn't contain "ago" or contains "second" or "minute" it's recent
				if !strings.Contains(line, "ago") ||
					strings.Contains(line, "second") ||
					strings.Contains(line, "minute") {
					handshakeRecent = true
				}
				break
			}
		}

		if hasHandshake && handshakeRecent && hasTransfer {
			logger.Info("Endpoint %s:%s works - handshake successful with transfer", ip, port)
			return nil
		}

		logger.Warning("Endpoint %s:%s failed (handshake: %v, recent: %v, transfer: %v)",
			ip, port, hasHandshake, handshakeRecent, hasTransfer)
	}

	return fmt.Errorf("all %d endpoints failed for %s", len(resolvedIPs), peerName)
}
