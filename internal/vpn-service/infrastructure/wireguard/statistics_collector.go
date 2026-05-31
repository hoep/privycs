package wireguard

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/pkg/security"
)

// StatisticsCollector collects real-time WireGuard statistics
type StatisticsCollector struct {
	updateInterval time.Duration
}

// PeerStatistics represents detailed peer connection statistics
type PeerStatistics struct {
	PublicKey           string    `json:"public_key"`
	PresharedKey        string    `json:"preshared_key,omitempty"`
	Endpoint            string    `json:"endpoint,omitempty"`
	AllowedIPs          []string  `json:"allowed_ips"`
	LatestHandshake     time.Time `json:"latest_handshake"`
	TransferReceived    uint64    `json:"transfer_received"`
	TransferTransmitted uint64    `json:"transfer_transmitted"`
	PersistentKeepalive int       `json:"persistent_keepalive"`
	ConnectionStatus    string    `json:"connection_status"`
	LastSeen            time.Time `json:"last_seen"`
}

// InterfaceStatistics represents complete interface statistics with peers
type InterfaceStatistics struct {
	InterfaceName string           `json:"interface_name"`
	PublicKey     string           `json:"public_key"`
	ListeningPort int              `json:"listening_port"`
	FwMark        int              `json:"fw_mark"`
	Peers         []PeerStatistics `json:"peers"`
	TotalPeers    int              `json:"total_peers"`
	ActivePeers   int              `json:"active_peers"`
	LastUpdated   time.Time        `json:"last_updated"`
}

// NewStatisticsCollector creates a new statistics collector
func NewStatisticsCollector(updateInterval time.Duration) *StatisticsCollector {
	if updateInterval == 0 {
		updateInterval = 30 * time.Second // Default 30 seconds
	}
	return &StatisticsCollector{
		updateInterval: updateInterval,
	}
}

// CollectInterfaceStatistics collects statistics for a specific interface
func (sc *StatisticsCollector) CollectInterfaceStatistics(interfaceName string) (*InterfaceStatistics, error) {
	if err := sc.validateInterfaceName(interfaceName); err != nil {
		return nil, fmt.Errorf("invalid interface name: %w", err)
	}

	// Validate command
	if err := security.ValidateCommand("wg"); err != nil {
		return nil, fmt.Errorf("command validation failed: %w", err)
	}

	// Validate interface name for command injection
	if err := security.ValidateInterface(interfaceName); err != nil {
		return nil, fmt.Errorf("interface validation failed: %w", err)
	}

	// Execute wg show command for specific interface
	args := []string{"show", interfaceName, "dump"}
	if err := security.ValidateArguments(args); err != nil {
		return nil, fmt.Errorf("argument validation failed: %w", err)
	}

	cmd := exec.Command("wg", args...) // #nosec G204 -- arguments validated by security package
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to execute wg show: %w", err)
	}

	stats, err := sc.parseWireGuardOutput(interfaceName, string(output))
	if err != nil {
		return nil, fmt.Errorf("failed to parse WireGuard output: %w", err)
	}

	return stats, nil
}

// CollectAllStatistics collects statistics for all WireGuard interfaces
func (sc *StatisticsCollector) CollectAllStatistics() (map[string]*InterfaceStatistics, error) {
	// Validate command
	if err := security.ValidateCommand("wg"); err != nil {
		return nil, fmt.Errorf("command validation failed: %w", err)
	}

	args := []string{"show", "all", "dump"}
	if err := security.ValidateArguments(args); err != nil {
		return nil, fmt.Errorf("argument validation failed: %w", err)
	}

	cmd := exec.Command("wg", args...) // #nosec G204 -- arguments validated by security package
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to execute wg show all: %w", err)
	}

	return sc.parseAllWireGuardOutput(string(output))
}

// StartRealtimeCollection starts real-time statistics collection.
// The goroutine runs until ctx is cancelled.
func (sc *StatisticsCollector) StartRealtimeCollection(ctx context.Context, interfaceName string, callback func(*InterfaceStatistics, error)) {
	go func() {
		ticker := time.NewTicker(sc.updateInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				stats, err := sc.CollectInterfaceStatistics(interfaceName)
				callback(stats, err)
			}
		}
	}()
}

