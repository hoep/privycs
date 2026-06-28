package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// MTUDiscoveryRequest is sent from gateway to agent
type MTUDiscoveryRequest struct {
	RequestID string               `json:"request_id"`
	Targets   []MTUDiscoveryTarget `json:"targets"`
}

// MTUDiscoveryTarget describes what to test
type MTUDiscoveryTarget struct {
	ID          string `json:"id"`            // unique ID for this target
	Name        string `json:"name"`          // display name
	TargetIP    string `json:"target_ip"`     // IP to ping
	TargetIPAlt string `json:"target_ip_alt"` // fallback IP (e.g. .254 if .1 fails)
	Namespace   string `json:"namespace"`     // network namespace (empty = host)
	SourceIF    string `json:"source_if"`     // source interface (optional)
	IPv6        bool   `json:"ipv6"`          // use ping6
	ConfigMTU   int    `json:"config_mtu"`    // currently configured MTU
}

// MTUDiscoveryProgress is sent back per step
type MTUDiscoveryProgress struct {
	RequestID  string `json:"request_id"`
	TargetID   string `json:"target_id"`
	Step       int    `json:"step"`
	TotalSteps int    `json:"total_steps"`
	TestingMTU int    `json:"testing_mtu"`
	Success    bool   `json:"success"`
	Message    string `json:"message"`
}

// MTUDiscoveryResult is the final result per target
type MTUDiscoveryResult struct {
	RequestID     string `json:"request_id"`
	TargetID      string `json:"target_id"`
	Name          string `json:"name"`
	DiscoveredMTU int    `json:"discovered_mtu"`
	ConfigMTU     int    `json:"config_mtu"`
	Delta         int    `json:"delta"`
	Status        string `json:"status"` // optimal, acceptable, problematic, failed
	Duration      int    `json:"duration_ms"`
	Error         string `json:"error,omitempty"`
}

// handleMTUDiscovery processes MTU discovery commands from gateway
func (w *WebSocketAgent) handleMTUDiscovery(data map[string]interface{}) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		logger.Error("Failed to marshal MTU discovery request: %v", err)
		return
	}

	var req MTUDiscoveryRequest
	if err := json.Unmarshal(jsonData, &req); err != nil {
		logger.Error("Failed to parse MTU discovery request: %v", err)
		return
	}

	logger.Info("MTU Discovery: starting %d targets (request=%s)", len(req.Targets), req.RequestID)

	// Process targets with limited concurrency
	sem := make(chan struct{}, 5)
	for _, target := range req.Targets {
		sem <- struct{}{}
		go func(t MTUDiscoveryTarget) {
			defer func() { <-sem }()
			w.discoverMTU(req.RequestID, t)
		}(target)
	}
	// Wait for all to finish
	for i := 0; i < cap(sem); i++ {
		sem <- struct{}{}
	}

	// Send completion
	_ = w.sendMessage(GatewayMessage{
		Type: "mtu_discovery_complete",
		Data: map[string]interface{}{
			"request_id": req.RequestID,
		},
	})
}

// discoverMTU performs binary search PMTU discovery for a single target
func (w *WebSocketAgent) discoverMTU(requestID string, target MTUDiscoveryTarget) {
	start := time.Now()

	// Pre-check: verify target is reachable with a small ping first
	// Try primary IP, then fallback to alternative (for subnet gateways: .1 then .254)
	if !w.pingWithSize(target, 8) && target.TargetIPAlt != "" {
		logger.Info("MTU Discovery: %s primary %s unreachable, trying alt %s", target.Name, target.TargetIP, target.TargetIPAlt)
		target.TargetIP = target.TargetIPAlt
		target.TargetIPAlt = ""
	}
	if !w.pingWithSize(target, 8) {
		duration := int(time.Since(start).Milliseconds())
		logger.Info("MTU Discovery: %s -> UNREACHABLE (%dms)", target.Name, duration)

		resultData, _ := json.Marshal(MTUDiscoveryResult{
			RequestID:     requestID,
			TargetID:      target.ID,
			Name:          target.Name,
			DiscoveredMTU: 0,
			ConfigMTU:     target.ConfigMTU,
			Delta:         0,
			Status:        "unreachable",
			Duration:      duration,
			Error:         "Peer not reachable (offline or no handshake)",
		})
		var resultMap map[string]interface{}
		_ = json.Unmarshal(resultData, &resultMap)
		_ = w.sendMessage(GatewayMessage{
			Type: "mtu_discovery_result",
			Data: resultMap,
		})
		return
	}

	// Determine search range
	minMTU := 576
	maxMTU := 1500
	if target.IPv6 {
		minMTU = 1280
	}

	headerSize := 28 // IPv4: 20 IP + 8 ICMP
	if target.IPv6 {
		headerSize = 48 // IPv6: 40 IP + 8 ICMPv6
	}

	totalSteps := 0
	for diff := maxMTU - minMTU; diff > 1; diff /= 2 {
		totalSteps++
	}

	step := 0
	for maxMTU-minMTU > 1 {
		mid := (minMTU + maxMTU) / 2
		step++
		payloadSize := mid - headerSize

		success := w.pingWithSize(target, payloadSize)

		// Send progress
		progressData, _ := json.Marshal(MTUDiscoveryProgress{
			RequestID:  requestID,
			TargetID:   target.ID,
			Step:       step,
			TotalSteps: totalSteps,
			TestingMTU: mid,
			Success:    success,
			Message:    fmt.Sprintf("Testing %d... %s", mid, map[bool]string{true: "OK", false: "Fragmented"}[success]),
		})
		var progressMap map[string]interface{}
		_ = json.Unmarshal(progressData, &progressMap)
		_ = w.sendMessage(GatewayMessage{
			Type: "mtu_discovery_progress",
			Data: progressMap,
		})

		if success {
			minMTU = mid
		} else {
			maxMTU = mid
		}
	}

	discoveredMTU := minMTU
	delta := discoveredMTU - target.ConfigMTU
	status := "optimal"
	if discoveredMTU < 1280 {
		status = "problematic"
	} else if discoveredMTU < 1420 {
		status = "acceptable"
	}

	duration := int(time.Since(start).Milliseconds())

	logger.Info("MTU Discovery: %s -> %d (config=%d, delta=%+d, status=%s, %dms)",
		target.Name, discoveredMTU, target.ConfigMTU, delta, status, duration)

	resultData, _ := json.Marshal(MTUDiscoveryResult{
		RequestID:     requestID,
		TargetID:      target.ID,
		Name:          target.Name,
		DiscoveredMTU: discoveredMTU,
		ConfigMTU:     target.ConfigMTU,
		Delta:         delta,
		Status:        status,
		Duration:      duration,
	})
	var resultMap map[string]interface{}
	_ = json.Unmarshal(resultData, &resultMap)
	_ = w.sendMessage(GatewayMessage{
		Type: "mtu_discovery_result",
		Data: resultMap,
	})
}

