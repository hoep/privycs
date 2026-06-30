package main

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ipsecConnectionTraffic holds per-connection traffic counters from child SAs
type ipsecConnectionTraffic struct {
	ConnectionName    string  `json:"connection_name"`
	RemoteID          string  `json:"remote_id"`
	VirtualIP         string  `json:"virtual_ip"`
	RemoteAddress     string  `json:"remote_address"`
	BytesIn           int64   `json:"bytes_in"`
	BytesOut          int64   `json:"bytes_out"`
	IsConnected       bool    `json:"is_connected"`
	LatencyMs         float64 `json:"latency_ms"`
	PacketLossPercent float64 `json:"packet_loss_percent"`
}

// ipsecInterfaceTraffic groups connections by interface
type ipsecInterfaceTraffic struct {
	InterfaceName string                   `json:"interface_name"`
	Connections   []ipsecConnectionTraffic `json:"connections"`
}

// collectAndSendIPSecMetricsFromOutput extracts traffic bytes from swanctl output
// and sends an ipsec_metrics message to gateway. Reuses the output already fetched
// by checkSAChanges() to avoid running swanctl twice per cycle.
func (m *ipsecSAMonitor) collectAndSendIPSecMetricsFromOutput(output string) {
	interfaces := parseIPSecTrafficMetrics(output)
	if len(interfaces) == 0 {
		return
	}

	// Ping each connected VIP to measure latency
	for i := range interfaces {
		for j := range interfaces[i].Connections {
			conn := &interfaces[i].Connections[j]
			if conn.IsConnected && conn.VirtualIP != "" {
				conn.LatencyMs = pingVPNPeer(conn.VirtualIP)
			}
			// IPSec packet loss: xfrm doesn't use dedicated interfaces in /proc/net/dev
			// so we cannot calculate packet loss the same way as WireGuard.
			// Set to 0.0 initially; future enhancement could use xfrm stats.
			conn.PacketLossPercent = 0.0
		}
	}

	// Count total connections for logging
	totalConns := 0
	for _, iface := range interfaces {
		totalConns += len(iface.Connections)
	}

	msg := GatewayMessage{
		Type:      "ipsec_metrics",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"metric_type": "ipsec_traffic",
			"interfaces":  interfaces,
		},
	}

	if err := m.agent.sendMessage(msg); err != nil {
		logger.Error("Failed to send ipsec_metrics: %v", err)
	} else {
		logger.Debug("IPSec metrics sent: %d connections across %d interfaces", totalConns, len(interfaces))
	}
}

// inBytesPattern matches the child SA inbound traffic line:
// "    in  ce4e3109, 1050486 bytes,  4566 packets,    39s ago"
var inBytesPattern = regexp.MustCompile(`in\s+[0-9a-f]+,\s+(\d+)\s+bytes`)

// outBytesPattern matches the child SA outbound traffic line:
// "    out 05e818b7, 4137621 bytes,  5850 packets,    25s ago"
var outBytesPattern = regexp.MustCompile(`out\s+[0-9a-f]+,\s+(\d+)\s+bytes`)

