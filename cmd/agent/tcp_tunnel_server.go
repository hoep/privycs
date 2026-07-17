package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// TCP TUNNEL SERVER (Agent-Side)
// ============================================================================
// For VPN clients behind strict firewalls that block ALL UDP traffic,
// this server provides a TCP-to-UDP bridge for WireGuard.
//
// Protocol: Length-prefixed framing
//   [2-byte big-endian length][UDP payload]
//
// The client connects via TCP, sends WireGuard packets with length headers,
// and the server forwards them as raw UDP to the local WireGuard port.
// Return traffic from WireGuard is sent back over TCP with length headers.
//
// Connection fallback chain:
//   1. Direct UDP (normal)
//   2. STUN-assisted UDP (NAT hole-punching)
//   3. TURN relay (gateway relays UDP)
//   4. TCP tunnel (this server - last resort)
// ============================================================================

// TCPTunnelServer wraps WireGuard UDP packets in length-prefixed TCP frames
type TCPTunnelServer struct {
	listener    net.Listener
	wgPort      int    // Local WireGuard UDP port to forward to
	listenPort  int    // TCP port to listen on
	listenAddr  string // Bind address
	mu          sync.RWMutex
	running     bool
	stopCh      chan struct{}
	activeConns sync.WaitGroup
	connCount   atomic.Int64
}

// NewTCPTunnelServer creates a new TCP tunnel server
func NewTCPTunnelServer(listenPort, wgPort int) *TCPTunnelServer {
	return &TCPTunnelServer{
		listenPort: listenPort,
		wgPort:     wgPort,
		listenAddr: "0.0.0.0",
	}
}

// Start begins listening for TCP tunnel connections
func (t *TCPTunnelServer) Start() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.running {
		return fmt.Errorf("TCP tunnel server already running")
	}

	addr := fmt.Sprintf("%s:%d", t.listenAddr, t.listenPort)
	listener, err := net.Listen("tcp4", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	t.listener = listener
	t.running = true
	t.stopCh = make(chan struct{})

	go t.acceptLoop()

	logger.Info("TCP tunnel server started on %s, forwarding to WireGuard UDP port %d", addr, t.wgPort)
	return nil
}

// Stop gracefully shuts down the TCP tunnel server
func (t *TCPTunnelServer) Stop() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running {
		return nil
	}

	close(t.stopCh)
	_ = t.listener.Close()
	t.running = false

	// Wait for active connections to finish (with timeout)
	done := make(chan struct{})
	go func() {
		t.activeConns.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		logger.Warning("TCP tunnel: some connections did not close within timeout")
	}

	logger.Info("TCP tunnel server stopped")
	return nil
}

// IsRunning returns whether the server is active
func (t *TCPTunnelServer) IsRunning() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.running
}

// ActiveConnections returns the number of active TCP tunnel connections
func (t *TCPTunnelServer) ActiveConnections() int64 {
	return t.connCount.Load()
}

// acceptLoop accepts incoming TCP connections
func (t *TCPTunnelServer) acceptLoop() {
	for {
		conn, err := t.listener.Accept()
		if err != nil {
			select {
			case <-t.stopCh:
				return
			default:
				logger.Error("TCP tunnel accept error: %v", err)
				continue
			}
		}

		t.activeConns.Add(1)
		t.connCount.Add(1)
		go t.handleConnection(conn)
	}
}