// pingWithSize sends a single ping with DF bit and specific payload size
func (w *WebSocketAgent) pingWithSize(target MTUDiscoveryTarget, payloadSize int) bool {
	pingCmd := "ping"
	if target.IPv6 {
		pingCmd = "ping6"
	}

	args := []string{"-M", "do", "-s", strconv.Itoa(payloadSize), "-c", "1", "-W", "2", target.TargetIP}

	var cmd *exec.Cmd
	switch {
	case target.Namespace != "":
		// Ping inside network namespace
		nsArgs := append([]string{"ip", "netns", "exec", target.Namespace, pingCmd}, args...)
		cmd = execCommand(nsArgs[0], nsArgs[1:]...)
	case target.SourceIF != "":
		// Ping from specific interface
		args = append([]string{"-I", target.SourceIF}, args...)
		cmd = execCommand(pingCmd, args...)
	default:
		cmd = execCommand(pingCmd, args...)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		outStr := strings.ToLower(string(output))
		// "Frag needed" or "too long" = MTU too large
		if strings.Contains(outStr, "frag needed") || strings.Contains(outStr, "too long") ||
			strings.Contains(outStr, "message too long") || strings.Contains(outStr, "packet too big") {
			return false
		}
		// Timeout or other error = consider as fragmentation issue
		return false
	}
	return true
}

// handleReadWireGuardPresharedKeys reads PSKs from running WireGuard interfaces
func (w *WebSocketAgent) handleReadWireGuardPresharedKeys(msg GatewayMessage) {
	iface, _ := msg.Data["args"].(map[string]interface{})
	if iface == nil {
		iface = msg.Data
	}
	interfaceName, _ := iface["interface"].(string)
	if interfaceName == "" {
		if args, ok := msg.Data["args"].(map[string]interface{}); ok {
			interfaceName, _ = args["interface"].(string)
		}
	}

	logger.Info("Reading PSKs from interface %s", interfaceName)

	// Variant-aware: tries wg first, falls back to awg for AmneziaWG interfaces.
	output, err := wgShowInterface("", interfaceName, "preshared-keys")
	if err != nil {
		logger.Error("Failed to read PSKs from %s: %v", interfaceName, err)
		_ = w.sendMessage(GatewayMessage{
			Type:      "response",
			RequestID: msg.RequestID,
			Data: map[string]interface{}{
				"success": false,
				"error":   fmt.Sprintf("wg show failed: %v", err),
			},
		})
		return
	}

	pskMap := make(map[string]interface{})
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 && parts[1] != "(none)" && parts[1] != "" {
			pskMap[parts[0]] = strings.TrimSpace(parts[1])
		}
	}

	logger.Info("Read %d PSKs from %s", len(pskMap), interfaceName)
	_ = w.sendMessage(GatewayMessage{
		Type:      "response",
		RequestID: msg.RequestID,
		Data: map[string]interface{}{
			"success":        true,
			"preshared_keys": pskMap,
		},
	})
}

