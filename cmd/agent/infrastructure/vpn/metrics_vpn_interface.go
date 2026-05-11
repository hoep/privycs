package vpn

import (
	"database/sql"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// getVPNInterfaceMetrics gets metrics using command-line fallback or database
func (ws *MetricsWebSocketService) getVPNInterfaceMetrics() []VPNInterfaceMetrics {
	if ws.db == nil {
		return ws.getVPNInterfaceMetricsFromCommand()
	}

	return ws.getVPNInterfaceMetricsFromDB()
}

// getVPNInterfaceMetricsFromCommand gets metrics using command-line fallback.
// Merges both `wg show all` (WireGuard) and `awg show all` (AmneziaWG) so
// both variants appear in the metrics. wg and awg are mutually blind because
// they use separate netlink families.
func (ws *MetricsWebSocketService) getVPNInterfaceMetricsFromCommand() []VPNInterfaceMetrics {
	interfaces := []VPNInterfaceMetrics{}

	wgOut, _ := exec.Command("sudo", "wg", "show", "all").Output()
	awgOut, _ := exec.Command("sudo", "awg", "show", "all").Output()
	combined := string(wgOut)
	if len(awgOut) > 0 {
		if combined != "" && !strings.HasSuffix(combined, "\n") {
			combined += "\n"
		}
		combined += string(awgOut)
	}
	if combined == "" {
		return interfaces
	}

	lines := strings.Split(combined, "\n")
	return ws.parseWGInterfaceOutput(lines, interfaces)
}

// parseWGInterfaceOutput parses wg command output into interface metrics
func (ws *MetricsWebSocketService) parseWGInterfaceOutput(lines []string, interfaces []VPNInterfaceMetrics) []VPNInterfaceMetrics {
	var currentInterface string
	var totalPeers int
	var activePeers int
	var lastHandshake time.Time
	var rxBytes, txBytes uint64

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "interface: ") {
			interfaces = ws.finalizeCurrentInterface(interfaces, currentInterface,
				activePeers, totalPeers, lastHandshake, rxBytes, txBytes)
			currentInterface, totalPeers, lastHandshake, rxBytes, txBytes = ws.resetInterfaceCounters(line)
			activePeers = 0
		} else {
			activePeers, totalPeers, lastHandshake, rxBytes, txBytes = ws.processWGOutputLine(
				line, activePeers, totalPeers, lastHandshake, rxBytes, txBytes)
		}
	}

	return ws.finalizeCurrentInterface(interfaces, currentInterface,
		activePeers, totalPeers, lastHandshake, rxBytes, txBytes)
}

// processWGOutputLine processes a single line from wg command output
func (ws *MetricsWebSocketService) processWGOutputLine(line string, activePeers, totalPeers int,
	lastHandshake time.Time, rxBytes, txBytes uint64) (int, int, time.Time, uint64, uint64) {
	if strings.HasPrefix(line, "peer: ") {
		totalPeers++
	} else if strings.HasPrefix(line, "latest handshake: ") {
		handshakeStr := strings.TrimPrefix(line, "latest handshake: ")
		if ws.isRecentHandshake(handshakeStr) {
			activePeers++
		}
		peerHandshake := ws.parseHandshakeTime(line)
		if peerHandshake.After(lastHandshake) {
			lastHandshake = peerHandshake
		}
	} else if strings.HasPrefix(line, "transfer: ") {
		rxBytes, txBytes = ws.parseTransferBytes(line)
	}
	return activePeers, totalPeers, lastHandshake, rxBytes, txBytes
}

// finalizeCurrentInterface adds current interface to metrics if it exists
func (ws *MetricsWebSocketService) finalizeCurrentInterface(interfaces []VPNInterfaceMetrics,
	currentInterface string, activePeers, totalPeers int, lastHandshake time.Time,
	rxBytes, txBytes uint64) []VPNInterfaceMetrics {
	if currentInterface != "" {
		interfaces = append(interfaces, ws.createInterfaceMetrics(
			currentInterface, activePeers, totalPeers, lastHandshake, rxBytes, txBytes))
	}
	return interfaces
}

