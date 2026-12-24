package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/hoep/privycs/internal/version"
)

// ============================================================================
// DAEMON MODE
// ============================================================================
// Runs privycs-connect as a background daemon with JSON IPC over Unix socket
// (or named pipe on Windows). The Tauri desktop app communicates with this
// daemon to control VPN connections.

const (
	// Socket paths
	unixSocketPath  = "/var/run/privycs-connect.sock"
	windowsPipeName = `\\.\pipe\privycs-connect`
)

// DaemonState holds the daemon's runtime state
type DaemonState struct {
	mu              sync.RWMutex
	protocolManager *ProtocolManager
	enrollment      *ConnectState
	enrolledConfig  *EnrolledConfig
	log             *Logger
	killSwitch      *KillSwitch
	autoConnect     *AutoConnectManager
	listeners       []net.Listener
}

// IPCRequest is the JSON request format from GUI to daemon
type IPCRequest struct {
	Command string          `json:"command"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// IPCResponse is the JSON response format from daemon to GUI
type IPCResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// DaemonStatusResponse is the full status returned by the "status" command
type DaemonStatusResponse struct {
	Version            string         `json:"version"`
	Enrolled           bool           `json:"enrolled"`
	GatewayURL         string         `json:"gateway_url,omitempty"`
	AgentID            string         `json:"agent_id,omitempty"`
	PeerID             int            `json:"peer_id,omitempty"`
	ActiveProtocol     string         `json:"active_protocol"`
	AvailableProtocols []string       `json:"available_protocols"`
	Connection         ProtocolStatus `json:"connection"`
	KillSwitchEnabled  bool           `json:"kill_switch_enabled"`
	AutoConnectEnabled bool           `json:"auto_connect_enabled"`
	Uptime             string         `json:"uptime,omitempty"`
}

// RunDaemon starts the daemon mode
func RunDaemon(log *Logger) error {
	log.Info("privycs-connect daemon %s starting", version.GetVersionString())

	// Initialize protocol manager
	pm := NewProtocolManager(log)

	// Enable file logging for the daemon
	_ = ensureStateDir()
	log.EnableFileLogging(statePath("daemon.log"))
	defer log.Close()

	// Initialize daemon state
	daemon := &DaemonState{
		protocolManager: pm,
		log:             log,
		killSwitch:      NewKillSwitch(log),
		autoConnect:     NewAutoConnectManager(log),
	}

	// Register protocols
	confPath := statePath("privycs0.conf")
	ifaceName := "privycs0"

	if state, err := LoadState(); err == nil {
		daemon.enrollment = state
		if state.InterfName != "" {
			ifaceName = state.InterfName
		}
	}
	if cfg, err := LoadEnrolledConfig(); err == nil {
		daemon.enrolledConfig = cfg
	}

	pm.Register(NewWireGuardProtocol(confPath, ifaceName, log))
	pm.Register(NewOpenVPNProtocol(log))
	pm.Register(NewIPSecProtocol(log))

	// Default to WireGuard
	activeProto := loadActiveProtocol()
	if activeProto == "" {
		activeProto = "wireguard"
	}
	_ = pm.SetActive(activeProto)

	// Start IPC listener
	listener, err := daemon.startIPCListener()
	if err != nil {
		return fmt.Errorf("failed to start IPC listener: %w", err)
	}
	daemon.listeners = append(daemon.listeners, listener)
	log.Info("IPC listener started on %s", listener.Addr().String())

	// Start auto-connect monitor if enabled
	acConfig := loadAutoConnectConfig()
	if acConfig != nil && acConfig.Enabled {
		daemon.autoConnect.Start(acConfig, func() {
			log.Info("Auto-connect triggered")
			_ = daemon.protocolManager.Connect(context.Background())
		})
	}

	// Handle shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Info("Shutdown signal received")
		cancel()
		// Cleanup
		_ = daemon.protocolManager.Disconnect(context.Background())
		daemon.killSwitch.Disable()
		daemon.autoConnect.Stop()
		for _, l := range daemon.listeners {
			_ = l.Close()
		}
	}()

	// Accept connections
	daemon.acceptConnections(ctx, listener)

	log.Info("Daemon stopped")
	return nil
}

// startIPCListener creates the platform-specific IPC listener
func (d *DaemonState) startIPCListener() (net.Listener, error) {
	if runtime.GOOS == "windows" {
		// On Windows, use TCP on localhost (named pipes need winio library)
		return net.Listen("tcp", "127.0.0.1:51820")
	}

	// Unix socket
	_ = os.Remove(unixSocketPath) // Remove stale socket
	listener, err := net.Listen("unix", unixSocketPath)
	if err != nil {
		return nil, err
	}
	// Allow non-root users (the GUI app) to connect
	// #nosec G302 -- the IPC socket must be 0666 so the unprivileged GUI can reach the root daemon
	_ = os.Chmod(unixSocketPath, 0666)
	return listener, nil
}

// acceptConnections handles incoming IPC connections
func (d *DaemonState) acceptConnections(ctx context.Context, listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				d.log.Warning("Accept error: %v", err)
				continue
			}
		}
		go d.handleConnection(ctx, conn)
	}
}

// handleConnection processes a single IPC connection
func (d *DaemonState) handleConnection(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	decoder := json.NewDecoder(conn)
	encoder := json.NewEncoder(conn)

	for {
		var req IPCRequest
		if err := decoder.Decode(&req); err != nil {
			if err != io.EOF {
				d.log.Warning("IPC decode error: %v", err)
			}
			return
		}

		resp := d.handleCommand(ctx, &req)
		// An enrollment takes longer than the deadline set for the request.
		_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
		if err := encoder.Encode(resp); err != nil {
			d.log.Warning("IPC encode error: %v", err)
			return
		}
	}
}

// handleCommand dispatches an IPC command
func (d *DaemonState) handleCommand(ctx context.Context, req *IPCRequest) *IPCResponse {
	switch req.Command {
	case "status":
		return d.cmdDaemonStatus()
	case "connect":
		return d.cmdConnect(ctx, req.Params)
	case "disconnect":
		return d.cmdDisconnect(ctx)
	case "set_protocol":
		return d.cmdSetProtocol(req.Params)
	case "enroll":
		return d.cmdEnrollV2(ctx, req.Params)
	case "unenroll":
		return d.cmdUnenroll(ctx)
	case "kill_switch":
		return d.cmdKillSwitch(req.Params)
	case "auto_connect":
		return d.cmdAutoConnect(req.Params)
	case "logs":
		return d.cmdGetLogs()
	case "import_config":
		return d.cmdImportConfig(req.Params)
	case "gateways":
		return d.cmdGetGateways(ctx)
	default:
		return &IPCResponse{Error: "unknown command: " + req.Command}
	}
}

// ============================================================================
// Command Handlers
// ============================================================================

func (d *DaemonState) cmdDaemonStatus() *IPCResponse {
	d.mu.RLock()
	defer d.mu.RUnlock()

	status := DaemonStatusResponse{
		Version:            version.GetVersionString(),
		Enrolled:           d.enrollment != nil,
		ActiveProtocol:     d.protocolManager.ActiveName(),
		AvailableProtocols: d.protocolManager.Available(),
		Connection:         d.protocolManager.Status(),
		KillSwitchEnabled:  d.killSwitch.IsEnabled(),
		AutoConnectEnabled: d.autoConnect.IsRunning(),
	}

	if d.enrollment != nil {
		status.GatewayURL = d.enrollment.GatewayURL
		status.AgentID = d.enrollment.AgentID
		status.PeerID = d.enrollment.PeerID
	}

	return &IPCResponse{Success: true, Data: status}
}

func (d *DaemonState) cmdConnect(ctx context.Context, params json.RawMessage) *IPCResponse {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Optional: switch protocol before connecting
	if params != nil {
		var p struct {
			Protocol string `json:"protocol"`
		}
		_ = json.Unmarshal(params, &p)
		if p.Protocol != "" {
			_ = d.protocolManager.SetActive(p.Protocol)
			saveActiveProtocol(p.Protocol)
		}
	}

	// Enable kill switch if configured
	if d.killSwitch.IsEnabled() {
		d.killSwitch.Activate()
	}

	if err := d.protocolManager.Connect(ctx); err != nil {
		return &IPCResponse{Error: err.Error()}
	}

	// Update state
	if d.enrollment != nil {
		d.enrollment.LastConnect = time.Now()
		_ = SaveState(d.enrollment)
	}

	return &IPCResponse{Success: true, Data: d.protocolManager.Status()}
}

func (d *DaemonState) cmdDisconnect(ctx context.Context) *IPCResponse {
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.protocolManager.Disconnect(ctx); err != nil {
		return &IPCResponse{Error: err.Error()}
	}

	if d.killSwitch.IsEnabled() {
		d.killSwitch.Deactivate()
	}

	return &IPCResponse{Success: true}
}

func (d *DaemonState) cmdSetProtocol(params json.RawMessage) *IPCResponse {
	var p struct {
		Protocol string `json:"protocol"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.Protocol == "" {
		return &IPCResponse{Error: "protocol parameter required"}
	}

	if err := d.protocolManager.SetActive(p.Protocol); err != nil {
		return &IPCResponse{Error: err.Error()}
	}

	saveActiveProtocol(p.Protocol)
	d.log.Info("Active protocol changed to: %s", p.Protocol)
	return &IPCResponse{Success: true, Data: map[string]string{"protocol": p.Protocol}}
}