// readWireGuardPresharedKeysCommand reads PSKs via command dispatch (returns CommandResult)
func (w *WebSocketAgent) readWireGuardPresharedKeysCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface"].(string)
	if interfaceName == "" {
		return &CommandResult{Success: false, Error: "interface name required"}
	}

	// Variant-aware: tries wg first, falls back to awg for AmneziaWG interfaces.
	output, err := wgShowInterface("", interfaceName, "preshared-keys")
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("wg show failed: %v", err)}
	}

	pskMap := make(map[string]interface{})
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 && parts[1] != "(none)" && strings.TrimSpace(parts[1]) != "" {
			pskMap[parts[0]] = strings.TrimSpace(parts[1])
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"preshared_keys": pskMap,
			"interface":      interfaceName,
			"count":          len(pskMap),
		},
	}
}

// updateInterfaceMTU updates the MTU in the .conf file and restarts the interface
func (w *WebSocketAgent) updateInterfaceMTU(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface"].(string)
	mtuFloat, _ := args["mtu"].(float64)
	mtu := int(mtuFloat)

	if interfaceName == "" || mtu < 1280 || mtu > 1500 {
		return &CommandResult{Success: false, Error: "invalid interface name or MTU value"}
	}

	// Probe both vanilla and AmneziaWG conf locations. The interface name
	// alone doesn't tell us which variant it is, so we try vanilla first
	// (more common) and fall back to AWG if the file isn't there. The
	// up/down restarts later in this function mirror the same probe.
	confPath := fmt.Sprintf("/etc/wireguard/%s.conf", interfaceName)
	isAWG := false
	if _, statErr := os.Stat(confPath); statErr != nil {
		awgPath := fmt.Sprintf("/etc/amnezia/amneziawg/%s.conf", interfaceName)
		if _, awgStatErr := os.Stat(awgPath); awgStatErr == nil {
			confPath = awgPath
			isAWG = true
		}
	}
	logger.Info("Updating MTU for %s to %d in %s (awg=%v)", interfaceName, mtu, confPath, isAWG)

	// Read current config
	cmd := execCommand("cat", confPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to read config: %v", err)}
	}

	// Update or insert MTU line in [Interface] section
	lines := strings.Split(string(output), "\n")
	var newLines []string
	mtuWritten := false
	inInterface := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if trimmed == "[Interface]" {
			inInterface = true
			newLines = append(newLines, line)
			continue
		}
		if strings.HasPrefix(trimmed, "[") && trimmed != "[Interface]" {
			// Entering a new section - if MTU not written yet, insert before this section
			if inInterface && !mtuWritten {
				newLines = append(newLines, fmt.Sprintf("MTU = %d", mtu))
				mtuWritten = true
			}
			inInterface = false
			newLines = append(newLines, line)
			continue
		}

		if inInterface && strings.HasPrefix(trimmed, "MTU") && strings.Contains(trimmed, "=") {
			// Replace existing MTU line
			newLines = append(newLines, fmt.Sprintf("MTU = %d", mtu))
			mtuWritten = true
			continue
		}

		newLines = append(newLines, line)
	}

	// If still in [Interface] and MTU not written (no [Peer] section yet or EOF)
	if !mtuWritten {
		// Insert after [Interface] line
		var finalLines []string
		for _, line := range newLines {
			finalLines = append(finalLines, line)
			if strings.TrimSpace(line) == "[Interface]" {
				finalLines = append(finalLines, fmt.Sprintf("MTU = %d", mtu))
				mtuWritten = true
			}
		}
		newLines = finalLines
	}

	// Write back
	newContent := strings.Join(newLines, "\n")
	if err := writeFileWithSudo(confPath, []byte(newContent), 0600); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to write config: %v", err)}
	}

	// Restart interface. Choose the quick binary that matches the conf
	// path we found above so we don't try wg-quick on an AWG conf (which
	// would silently no-op because wg-quick looks in /etc/wireguard).
	logger.Info("Restarting interface %s after MTU change (awg=%v)", interfaceName, isAWG)
	quickBin := "wg-quick"
	if isAWG {
		quickBin = "awg-quick"
	}
	downCmd := execCommand(quickBin, "down", interfaceName)
	_ = downCmd.Run() // Ignore error if not running

	upCmd := execCommand(quickBin, "up", interfaceName)
	upOutput, upErr := upCmd.CombinedOutput()
	if upErr != nil && !isAWG {
		// Fallback: maybe the conf moved between the read and the
		// restart, or the operator manually deleted /etc/wireguard
		// after we read it. Try the other variant before giving up.
		logger.Warning("wg-quick up failed for %s: %v - falling back to awg-quick", interfaceName, upErr)
		upCmd = execCommand("awg-quick", "up", interfaceName)
		upOutput, upErr = upCmd.CombinedOutput()
	}
	if upErr != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("interface restart failed: %v: %s", upErr, string(upOutput)),
		}
	}

	logger.Info("Interface %s restarted with MTU %d", interfaceName, mtu)
	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface": interfaceName,
			"mtu":       mtu,
			"restarted": true,
		},
	}
}
