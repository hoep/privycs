package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
)

// WireGuardProtocol implements VPNProtocol for WireGuard connections
type WireGuardProtocol struct {
	confPath    string
	ifaceName   string
	log         *Logger
	connectedAt time.Time
}

// NewWireGuardProtocol creates a new WireGuard protocol handler
func NewWireGuardProtocol(confPath, ifaceName string, log *Logger) *WireGuardProtocol {
	return &WireGuardProtocol{
		confPath:  confPath,
		ifaceName: ifaceName,
		log:       log,
	}
}

func (w *WireGuardProtocol) Name() string { return "wireguard" }

func (w *WireGuardProtocol) IsAvailable() bool {
	// On Windows: check for wireguard.exe (wg-quick doesn't exist)
	// On Unix: check for wg-quick
	if runtime.GOOS == "windows" {
		_, _, err := execSimple("where", "wireguard.exe")
		if err == nil {
			return true
		}
		// Check common install paths
		for _, p := range []string{
			`C:\Program Files\WireGuard\wireguard.exe`,
			`C:\Program Files (x86)\WireGuard\wireguard.exe`,
		} {
			if _, err := os.Stat(p); err == nil {
				return true
			}
		}
		return false
	}
	_, _, err := execSimple("which", "wg-quick")
	return err == nil
}

func (w *WireGuardProtocol) Up(ctx context.Context) error {
	// Regenerate config from enrolled state
	cfg, err := LoadEnrolledConfig()
	if err == nil && w.confPath != "" {
		_ = WriteWireGuardConf(cfg, w.confPath)
	}

	ensureResolvconf(w.log)

	if err := WireGuardUp(w.confPath, w.ifaceName, w.log); err != nil {
		return fmt.Errorf("wg-quick up failed: %w", err)
	}
	w.connectedAt = time.Now()

	// Router mode: enable IP forwarding + FORWARD/NAT rules + return route(s)
	// for the advertised downstream LAN. The .conf carries "Table = off" so
	// wg-quick installed no routes; this step adds exactly what the router needs.
	if cfg != nil && cfg.Router != nil {
		ApplyRouterForwarding(cfg.Router, w.ifaceName, w.log)
	}
	return nil
}

func (w *WireGuardProtocol) Down(ctx context.Context) error {
	// Router mode: remove forwarding BEFORE the interface goes down so the
	// return route(s) pointing at the interface can still be deleted cleanly.
	if cfg, err := LoadEnrolledConfig(); err == nil && cfg != nil && cfg.Router != nil {
		RemoveRouterForwarding(cfg.Router, w.ifaceName, w.log)
	}

	if err := WireGuardDown(w.confPath, w.ifaceName, w.log); err != nil {
		return fmt.Errorf("wg-quick down failed: %w", err)
	}
	w.connectedAt = time.Time{}
	return nil
}

func (w *WireGuardProtocol) Status() ProtocolStatus {
	isUp, wgOutput, _ := WireGuardStatus(w.ifaceName)
	status := ProtocolStatus{
		Connected: isUp,
		Protocol:  "wireguard",
	}

	if isUp {
		status.ConnectedAt = w.connectedAt.Format(time.RFC3339)

		for _, line := range strings.Split(wgOutput, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "endpoint:") {
				status.ServerAddress = strings.TrimSpace(strings.TrimPrefix(line, "endpoint:"))
			}
			if strings.HasPrefix(line, "latest handshake:") {
				status.LastHandshake = strings.TrimSpace(strings.TrimPrefix(line, "latest handshake:"))
			}
			if strings.HasPrefix(line, "transfer:") {
				status.BytesRx, status.BytesTx = parseWgTransfer(line)
			}
		}
	}

	cfg, _ := LoadEnrolledConfig()
	if cfg != nil {
		status.LocalAddress = cfg.Interface.Address
		if !isUp {
			status.ServerAddress = cfg.Peer.Endpoint
		}
	}

	return status
}

func (w *WireGuardProtocol) Configure(cfg []byte) error {
	// WireGuard config is already managed through the EnrolledConfig
	return nil
}

// parseWgTransfer extracts bytes from "transfer: X received, Y sent"
func parseWgTransfer(line string) (rx, tx int64) {
	line = strings.TrimSpace(strings.TrimPrefix(line, "transfer:"))
	parts := strings.Split(line, ",")
	if len(parts) >= 1 {
		rx = parseBytes(strings.TrimSpace(parts[0]))
	}
	if len(parts) >= 2 {
		tx = parseBytes(strings.TrimSpace(parts[1]))
	}
	return
}

// parseBytes converts human-readable byte strings to int64
func parseBytes(s string) int64 {
	s = strings.TrimSuffix(s, " received")
	s = strings.TrimSuffix(s, " sent")
	s = strings.TrimSpace(s)

	multiplier := int64(1)
	switch {
	case strings.HasSuffix(s, " KiB"):
		multiplier = 1024
		s = strings.TrimSuffix(s, " KiB")
	case strings.HasSuffix(s, " MiB"):
		multiplier = 1024 * 1024
		s = strings.TrimSuffix(s, " MiB")
	case strings.HasSuffix(s, " GiB"):
		multiplier = 1024 * 1024 * 1024
		s = strings.TrimSuffix(s, " GiB")
	case strings.HasSuffix(s, " B"):
		s = strings.TrimSuffix(s, " B")
	}

	var val float64
	_, _ = fmt.Sscan(s, &val)
	return int64(val * float64(multiplier))
}