// handleConnection bridges a single TCP connection to WireGuard UDP
func (t *TCPTunnelServer) handleConnection(tcpConn net.Conn) {
	defer t.activeConns.Done()
	defer t.connCount.Add(-1)
	defer tcpConn.Close()

	clientAddr := tcpConn.RemoteAddr().String()
	logger.Info("TCP tunnel: new connection from %s", clientAddr)

	// Connect to local WireGuard UDP port
	wgAddr := fmt.Sprintf("127.0.0.1:%d", t.wgPort)
	udpAddr, err := net.ResolveUDPAddr("udp4", wgAddr)
	if err != nil {
		logger.Error("TCP tunnel: failed to resolve WireGuard address %s: %v", wgAddr, err)
		return
	}

	udpConn, err := net.DialUDP("udp4", nil, udpAddr)
	if err != nil {
		logger.Error("TCP tunnel: failed to connect to WireGuard at %s: %v", wgAddr, err)
		return
	}
	defer func() { _ = udpConn.Close() }()

	stopCh := make(chan struct{})
	var once sync.Once
	stop := func() { once.Do(func() { close(stopCh) }) }

	// TCP -> UDP: Read length-prefixed frames from TCP, send as UDP
	go func() {
		defer stop()
		buf := make([]byte, 65535+2) // Max UDP payload + 2-byte length header
		for {
			select {
			case <-stopCh:
				return
			case <-t.stopCh:
				return
			default:
			}

			// Read 2-byte length header
			_ = tcpConn.SetReadDeadline(time.Now().Add(120 * time.Second))
			_, err := io.ReadFull(tcpConn, buf[:2])
			if err != nil {
				if err != io.EOF {
					logger.Debug("TCP tunnel: TCP read header error from %s: %v", clientAddr, err)
				}
				return
			}

			length := binary.BigEndian.Uint16(buf[:2])
			if length == 0 {
				logger.Warning("TCP tunnel: invalid frame length %d from %s", length, clientAddr)
				return
			}

			// Read payload
			_, err = io.ReadFull(tcpConn, buf[2:2+length])
			if err != nil {
				logger.Debug("TCP tunnel: TCP read payload error from %s: %v", clientAddr, err)
				return
			}

			// Forward to WireGuard as raw UDP
			_ = udpConn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, err := udpConn.Write(buf[2 : 2+length]); err != nil {
				logger.Debug("TCP tunnel: UDP write error: %v", err)
				return
			}
		}
	}()

	// UDP -> TCP: Read UDP responses from WireGuard, send as length-prefixed TCP
	func() {
		defer stop()
		buf := make([]byte, 65535)
		for {
			select {
			case <-stopCh:
				return
			case <-t.stopCh:
				return
			default:
			}

			_ = udpConn.SetReadDeadline(time.Now().Add(120 * time.Second))
			n, err := udpConn.Read(buf)
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					continue
				}
				logger.Debug("TCP tunnel: UDP read error: %v", err)
				return
			}

			// Write length-prefixed frame to TCP
			header := make([]byte, 2)
			// #nosec G115 -- n is bounded by the 65535-byte UDP read buffer above
			binary.BigEndian.PutUint16(header, uint16(n))

			_ = tcpConn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, err := tcpConn.Write(header); err != nil {
				logger.Debug("TCP tunnel: TCP write header error: %v", err)
				return
			}
			if _, err := tcpConn.Write(buf[:n]); err != nil {
				logger.Debug("TCP tunnel: TCP write payload error: %v", err)
				return
			}
		}
	}()

	logger.Info("TCP tunnel: connection from %s closed", clientAddr)
}

// handleTCPTunnelsSync processes tcp_tunnels_sync messages from the gateway's
// LEGACY msg.Type router (multi-interface).
//
// The work now lives in tcpTunnelsSyncCommand, which the tracked path reaches
// through executeCommand. This wrapper keeps discarding the result, so an OLDER
// gateway that still pushes the bare msg.Type frame behaves exactly as before.
func (w *WebSocketAgent) handleTCPTunnelsSync(msg GatewayMessage) {
	_ = w.tcpTunnelsSyncCommand(msg.Data)
}