// parseIPSecTrafficMetrics extracts per-connection traffic from swanctl --list-sas output.
//
// Actual swanctl output format (strongSwan 5.9+):
//
//	ipsShield1: #779, ESTABLISHED, IKEv2, ...
//	  local  'ipsShield1.siteA.example.com' @ 203.0.113.7[4500]
//	  remote 'client-iphone-shielded@example.com' @ 192.0.2.46[57000] [10.100.126.2]
//	  ...
//	  ipsShield1-child: #362, reqid 2, INSTALLED, TUNNEL-in-UDP, ESP:AES_GCM_16-256
//	    installed 567s ago, rekeying in 2737s, expires in 3393s
//	    in  ce4e3109, 1050486 bytes,  4566 packets,    39s ago
//	    out 05e818b7, 4137621 bytes,  5850 packets,    25s ago
//	    local  0.0.0.0/0 ::/0
//	    remote 10.100.126.2/32
func parseIPSecTrafficMetrics(output string) []ipsecInterfaceTraffic {
	interfaceMap := make(map[string]*ipsecInterfaceTraffic)
	lines := strings.Split(output, "\n")

	var currentConn string
	var currentRemoteID string
	var currentVIP string
	var currentRemoteAddr string
	var inChildSA bool
	var childBytesIn int64
	var childBytesOut int64
	var gotIn, gotOut bool

	// flushChild stores the accumulated in/out bytes for the current child SA
	flushChild := func() {
		if !gotIn && !gotOut {
			return
		}
		ifaceName := currentConn
		if _, exists := interfaceMap[ifaceName]; !exists {
			interfaceMap[ifaceName] = &ipsecInterfaceTraffic{
				InterfaceName: ifaceName,
			}
		}
		interfaceMap[ifaceName].Connections = append(interfaceMap[ifaceName].Connections,
			ipsecConnectionTraffic{
				ConnectionName: currentConn,
				RemoteID:       currentRemoteID,
				VirtualIP:      currentVIP,
				RemoteAddress:  currentRemoteAddr,
				BytesIn:        childBytesIn,
				BytesOut:       childBytesOut,
				IsConnected:    true,
			})
		childBytesIn = 0
		childBytesOut = 0
		gotIn = false
		gotOut = false
		inChildSA = false
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// IKE SA header: "ipsShield1: #750, ESTABLISHED, IKEv2, ..."
		if !strings.HasPrefix(line, " ") && strings.Contains(trimmed, "ESTABLISHED") {
			// Flush any pending child SA before switching to new IKE SA
			flushChild()

			if colonIdx := strings.Index(trimmed, ":"); colonIdx > 0 {
				currentConn = trimmed[:colonIdx]
			}
			currentRemoteID = ""
			currentVIP = ""
			currentRemoteAddr = ""
			inChildSA = false
			continue
		}

		if currentConn == "" {
			continue
		}

		// IKE SA remote line (2 spaces):
		// "  remote 'user@domain' @ 2a03:...[4500] [10.100.126.2]"
		if strings.HasPrefix(line, "  remote ") && !strings.HasPrefix(line, "    ") {
			if idx1 := strings.Index(trimmed, "'"); idx1 >= 0 {
				if idx2 := strings.Index(trimmed[idx1+1:], "'"); idx2 >= 0 {
					currentRemoteID = trimmed[idx1+1 : idx1+1+idx2]
				}
			}
			currentRemoteAddr = extractRemoteAddressFromLine(trimmed)
			currentVIP = extractVIPFromBrackets(trimmed)
			continue
		}

		// Child SA header: "  ipsShield1-child: #362, reqid 2, INSTALLED, ..."
		// (indented 2 spaces at same level as IKE SA details)
		if strings.HasPrefix(line, "  ") && strings.Contains(trimmed, "INSTALLED") {
			// Flush previous child SA if any
			flushChild()
			inChildSA = true
			continue
		}

		if !inChildSA {
			continue
		}

		// Child SA remote traffic selector for VIP fallback
		if strings.HasPrefix(trimmed, "remote ") && currentVIP == "" {
			parts := strings.Fields(trimmed)
			if len(parts) >= 2 {
				currentVIP = extractVIPFromTrafficSelector(parts[1])
			}
			continue
		}

		// Child SA inbound traffic: "in  ce4e3109, 1050486 bytes,  4566 packets, ..."
		if matches := inBytesPattern.FindStringSubmatch(trimmed); len(matches) >= 2 {
			childBytesIn, _ = strconv.ParseInt(matches[1], 10, 64)
			gotIn = true
			continue
		}

		// Child SA outbound traffic: "out 05e818b7, 4137621 bytes,  5850 packets, ..."
		if matches := outBytesPattern.FindStringSubmatch(trimmed); len(matches) >= 2 {
			childBytesOut, _ = strconv.ParseInt(matches[1], 10, 64)
			gotOut = true
			continue
		}
	}

	// Flush last child SA
	flushChild()

	// Convert map to slice
	result := make([]ipsecInterfaceTraffic, 0, len(interfaceMap))
	for _, iface := range interfaceMap {
		result = append(result, *iface)
	}
	return result
}
