package main

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// PeerHealthReporter periodically checks health of ALL overlay peers
// (WireGuard, OpenVPN, IPSec) on this agent and reports results to the gateway.
// This replaces the gateway-side DirectHealthChecker which could only check local namespaces.
type PeerHealthReporter struct {
	agent      *WebSocketAgent
	interval   time.Duration
	intervalMu sync.RWMutex
	stopCh     chan struct{}
	restartCh  chan struct{}
	running    bool
	mu         sync.Mutex
}

// PeerHealthEntry represents the health status of a single peer
type PeerHealthEntry struct {
	PeerName      string  `json:"peer_name"`
	PeerID        int     `json:"peer_id"`
	InterfaceID   int     `json:"interface_id"`
	Namespace     string  `json:"namespace"`
	ExitType      string  `json:"exit_type"` // wireguard, openvpn, ipsec
	HealthStatus  string  `json:"health_status"`
	IsConnected   bool    `json:"is_connected"`
	LatencyMs     float64 `json:"latency_ms"`
	NamespaceUp   bool    `json:"namespace_up"`
	WireGuardUp   bool    `json:"wireguard_up"`
	LastHandshake bool    `json:"has_recent_handshake"`
	// Public keys (never private ones) of the running interface and of the
	// on-disk config, for the gateway's exit key drift check. Empty = unknown.
	LivePublicKey   string `json:"live_public_key,omitempty"`
	ConfigPublicKey string `json:"config_public_key,omitempty"`
}

// NewPeerHealthReporter creates a new peer health reporter
func NewPeerHealthReporter(agent *WebSocketAgent, interval time.Duration) *PeerHealthReporter {
	return &PeerHealthReporter{
		agent:     agent,
		interval:  interval,
		stopCh:    make(chan struct{}),
		restartCh: make(chan struct{}, 1),
	}
}

// Start begins the periodic health reporting loop
func (r *PeerHealthReporter) Start() {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return
	}
	r.running = true
	r.mu.Unlock()

	logger.Info("[PeerHealthReporter] Starting with %v interval", r.interval)
	go r.reportLoop()
}

// Stop stops the health reporter
func (r *PeerHealthReporter) Stop() {
	r.mu.Lock()
	if !r.running {
		r.mu.Unlock()
		return
	}
	r.running = false
	r.mu.Unlock()

	close(r.stopCh)
	logger.Info("[PeerHealthReporter] Stopped")
}

// UpdateInterval updates the health check interval
func (r *PeerHealthReporter) UpdateInterval(newInterval time.Duration) {
	r.intervalMu.Lock()
	old := r.interval
	r.interval = newInterval
	r.intervalMu.Unlock()

	if old != newInterval {
		logger.Info("[PeerHealthReporter] Interval changed: %v -> %v", old, newInterval)
		select {
		case r.restartCh <- struct{}{}:
		default:
		}
	}
}

func (r *PeerHealthReporter) getInterval() time.Duration {
	r.intervalMu.RLock()
	defer r.intervalMu.RUnlock()
	return r.interval
}

func (r *PeerHealthReporter) reportLoop() {
	// Initial delay to let namespaces start up
	select {
	case <-time.After(30 * time.Second):
	case <-r.stopCh:
		return
	}

	// Run immediately on first tick
	r.collectAndReport()

	ticker := time.NewTicker(r.getInterval())
	defer ticker.Stop()

	for {
		select {
		case <-r.stopCh:
			return
		case <-ticker.C:
			r.collectAndReport()
		case <-r.restartCh:
			ticker.Stop()
			ticker = time.NewTicker(r.getInterval())
		}
	}
}