// tcpTunnelsSyncCommand reconciles the agent's TCP tunnels against the desired
// set pushed by the gateway, and reports the real outcome. Each tunnel entry
// maps a TCP port to a WireGuard UDP port for a specific interface.
//
// This is the body that used to sit inline in handleTCPTunnelsSync; the logic is
// unchanged. The only additions are the *CommandResult returns, which name the
// same two conditions the router path used to log and swallow.
//
// Its gate is ARGS-dependent and touches nothing: a nil map, or a map without a
// well-formed `tunnels` array, is rejected before the mutex is taken and before
// any tunnel is started or stopped. That is what makes it safe for
// TestTrackedBridgeTargetsAreAllLive, which runs every bridge target with an
// EMPTY payload against the real host.
func (w *WebSocketAgent) tcpTunnelsSyncCommand(args map[string]interface{}) *CommandResult {
	data := args
	if data == nil {
		logger.Warning("TCP tunnels sync: no data in message")
		return &CommandResult{
			Success: false,
			Error:   "tunnels is required - no payload was provided; no tunnel was changed",
		}
	}

	tunnelsRaw, ok := data["tunnels"].([]interface{})
	if !ok {
		logger.Warning("TCP tunnels sync: invalid tunnels field")
		return &CommandResult{
			Success: false,
			Error:   "tunnels is required and must be an array; no tunnel was changed",
		}
	}

	w.tcpTunnelMutex.Lock()
	defer w.tcpTunnelMutex.Unlock()

	if w.tcpTunnelServers == nil {
		w.tcpTunnelServers = make(map[int]*TCPTunnelServer)
	}

	// Build desired state from message
	desired := make(map[int]int) // tcp_port -> wg_port
	for _, raw := range tunnelsRaw {
		entry, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		tcpPortF, _ := entry["tcp_port"].(float64)
		wgPortF, _ := entry["wg_port"].(float64)
		ifName, _ := entry["interface_name"].(string)
		tcpPort := int(tcpPortF)
		wgPort := int(wgPortF)
		if tcpPort < 1 || tcpPort > 65535 || wgPort < 1 {
			continue
		}
		desired[tcpPort] = wgPort
		logger.Info("TCP tunnels sync: desired tunnel %s TCP:%d -> WG:%d", ifName, tcpPort, wgPort)
	}

	// Stop tunnels that are no longer desired
	for port, server := range w.tcpTunnelServers {
		if _, exists := desired[port]; !exists {
			logger.Info("TCP tunnels sync: stopping tunnel on TCP port %d", port)
			_ = server.Stop()
			delete(w.tcpTunnelServers, port)
		}
	}

	// Start or update desired tunnels
	var failed []string
	for tcpPort, wgPort := range desired {
		existing, running := w.tcpTunnelServers[tcpPort]
		if running && existing.IsRunning() && existing.wgPort == wgPort {
			// Already running with correct config
			continue
		}
		if running {
			_ = existing.Stop()
		}

		server := NewTCPTunnelServer(tcpPort, wgPort)
		if err := server.Start(); err != nil {
			logger.Error("TCP tunnels sync: failed to start tunnel on TCP:%d -> WG:%d: %v", tcpPort, wgPort, err)
			failed = append(failed, fmt.Sprintf("TCP:%d -> WG:%d (%v)", tcpPort, wgPort, err))
			continue
		}
		w.tcpTunnelServers[tcpPort] = server
	}

	logger.Info("TCP tunnels sync: %d active tunnels", len(w.tcpTunnelServers))

	// A tunnel that failed to bind is a tunnel that is NOT carrying traffic. The
	// router path could only log that and move on; the tracked path must not
	// report success for it. The loop above still `continue`s past each failure,
	// so the reconcile is as complete as it ever was -- the only change is that
	// the outcome is now told truthfully.
	if len(failed) > 0 {
		sort.Strings(failed)
		return &CommandResult{
			Success: false,
			Error: fmt.Sprintf("%d of %d desired tunnels failed to start: %s",
				len(failed), len(desired), strings.Join(failed, "; ")),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"desired_tunnels": len(desired),
			"active_tunnels":  len(w.tcpTunnelServers),
		},
	}
}

// handleTCPTunnelConfigSync processes tcp_tunnel_config_sync messages from gateway
func (w *WebSocketAgent) handleTCPTunnelConfigSync(msg GatewayMessage) {
	data := msg.Data
	if data == nil {
		logger.Warning("TCP tunnel config sync: no data in message")
		return
	}

	enabled, _ := data["tcp_tunnel_enabled"].(bool)
	portFloat, _ := data["tcp_tunnel_port"].(float64)
	port := int(portFloat)
	if port < 1 || port > 65535 {
		port = 8443
	}

	logger.Info("TCP tunnel config sync: enabled=%v port=%d", enabled, port)

	if enabled {
		// Determine WireGuard port to forward to (default 51820)
		wgPort := 51820

		if w.tcpTunnelServer != nil && w.tcpTunnelServer.IsRunning() {
			// Already running - stop and restart with new config
			_ = w.tcpTunnelServer.Stop()
		}

		server := NewTCPTunnelServer(port, wgPort)
		if err := server.Start(); err != nil {
			logger.Error("Failed to start TCP tunnel server: %v", err)
			return
		}
		w.tcpTunnelServer = server
	} else if w.tcpTunnelServer != nil && w.tcpTunnelServer.IsRunning() {
		_ = w.tcpTunnelServer.Stop()
		w.tcpTunnelServer = nil
	}
}