// parseWireGuardOutput parses the output from wg show dump for a single interface
func (sc *StatisticsCollector) parseWireGuardOutput(interfaceName, output string) (*InterfaceStatistics, error) {
	stats := &InterfaceStatistics{
		InterfaceName: interfaceName,
		Peers:         make([]PeerStatistics, 0),
		LastUpdated:   time.Now(),
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) == 0 {
		return stats, nil
	}

	// Parse interface line (first line)
	if len(lines) > 0 && lines[0] != "" {
		if err := sc.parseInterfaceLine(lines[0], stats); err != nil {
			return nil, fmt.Errorf("failed to parse interface line: %w", err)
		}
	}

	// Parse peer lines (remaining lines)
	for i := 1; i < len(lines); i++ {
		if lines[i] == "" {
			continue
		}
		peer, err := sc.parsePeerLine(lines[i])
		if err != nil {
			return nil, fmt.Errorf("failed to parse peer line %d: %w", i, err)
		}
		stats.Peers = append(stats.Peers, *peer)
	}

	// Calculate totals
	stats.TotalPeers = len(stats.Peers)
	stats.ActivePeers = sc.countActivePeers(stats.Peers)

	return stats, nil
}

// parseAllWireGuardOutput parses output for all interfaces
func (sc *StatisticsCollector) parseAllWireGuardOutput(output string) (map[string]*InterfaceStatistics, error) {
	allStats := make(map[string]*InterfaceStatistics)
	lines := strings.Split(strings.TrimSpace(output), "\n")
	currentInterface := ""

	for _, line := range lines {
		if line == "" {
			continue
		}

		interfaceName, parts := sc.parseWireGuardLine(line)
		if len(parts) < 1 {
			continue
		}

		// Ensure interface exists in stats map
		currentInterface = sc.ensureInterfaceExists(allStats, interfaceName, currentInterface)

		// Process the line based on its type
		sc.processWireGuardLine(allStats, interfaceName, line, parts)
	}

	// Calculate totals for all interfaces
	sc.calculateInterfaceTotals(allStats)
	return allStats, nil
}

// parseWireGuardLine splits and extracts interface name from line
func (sc *StatisticsCollector) parseWireGuardLine(line string) (string, []string) {
	parts := strings.Split(line, "\t")
	interfaceName := ""
	if len(parts) >= 1 {
		interfaceName = parts[0]
	}
	return interfaceName, parts
}

// ensureInterfaceExists creates interface entry if needed
func (sc *StatisticsCollector) ensureInterfaceExists(allStats map[string]*InterfaceStatistics, interfaceName, currentInterface string) string {
	if interfaceName != currentInterface {
		if _, exists := allStats[interfaceName]; !exists {
			allStats[interfaceName] = &InterfaceStatistics{
				InterfaceName: interfaceName,
				Peers:         make([]PeerStatistics, 0),
				LastUpdated:   time.Now(),
			}
		}
		return interfaceName
	}
	return currentInterface
}

// processWireGuardLine processes individual line as peer or interface data
func (sc *StatisticsCollector) processWireGuardLine(allStats map[string]*InterfaceStatistics, interfaceName, line string, parts []string) {
	if len(parts) >= 5 && parts[1] != "" { // Peer line
		if peer, err := sc.parsePeerLine(line); err == nil {
			allStats[interfaceName].Peers = append(allStats[interfaceName].Peers, *peer)
		}
	} else { // Interface line
		_ = sc.parseInterfaceLine(line, allStats[interfaceName])
	}
}

// calculateInterfaceTotals calculates total and active peer counts
func (sc *StatisticsCollector) calculateInterfaceTotals(allStats map[string]*InterfaceStatistics) {
	for _, stats := range allStats {
		stats.TotalPeers = len(stats.Peers)
		stats.ActivePeers = sc.countActivePeers(stats.Peers)
	}
}

// parseInterfaceLine parses interface information from wg dump output
func (sc *StatisticsCollector) parseInterfaceLine(line string, stats *InterfaceStatistics) error {
	parts := strings.Split(line, "\t")
	if len(parts) < 3 {
		return fmt.Errorf("invalid interface line format")
	}

	stats.PublicKey = parts[1]

	if parts[2] != "" {
		port, err := strconv.Atoi(parts[2])
		if err != nil {
			return fmt.Errorf("invalid listening port: %w", err)
		}
		stats.ListeningPort = port
	}

	if len(parts) > 3 && parts[3] != "" {
		fwmark, err := strconv.Atoi(parts[3])
		if err == nil {
			stats.FwMark = fwmark
		} else {
			_ = err // Explicitly ignore error for optional field
		}
	}

	return nil
}