// collectAndReport gathers health for all overlay peers and sends to gateway
func (r *PeerHealthReporter) collectAndReport() {
	var allEntries []PeerHealthEntry

	// Collect WireGuard overlay peer health
	wgEntries := r.collectWireGuardOverlayHealth()
	allEntries = append(allEntries, wgEntries...)

	// Collect OpenVPN overlay peer health
	ovpnEntries := r.collectOpenVPNOverlayHealth()
	allEntries = append(allEntries, ovpnEntries...)

	// Collect IPSec overlay peer health
	ipsecEntries := r.collectIPSecOverlayHealth()
	allEntries = append(allEntries, ipsecEntries...)

	if len(allEntries) == 0 {
		return
	}

	// Count stats for logging
	healthy, offline := 0, 0
	for _, e := range allEntries {
		if e.HealthStatus == "healthy" {
			healthy++
		} else {
			offline++
		}
	}

	logger.Info("[PeerHealthReporter] Checked %d peers: %d healthy, %d offline (WG:%d OVPN:%d IPSec:%d)",
		len(allEntries), healthy, offline, len(wgEntries), len(ovpnEntries), len(ipsecEntries))

	// Build entries as []interface{} for JSON serialization
	entriesData := make([]interface{}, len(allEntries))
	for i, e := range allEntries {
		entriesData[i] = healthEntryPayload(e)
	}

	// Send to gateway
	msg := GatewayMessage{
		Type: "peer_health_report",
		Data: map[string]interface{}{
			"peers":     entriesData,
			"timestamp": time.Now().Unix(),
		},
	}

	if err := r.agent.SendMessage(msg); err != nil {
		logger.Warning("[PeerHealthReporter] Failed to send health report: %v", err)
	}
}

// healthEntryPayload is the wire form of one PeerHealthEntry. Every field the
// gateway reads must be listed here: the report is sent as this map, not as the
// struct, so a field added only to PeerHealthEntry never reaches the gateway.
// The key fingerprints are included only when known.
func healthEntryPayload(e PeerHealthEntry) map[string]interface{} {
	m := map[string]interface{}{
		"peer_name":            e.PeerName,
		"peer_id":              e.PeerID,
		"interface_id":         e.InterfaceID,
		"namespace":            e.Namespace,
		"exit_type":            e.ExitType,
		"health_status":        e.HealthStatus,
		"is_connected":         e.IsConnected,
		"latency_ms":           e.LatencyMs,
		"namespace_up":         e.NamespaceUp,
		"wireguard_up":         e.WireGuardUp,
		"has_recent_handshake": e.LastHandshake,
	}
	if e.LivePublicKey != "" {
		m["live_public_key"] = e.LivePublicKey
	}
	if e.ConfigPublicKey != "" {
		m["config_public_key"] = e.ConfigPublicKey
	}
	return m
}

// collectWireGuardOverlayHealth checks all WireGuard overlay namespaces.
// Discovers namespaces from two sources:
// 1. overlayState (populated via overlay_config_sync from gateway)
// 2. Live system scan (finds namespaces not in state, e.g. manually created peers)
func (r *PeerHealthReporter) collectWireGuardOverlayHealth() []PeerHealthEntry {
	entries := make([]PeerHealthEntry, 0)
	var mu sync.Mutex
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 20)

	// Track which peer names we've already checked (from overlayState)
	checked := make(map[string]bool)

	// Source 1: overlayState peers (have metadata like PeerID, InterfaceID)
	if r.agent.overlayState != nil {
		for _, ns := range r.agent.overlayState.GetAllNamespaces() {
			if !ns.Autostart {
				continue
			}
			checked[ns.PeerName] = true

			wg.Add(1)
			go func(entry *OverlayNamespaceEntry) {
				defer wg.Done()
				semaphore <- struct{}{}
				defer func() { <-semaphore }()

				e := r.checkWireGuardNamespace(entry.PeerName, entry.PeerID, entry.InterfaceID)
				mu.Lock()
				entries = append(entries, e)
				mu.Unlock()
			}(ns)
		}
	}

	// Source 2: Live namespace scan — finds WG namespaces not in overlayState
	// This catches manually created peers and peers from separate autostart paths
	liveNamespaces := discoverWireGuardNamespaces()
	for _, peerName := range liveNamespaces {
		if checked[peerName] {
			continue
		}

		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			e := r.checkWireGuardNamespace(name, 0, 0)
			mu.Lock()
			entries = append(entries, e)
			mu.Unlock()
		}(peerName)
	}

	wg.Wait()
	return entries
}