// getVPNInterfaceMetricsFromDB gets metrics from database
func (ws *MetricsWebSocketService) getVPNInterfaceMetricsFromDB() []VPNInterfaceMetrics {
	interfaces := []VPNInterfaceMetrics{}

	// Skip database operations in WebSocket-only mode
	if ws.db == nil {
		return interfaces
	}

	rows, err := ws.db.Query(`
		SELECT
			i.interface_name,
			i.interface_type,
			i.status,
			COUNT(CASE WHEN p.is_connected THEN 1 END) as connected_peers,
			MAX(p.last_handshake) as last_handshake,
			COALESCE(SUM(p.rx_bytes), 0) as rx_bytes,
			COALESCE(SUM(p.tx_bytes), 0) as tx_bytes
		FROM wireguard_interfaces i
		LEFT JOIN wireguard_peers p ON i.id = p.interface_id
		WHERE i.agent_id = $1
		GROUP BY i.interface_name, i.interface_type, i.status`,
		ws.agentID,
	)
	if err != nil {
		// log.Printf("Error querying interface metrics: %v", err)
		return interfaces
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	for rows.Next() {
		var iface VPNInterfaceMetrics
		var lastHandshake sql.NullTime
		err := rows.Scan(
			&iface.Name,
			&iface.Type,
			&iface.Status,
			&iface.ConnectedPeers,
			&lastHandshake,
			&iface.RxBytes,
			&iface.TxBytes,
		)
		if err != nil {
			// log.Printf("Error scanning interface metrics: %v", err)
			continue
		}
		if lastHandshake.Valid {
			iface.LastHandshake = lastHandshake.Time
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces
}

// createInterfaceMetrics creates a VPNInterfaceMetrics instance
func (ws *MetricsWebSocketService) createInterfaceMetrics(name string, connectedPeers, totalPeers int,
	lastHandshake time.Time, rxBytes, txBytes uint64) VPNInterfaceMetrics {
	return VPNInterfaceMetrics{
		Name:           name,
		Type:           "wireguard",
		Status:         "active",
		ConnectedPeers: connectedPeers,
		TotalPeers:     totalPeers,
		LastHandshake:  lastHandshake,
		RxBytes:        rxBytes,
		TxBytes:        txBytes,
	}
}

// resetInterfaceCounters resets counters for a new interface
func (ws *MetricsWebSocketService) resetInterfaceCounters(line string) (string, int, time.Time, uint64, uint64) {
	return strings.TrimPrefix(line, "interface: "), 0, time.Time{}, 0, 0
}

// parseHandshakeTime parses handshake timestamp from line
func (ws *MetricsWebSocketService) parseHandshakeTime(line string) time.Time {
	handshakeStr := strings.TrimPrefix(line, "latest handshake: ")
	if handshakeStr != "never" {
		if t, err := time.Parse("2006-01-02 15:04:05", handshakeStr); err == nil {
			return t
		}
	}
	return time.Time{}
}

// parseTransferBytes parses rx/tx bytes from transfer line
func (ws *MetricsWebSocketService) parseTransferBytes(line string) (uint64, uint64) {
	transferStr := strings.TrimPrefix(line, "transfer: ")
	parts := strings.Split(transferStr, " received, ")
	if len(parts) != 2 {
		return 0, 0
	}

	rxBytes := ws.parseByteValue(parts[0])
	txBytes := ws.parseByteValue(strings.TrimSuffix(parts[1], " sent"))
	return rxBytes, txBytes
}

// parseByteValue parses byte value with unit suffix
func (ws *MetricsWebSocketService) parseByteValue(input string) uint64 {
	cleanInput := strings.TrimSuffix(input, " KiB")
	cleanInput = strings.TrimSuffix(cleanInput, " MiB")
	cleanInput = strings.TrimSuffix(cleanInput, " GiB")

	if value, err := strconv.ParseUint(cleanInput, 10, 64); err == nil {
		return value * 1024 // Convert to bytes
	}
	return 0
}