func (d *DaemonState) cmdEnrollV2(ctx context.Context, params json.RawMessage) *IPCResponse {
	var p struct {
		GatewayURL string `json:"gateway_url"`
		Token      string `json:"token"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return &IPCResponse{Error: "gateway_url and token required"}
	}

	if p.GatewayURL == "" || p.Token == "" {
		return &IPCResponse{Error: "gateway_url and token required"}
	}

	log := d.log

	err := RunEnrollV2(p.GatewayURL, p.Token, log)
	if errors.Is(err, errEnrollV2Unknown) {
		log.Info("Gateway without multi-protocol enrollment, enrolling with WireGuard")
		err = RunEnroll(p.GatewayURL, p.Token, log)
	}
	if err != nil {
		return &IPCResponse{Error: "enrollment failed: " + strings.TrimPrefix(err.Error(), "enrollment failed: ")}
	}

	// Reload state
	d.mu.Lock()
	defer d.mu.Unlock()
	d.enrollment, _ = LoadState()
	d.enrolledConfig, _ = LoadEnrolledConfig()

	return &IPCResponse{Success: true, Data: d.enrollment}
}

func (d *DaemonState) cmdUnenroll(ctx context.Context) *IPCResponse {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Disconnect first
	_ = d.protocolManager.Disconnect(ctx)
	d.killSwitch.Disable()

	if err := ClearState(); err != nil {
		return &IPCResponse{Error: err.Error()}
	}

	d.enrollment = nil
	d.enrolledConfig = nil

	return &IPCResponse{Success: true}
}

func (d *DaemonState) cmdKillSwitch(params json.RawMessage) *IPCResponse {
	var p struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return &IPCResponse{Error: "enabled parameter required"}
	}

	if p.Enabled {
		d.killSwitch.Enable()
	} else {
		d.killSwitch.Disable()
	}

	return &IPCResponse{Success: true, Data: map[string]bool{"kill_switch": p.Enabled}}
}

func (d *DaemonState) cmdAutoConnect(params json.RawMessage) *IPCResponse {
	var cfg AutoConnectConfig
	if err := json.Unmarshal(params, &cfg); err != nil {
		return &IPCResponse{Error: "invalid auto-connect config"}
	}

	saveAutoConnectConfig(&cfg)

	if cfg.Enabled {
		d.autoConnect.Start(&cfg, func() {
			d.log.Info("Auto-connect triggered")
			_ = d.protocolManager.Connect(context.Background())
		})
	} else {
		d.autoConnect.Stop()
	}

	return &IPCResponse{Success: true, Data: cfg}
}

func (d *DaemonState) cmdImportConfig(params json.RawMessage) *IPCResponse {
	var p struct {
		Protocol string `json:"protocol"` // wireguard or openvpn
		Content  string `json:"content"`  // raw config file content
		Filename string `json:"filename"` // original filename
	}
	if err := json.Unmarshal(params, &p); err != nil || p.Content == "" {
		return &IPCResponse{Error: "protocol and content required"}
	}

	if p.Protocol == "" {
		// Auto-detect from content
		switch {
		case strings.Contains(p.Content, "[Interface]"):
			p.Protocol = "wireguard"
		case strings.Contains(p.Content, "remote ") || strings.Contains(p.Content, "<ca>"):
			p.Protocol = "openvpn"
		default:
			return &IPCResponse{Error: "cannot detect protocol from config content"}
		}
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	switch p.Protocol {
	case "wireguard":
		confPath := statePath("privycs0.conf")
		if err := os.WriteFile(confPath, []byte(p.Content), 0600); err != nil {
			return &IPCResponse{Error: fmt.Sprintf("failed to write config: %v", err)}
		}
		_ = d.protocolManager.SetActive("wireguard")
		saveActiveProtocol("wireguard")
		d.log.Info("WireGuard config imported from %s (%d bytes)", p.Filename, len(p.Content))

	case "openvpn":
		ovpnPath := statePath("privycs0.ovpn")
		if err := os.WriteFile(ovpnPath, []byte(p.Content), 0600); err != nil {
			return &IPCResponse{Error: fmt.Sprintf("failed to write config: %v", err)}
		}
		_ = d.protocolManager.SetActive("openvpn")
		saveActiveProtocol("openvpn")
		d.log.Info("OpenVPN config imported from %s (%d bytes)", p.Filename, len(p.Content))

	default:
		return &IPCResponse{Error: "unsupported protocol: " + p.Protocol}
	}

	// Create enrollment state so daemon reports as "enrolled"
	state := &ConnectState{
		InterfName: "privycs0",
		EnrolledAt: time.Now(),
	}
	_ = SaveState(state)
	d.enrollment = state
	d.log.Info("Enrollment state created for imported config")

	return &IPCResponse{Success: true, Data: map[string]string{
		"protocol": p.Protocol,
		"filename": p.Filename,
		"message":  "Config imported. Use 'connect' to establish the tunnel.",
	}}
}

func (d *DaemonState) cmdGetLogs() *IPCResponse {
	// Return recent log entries from the log file
	logPath := statePath("daemon.log")
	// #nosec G304 -- privycs-connect reads its own config/state/update file at an internal path
	data, err := os.ReadFile(logPath)
	if err != nil {
		return &IPCResponse{Success: true, Data: "no logs available"}
	}

	// Return last 100 lines
	lines := splitLines(string(data))
	if len(lines) > 100 {
		lines = lines[len(lines)-100:]
	}

	return &IPCResponse{Success: true, Data: lines}
}

func (d *DaemonState) cmdGetGateways(ctx context.Context) *IPCResponse {
	if d.enrollment == nil {
		return &IPCResponse{Error: "not enrolled"}
	}

	// Fetch gateways from gateway API
	// This will be enhanced with actual API calls
	return &IPCResponse{Success: true, Data: []interface{}{}}
}

// ============================================================================
// State persistence helpers
// ============================================================================

func loadActiveProtocol() string {
	data, err := os.ReadFile(statePath("active-protocol"))
	if err != nil {
		return ""
	}
	return string(data)
}

func saveActiveProtocol(proto string) {
	_ = os.WriteFile(statePath("active-protocol"), []byte(proto), 0600)
}

func splitLines(s string) []string {
	var lines []string
	for _, line := range splitString(s, '\n') {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func splitString(s string, sep byte) []string {
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == sep {
			result = append(result, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		result = append(result, s[start:])
	}
	return result
}