// classifyNamespaceHealth maps the two namespace probes onto the (health_status,
// is_connected) pair reported for an overlay-provider exit.
//
// Its one invariant: healthy implies connected. Every exit-selection query ANDs
// the two columns, so a row that says "healthy but not connected" is a working
// exit that silently disappears from selection and from failover -- which is
// exactly what the previous independent derivation produced.
func classifyNamespaceHealth(pingOK, hasHandshake bool) (healthStatus string, isConnected bool) {
	if pingOK {
		// The ping runs inside the namespace, whose default route is the tunnel:
		// success proves the tunnel carries traffic end to end.
		return "healthy", true
	}
	// No usable path. The handshake still tells us whether a session exists, which
	// is worth reporting; selection rejects the exit either way.
	return "offline", hasHandshake
}

// checkWireGuardNamespace checks health of a single WireGuard namespace
func (r *PeerHealthReporter) checkWireGuardNamespace(peerName string, peerID, interfaceID int) PeerHealthEntry {
	namespace := namespacePrefix + peerName
	nsUp := IsNamespaceRunning(peerName)
	wgUp := IsWireGuardRunningInNamespace(peerName)

	var healthStatus string
	var isConnected bool
	var latencyMs float64
	var hasHandshake bool

	if nsUp && wgUp {
		isHealthy, lat := pingThroughNamespace(namespace)
		latencyMs = lat
		hasHandshake = checkHandshakeInNamespace(namespace)

		// health_status and is_connected used to be derived from two INDEPENDENT
		// probes -- health from the ping, connection from the handshake line. Every
		// exit-selection query ANDs the two columns, so whenever the probes
		// disagreed in the direction "ping fine, handshake line stale" the row
		// became is_connected=false AND health_status='healthy': a demonstrably
		// working exit, silently excluded from every selection and from failover.
		// Observed in production on 7 of 261 provider peers, each with a fresh
		// 9-45ms ping latency recorded alongside is_connected=false.
		//
		// The ping runs INSIDE the namespace, whose default route is the tunnel, so
		// a successful ping is proof that the tunnel carries traffic end to end.
		// That is a stronger statement than the handshake line, not a weaker one --
		// so a healthy exit is now connected by construction and the harmful
		// combination cannot be produced at all.
		//
		// The opposite pairing (handshake present, ping failing -> offline but
		// connected) is kept: it is informative and harmless, because selection
		// requires both and correctly rejects an exit that does not carry traffic.
		healthStatus, isConnected = classifyNamespaceHealth(isHealthy, hasHandshake)
	} else {
		healthStatus = "offline"
	}

	var livePub, configPub string
	if nsUp && wgUp {
		livePub = liveInterfacePublicKey(namespace, peerName)
	}
	configPub = configFilePublicKey(peerName)

	return PeerHealthEntry{
		LivePublicKey:   livePub,
		ConfigPublicKey: configPub,
		PeerName:        peerName,
		PeerID:          peerID,
		InterfaceID:     interfaceID,
		Namespace:       namespace,
		ExitType:        "wireguard",
		HealthStatus:    healthStatus,
		IsConnected:     isConnected,
		LatencyMs:       latencyMs,
		NamespaceUp:     nsUp,
		WireGuardUp:     wgUp,
		LastHandshake:   hasHandshake,
	}
}

// discoverWireGuardNamespaces finds all ns-* namespaces that have a WireGuard interface running
func discoverWireGuardNamespaces() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	var result []string
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		nsName := fields[0]
		// Only check ns-* namespaces (WireGuard overlay convention)
		if !strings.HasPrefix(nsName, "ns-") {
			continue
		}
		// Extract peer name from namespace (ns-AT-VIE-MV-V001 -> AT-VIE-MV-V001)
		peerName := strings.TrimPrefix(nsName, "ns-")
		if peerName == "" {
			continue
		}
		// Only include if WireGuard is running inside
		if IsWireGuardRunningInNamespace(peerName) {
			result = append(result, peerName)
		}
	}
	return result
}

