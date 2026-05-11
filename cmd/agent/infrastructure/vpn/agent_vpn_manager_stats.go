package vpn

import (
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// GetInterfaceStats returns VPN interface statistics for WebSocket metrics
func (avm *AgentVPNManager) GetInterfaceStats() []map[string]interface{} {
	return avm.getRealWireGuardStats()
}

// getRealWireGuardStats gets real WireGuard + AmneziaWG interface stats by
// parsing both `wg show` and `awg show` outputs. Separate netlink families
// mean each tool is blind to the other variant — we merge both outputs so
// AmneziaWG interfaces also show up in stats.
func (avm *AgentVPNManager) getRealWireGuardStats() []map[string]interface{} {
	stats := make([]map[string]interface{}, 0)

	wgOut, _ := exec.Command("sudo", "wg", "show").Output()
	awgOut, _ := exec.Command("sudo", "awg", "show").Output()
	combined := string(wgOut)
	if len(awgOut) > 0 {
		if combined != "" && !strings.HasSuffix(combined, "\n") {
			combined += "\n"
		}
		combined += string(awgOut)
	}
	if combined == "" {
		return stats
	}

	// Parse merged wg/awg output to count active/total peers and aggregate traffic per interface
	lines := strings.Split(combined, "\n")
	var currentInterface string
	interfaceStats := make(map[string]map[string]interface{})

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Interface line: "interface: wgMobile1"
		if strings.HasPrefix(line, "interface:") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				currentInterface = parts[1]
				interfaceStats[currentInterface] = map[string]interface{}{
					"connected":       0,
					"total":           0,
					"bytes_received":  int64(0),
					"bytes_sent":      int64(0),
					"throughput_mbps": 0.0,
					"latency_ms":      0.0,
				}
			}
			continue
		}

		// Peer line: "peer: ABC123..."
		if strings.HasPrefix(line, "peer:") && currentInterface != "" {
			if iface, exists := interfaceStats[currentInterface]; exists {
				iface["total"] = iface["total"].(int) + 1
			}
			continue
		}

		// Latest handshake line determines if peer is active
		if strings.Contains(line, "latest handshake:") && currentInterface != "" {
			handshakeText := strings.Split(line, "latest handshake:")[1]
			handshakeText = strings.TrimSpace(handshakeText)

			// Consider peer active if handshake is recent (< 5 minutes)
			if avm.isHandshakeActive(handshakeText) {
				if iface, exists := interfaceStats[currentInterface]; exists {
					iface["connected"] = iface["connected"].(int) + 1
				}
			}
		}

		// Transfer line: "transfer: 1.47 MiB received, 1.34 MiB sent"
		if strings.Contains(line, "transfer:") && currentInterface != "" {
			transferText := strings.Split(line, "transfer:")[1]
			transferText = strings.TrimSpace(transferText)

			if iface, exists := interfaceStats[currentInterface]; exists {
				rxBytes, txBytes := avm.parseTransferLine(transferText)
				iface["bytes_received"] = iface["bytes_received"].(int64) + rxBytes
				iface["bytes_sent"] = iface["bytes_sent"].(int64) + txBytes
			}
		}
	}

	// Convert to expected format
	for ifaceName, ifaceData := range interfaceStats {
		stats = append(stats, map[string]interface{}{
			"name":                ifaceName,
			"type":                "wireguard",
			"connected_peers":     ifaceData["connected"],
			"total_peers":         ifaceData["total"],
			"bytes_received":      ifaceData["bytes_received"],
			"bytes_sent":          ifaceData["bytes_sent"],
			"throughput_mbps":     ifaceData["throughput_mbps"],
			"latency_ms":          ifaceData["latency_ms"],
			"status":              "active",
			"last_handshake":      time.Now(),
			"packet_loss_percent": 0,
		})
	}

	return stats
}

// isHandshakeActive determines if a handshake timestamp indicates an active peer
func (avm *AgentVPNManager) isHandshakeActive(handshakeText string) bool {
	handshakeText = strings.ToLower(strings.TrimSpace(handshakeText))

	// Active if recent handshake
	if strings.Contains(handshakeText, "seconds ago") ||
		strings.Contains(handshakeText, "second ago") ||
		handshakeText == "now" {
		return true
	}

	// Active if within 5 minutes
	if strings.Contains(handshakeText, "minutes ago") ||
		strings.Contains(handshakeText, "minute ago") {
		// Parse minute count
		parts := strings.Fields(handshakeText)
		for i, part := range parts {
			if part == "minute" || part == "minutes" {
				if i > 0 {
					if minutes, err := strconv.Atoi(parts[i-1]); err == nil {
						return minutes <= 5
					}
				}
				break
			}
		}
	}

	// Everything else (hours, days) is inactive
	return false
}

// parseTransferLine parses WireGuard transfer line like "1.47 MiB received, 1.34 MiB sent"
func (avm *AgentVPNManager) parseTransferLine(transferText string) (rxBytes int64, txBytes int64) {
	// Split by comma to get received and sent parts
	parts := strings.Split(transferText, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)

		if strings.Contains(part, "received") {
			rxBytes = avm.parseDataSize(part)
		} else if strings.Contains(part, "sent") {
			txBytes = avm.parseDataSize(part)
		}
	}

	return rxBytes, txBytes
}

// parseDataSize converts data size strings like "1.47 MiB received" to bytes
func (avm *AgentVPNManager) parseDataSize(sizeText string) int64 {
	// Remove "received" or "sent" suffix
	sizeText = strings.ReplaceAll(sizeText, "received", "")
	sizeText = strings.ReplaceAll(sizeText, "sent", "")
	sizeText = strings.TrimSpace(sizeText)

	// Split into number and unit
	parts := strings.Fields(sizeText)
	if len(parts) != 2 {
		return 0
	}

	// Parse the number
	value, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return 0
	}

	unit := strings.ToLower(parts[1])

	// Convert to bytes based on unit
	switch unit {
	case "b":
		return int64(value)
	case "kib":
		return int64(value * 1024)
	case "mib":
		return int64(value * 1024 * 1024)
	case "gib":
		return int64(value * 1024 * 1024 * 1024)
	case "kb":
		return int64(value * 1000)
	case "mb":
		return int64(value * 1000 * 1000)
	case "gb":
		return int64(value * 1000 * 1000 * 1000)
	default:
		return 0
	}
}