// parsePeerLine parses peer information from wg dump output
func (sc *StatisticsCollector) parsePeerLine(line string) (*PeerStatistics, error) {
	parts := strings.Split(line, "\t")
	if len(parts) < 8 {
		return nil, fmt.Errorf("invalid peer line format: expected at least 8 parts, got %d", len(parts))
	}

	peer := &PeerStatistics{
		PublicKey:    parts[1],
		PresharedKey: parts[2],
		Endpoint:     parts[3],
		LastSeen:     time.Now(),
	}

	// Parse allowed IPs
	if parts[4] != "" {
		peer.AllowedIPs = strings.Split(parts[4], ",")
	}

	// Parse handshake and transfer data
	sc.parsePeerTimingData(peer, parts[5])
	sc.parsePeerTransferData(peer, parts[6], parts[7])
	sc.parsePeerKeepaliveData(peer, parts)

	peer.ConnectionStatus = sc.determineConnectionStatus(peer.LatestHandshake)
	return peer, nil
}

// parsePeerTimingData parses handshake timestamp
func (sc *StatisticsCollector) parsePeerTimingData(peer *PeerStatistics, handshakeStr string) {
	if handshakeStr != "" && handshakeStr != "0" {
		if timestamp, err := strconv.ParseInt(handshakeStr, 10, 64); err == nil {
			peer.LatestHandshake = time.Unix(timestamp, 0)
		}
	}
}

// parsePeerTransferData parses received and transmitted bytes
func (sc *StatisticsCollector) parsePeerTransferData(peer *PeerStatistics, receivedStr, transmittedStr string) {
	if receivedStr != "" {
		if received, err := strconv.ParseUint(receivedStr, 10, 64); err == nil {
			peer.TransferReceived = received
		}
	}
	if transmittedStr != "" {
		if transmitted, err := strconv.ParseUint(transmittedStr, 10, 64); err == nil {
			peer.TransferTransmitted = transmitted
		}
	}
}

// parsePeerKeepaliveData parses persistent keepalive setting
func (sc *StatisticsCollector) parsePeerKeepaliveData(peer *PeerStatistics, parts []string) {
	if len(parts) > 8 && parts[8] != "" && parts[8] != "0" {
		if keepalive, err := strconv.Atoi(parts[8]); err == nil {
			peer.PersistentKeepalive = keepalive
		}
	}
}

// determineConnectionStatus determines if a peer is connected based on handshake time
func (sc *StatisticsCollector) determineConnectionStatus(lastHandshake time.Time) string {
	if lastHandshake.IsZero() {
		return "never_connected"
	}

	timeSince := time.Since(lastHandshake)
	if timeSince <= 2*time.Minute {
		return "connected"
	} else if timeSince <= 5*time.Minute {
		return "recently_connected"
	} else if timeSince <= 15*time.Minute {
		return "stale"
	}

	return "disconnected"
}

// countActivePeers counts peers that are currently active
func (sc *StatisticsCollector) countActivePeers(peers []PeerStatistics) int {
	count := 0
	for _, peer := range peers {
		if peer.ConnectionStatus == "connected" || peer.ConnectionStatus == "recently_connected" {
			count++
		}
	}
	return count
}

// validateInterfaceName validates interface name format
func (sc *StatisticsCollector) validateInterfaceName(name string) error {
	if name == "" {
		return fmt.Errorf("interface name cannot be empty")
	}
	if len(name) > 15 {
		return fmt.Errorf("interface name too long")
	}
	return nil
}

// ConvertToEntityStats converts to domain entity statistics
func (sc *StatisticsCollector) ConvertToEntityStats(stats *InterfaceStatistics) *entities.InterfaceStats {
	if stats == nil {
		return &entities.InterfaceStats{}
	}

	var totalRx, totalTx uint64
	var lastHandshake time.Time

	for _, peer := range stats.Peers {
		totalRx += peer.TransferReceived
		totalTx += peer.TransferTransmitted

		if peer.LatestHandshake.After(lastHandshake) {
			lastHandshake = peer.LatestHandshake
		}
	}

	return &entities.InterfaceStats{
		BytesReceived:      totalRx,
		BytesTransmitted:   totalTx,
		PacketsReceived:    0, // Not available in WireGuard dump
		PacketsTransmitted: 0, // Not available in WireGuard dump
		PeersConnected:     stats.ActivePeers,
		TotalPeers:         stats.TotalPeers,
		LastHandshake:      lastHandshake,
	}
}