// collectOpenVPNOverlayHealth checks all OpenVPN overlay namespaces
func (r *PeerHealthReporter) collectOpenVPNOverlayHealth() []PeerHealthEntry {
	if r.agent.ovpnOverlayState == nil {
		return nil
	}

	exits := r.agent.ovpnOverlayState.GetAllExits()
	if len(exits) == 0 {
		return nil
	}

	entries := make([]PeerHealthEntry, 0, len(exits))
	var mu sync.Mutex
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 20)

	for _, exit := range exits {
		if !exit.Autostart {
			continue
		}

		wg.Add(1)
		go func(e *OvpnOverlayExitEntry) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			namespace := "ns-" + e.ExitName
			nsUp := isOvpnNamespaceRunning(e.ExitName)

			var healthStatus string
			var isConnected bool
			var latencyMs float64

			if nsUp {
				isHealthy, lat := pingThroughNamespace(namespace)
				latencyMs = lat
				isConnected = isHealthy

				if isHealthy {
					healthStatus = "healthy"
				} else {
					healthStatus = "offline"
				}
			} else {
				healthStatus = "offline"
			}

			mu.Lock()
			entries = append(entries, PeerHealthEntry{
				PeerName:     e.ExitName,
				PeerID:       e.ExitID,
				Namespace:    namespace,
				ExitType:     "openvpn",
				HealthStatus: healthStatus,
				IsConnected:  isConnected,
				LatencyMs:    latencyMs,
				NamespaceUp:  nsUp,
			})
			mu.Unlock()
		}(exit)
	}

	wg.Wait()
	return entries
}

// collectIPSecOverlayHealth checks all IPSec overlay namespaces
func (r *PeerHealthReporter) collectIPSecOverlayHealth() []PeerHealthEntry {
	if r.agent.ipsecOverlayState == nil {
		return nil
	}

	exits := r.agent.ipsecOverlayState.GetAllExits()
	if len(exits) == 0 {
		return nil
	}

	entries := make([]PeerHealthEntry, 0, len(exits))
	var mu sync.Mutex
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 20)

	for _, exit := range exits {
		if !exit.Autostart {
			continue
		}

		wg.Add(1)
		go func(e *IPSecOverlayExitEntry) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			namespace := "ns-" + e.ExitName
			nsUp := isIPSecNamespaceRunning(e.ExitName)

			var healthStatus string
			var isConnected bool
			var latencyMs float64

			if nsUp {
				isHealthy, lat := pingThroughNamespace(namespace)
				latencyMs = lat
				isConnected = isHealthy

				if isHealthy {
					healthStatus = "healthy"
				} else {
					healthStatus = "offline"
				}
			} else {
				healthStatus = "offline"
			}

			mu.Lock()
			entries = append(entries, PeerHealthEntry{
				PeerName:     e.ExitName,
				PeerID:       e.ExitID,
				Namespace:    namespace,
				ExitType:     "ipsec",
				HealthStatus: healthStatus,
				IsConnected:  isConnected,
				LatencyMs:    latencyMs,
				NamespaceUp:  nsUp,
			})
			mu.Unlock()
		}(exit)
	}

	wg.Wait()
	return entries
}

// pingThroughNamespace performs a connectivity test inside a network namespace.
// Uses the persistent ns-checker subprocess (setns + TCP dial) instead of
// spawning external processes (sudo/ip/bash/openssl).
func pingThroughNamespace(namespace string) (bool, float64) {
	if namespace == "" {
		return false, 0
	}
	return GetNSChecker().Check(namespace, "1.1.1.1:443", 3*time.Second)
}

// checkHandshakeInNamespace checks if WireGuard has a recent handshake (< 3 min)
func checkHandshakeInNamespace(namespace string) bool {
	if namespace == "" {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Try wg show first, fall back to awg show for AmneziaWG namespaces.
	// Use execCommandContext (NOT a raw "sudo ..." exec): on a root agent it runs
	// the command directly. Wrapping in sudo as root triggers sudo's hostname
	// resolution ("unable to resolve host <name>") which, when DNS is slow, blocks
	// past this 5s timeout -> the check fails -> is_connected is wrongly reported
	// false for every overlay exit (observed on agent-privycs-us). The helper skips
	// sudo when already root and prepends it only for non-root agents.
	// #nosec G204 -- namespace is validated internal identifier
	cmd := execCommandContext(ctx, "ip", "netns", "exec", namespace, "wg", "show")
	output, err := cmd.Output()
	if err != nil {
		// #nosec G204 -- namespace is validated internal identifier
		awgCmd := execCommandContext(ctx, "ip", "netns", "exec", namespace, "awg", "show")
		output, err = awgCmd.Output()
		if err != nil {
			return false
		}
	}

	for _, line := range strings.Split(string(output), "\n") {
		if strings.Contains(line, "latest handshake:") && handshakeLineFresh(line) {
			return true
		}
	}

	return false
}

// handshakeLineFresh classifies a wg/awg "latest handshake: ..." line as fresh
// (<= ~3 minutes, so a live keepalive peer that rehandshakes ~every 2 min counts,
// but a stale one does not -- D6).
//
// CRITICAL ordering: wireguard-tools prints elapsed time as concatenated non-zero
// units, largest first ("30 minutes, 12 seconds ago"). The largest unit present
// therefore decides, so we MUST test minutes before seconds -- testing "second"
// first would pass "30 minutes, 12 seconds" as fresh because it contains "second".
func handshakeLineFresh(line string) bool {
	if strings.Contains(line, "hour") || strings.Contains(line, "day") {
		return false
	}
	if strings.Contains(line, "minute") {
		return handshakeMinutesAtMost(line, 3)
	}
	if strings.Contains(line, "second") {
		return true // seconds only -> under a minute
	}
	return false
}

// handshakeMinutesAtMost parses the leading minute count from a wg/awg
// "latest handshake: X minute[s], Y second[s] ago" line and reports whether it is
// <= max. Unparseable -> false (treat as stale rather than assume fresh).
func handshakeMinutesAtMost(line string, max int) bool {
	idx := strings.Index(line, "minute")
	if idx <= 0 {
		return false
	}
	// Walk back over the number immediately preceding "minute".
	j := idx - 1
	for j >= 0 && line[j] == ' ' {
		j--
	}
	end := j + 1
	for j >= 0 && line[j] >= '0' && line[j] <= '9' {
		j--
	}
	n, err := strconv.Atoi(line[j+1 : end])
	if err != nil {
		return false
	}
	return n <= max
}

// parsePingLatency extracts RTT from ping output (e.g., "time=12.3 ms")
func parsePingLatency(output string, fallback float64) float64 {
	for _, line := range strings.Split(output, "\n") {
		idx := strings.Index(line, "time=")
		if idx < 0 {
			continue
		}
		numStr := ""
		for i := idx + 5; i < len(line); i++ {
			c := line[i]
			if (c >= '0' && c <= '9') || c == '.' {
				numStr += string(c)
			} else {
				break
			}
		}
		if numStr != "" {
			if val, err := strconv.ParseFloat(numStr, 64); err == nil {
				return val
			}
		}
	}
	return fallback
}

// isOvpnNamespaceRunning checks if an OpenVPN overlay namespace exists
func isOvpnNamespaceRunning(exitName string) bool {
	namespace := "ns-" + exitName
	// #nosec G204 -- namespace is validated internal identifier
	cmd := exec.CommandContext(context.Background(), "ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(output), "\n") {
		// ip netns list output: "ns-name (id: N)" or just "ns-name"
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == namespace {
			return true
		}
	}
	return false
}

// isIPSecNamespaceRunning checks if an IPSec overlay namespace exists
func isIPSecNamespaceRunning(exitName string) bool {
	return isOvpnNamespaceRunning(exitName) // Same namespace check mechanism
}

// Helper to format namespace name consistently
func formatNamespace(peerName string) string {
	return fmt.Sprintf("ns-%s", peerName)
}
