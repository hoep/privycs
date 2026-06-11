package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pion/stun/v2"
	"github.com/pion/turn/v3"
)

// ConnectionMethod describes how the proxy is connected to the server
type ConnectionMethod string

const (
	MethodDirect    ConnectionMethod = "direct"
	MethodSTUN      ConnectionMethod = "stun_assisted"
	MethodTURNRelay ConnectionMethod = "turn_relay"
	MethodTCPTunnel ConnectionMethod = "tcp_tunnel"
)

// Proxy is the local UDP proxy that forwards WireGuard traffic
// through the best available connection method
type Proxy struct {
	cfg       *ConnectionConfig
	localPort int
	log       *Logger
	method    ConnectionMethod
	stats     ProxyStats
}

// ProxyStats tracks traffic statistics
type ProxyStats struct {
	bytesRx atomic.Int64
	bytesTx atomic.Int64
	packets atomic.Int64
}

// NewProxy creates a new proxy instance
func NewProxy(cfg *ConnectionConfig, localPort int, log *Logger) *Proxy {
	return &Proxy{
		cfg:       cfg,
		localPort: localPort,
		log:       log,
	}
}

// Run starts the proxy and blocks until the context is cancelled
func (p *Proxy) Run(ctx context.Context) error {
	// Start local UDP listener (WireGuard connects here)
	listenAddr := fmt.Sprintf("127.0.0.1:%d", p.localPort)
	localConn, err := net.ListenPacket("udp4", listenAddr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", listenAddr, err)
	}
	defer func() { _ = localConn.Close() }()

	p.log.Info("Proxy listening on %s", listenAddr)
	p.log.Info("Configure WireGuard: Endpoint = %s", listenAddr)

	// Try connection methods in order
	remoteConn, method, err := p.establishConnection(ctx)
	if err != nil {
		return fmt.Errorf("all connection methods failed: %w", err)
	}
	p.method = method

	p.log.Info("Connected via %s", method)

	// Start bidirectional forwarding
	return p.forward(ctx, localConn, remoteConn)
}

// establishConnection tries each method in the fallback chain
func (p *Proxy) establishConnection(ctx context.Context) (net.Conn, ConnectionMethod, error) {
	var lastErr error

	// 1. Direct UDP
	p.log.Info("Trying direct UDP to %s...", p.cfg.ServerEndpoint)
	conn, err := p.tryDirect(ctx)
	if err == nil {
		return conn, MethodDirect, nil
	}
	lastErr = err
	p.log.Warning("Direct UDP failed: %v", err)

	// 2. STUN-assisted (only if STUN server configured)
	if p.cfg.NATTraversal != nil && p.cfg.NATTraversal.STUNServer != "" {
		p.log.Info("Trying STUN hole-punch via %s...", p.cfg.NATTraversal.STUNServer)
		conn, err = p.trySTUN(ctx)
		if err == nil {
			return conn, MethodSTUN, nil
		}
		lastErr = err
		p.log.Warning("STUN hole-punch failed: %v", err)
	}

	// 3. TURN Relay (only if TURN server + credentials configured)
	if p.cfg.NATTraversal != nil && p.cfg.NATTraversal.TURNServer != "" && p.cfg.NATTraversal.TURNUsername != "" {
		p.log.Info("Connecting via TURN relay (%s)...", p.cfg.NATTraversal.TURNServer)
		conn, err = p.tryTURN(ctx)
		if err == nil {
			return conn, MethodTURNRelay, nil
		}
		lastErr = err
		p.log.Warning("TURN relay failed: %v", err)
	}

	// 4. TCP Tunnel (only if TCP tunnel configured)
	if p.cfg.NATTraversal != nil && p.cfg.NATTraversal.TCPTunnelHost != "" && p.cfg.NATTraversal.TCPTunnelPort > 0 {
		tcpAddr := fmt.Sprintf("%s:%d", p.cfg.NATTraversal.TCPTunnelHost, p.cfg.NATTraversal.TCPTunnelPort)
		p.log.Info("Connecting via TCP tunnel (%s)...", tcpAddr)
		conn, err = p.tryTCPTunnel(ctx)
		if err == nil {
			return conn, MethodTCPTunnel, nil
		}
		lastErr = err
		p.log.Warning("TCP tunnel failed: %v", err)
	}

	return nil, "", fmt.Errorf("all methods exhausted, last error: %w", lastErr)
}

// tryDirect attempts a direct UDP connection to the server
func (p *Proxy) tryDirect(ctx context.Context) (net.Conn, error) {
	dialer := net.Dialer{Timeout: p.cfg.Timeout}
	conn, err := dialer.DialContext(ctx, "udp4", p.cfg.ServerEndpoint)
	if err != nil {
		return nil, err
	}

	// Send a WireGuard handshake initiation probe (first byte 0x01 = type 1)
	// and wait for any response to confirm reachability
	probe := []byte{0x01, 0x00, 0x00, 0x00} // Minimal invalid handshake (will be rejected but proves UDP works)
	_ = conn.SetWriteDeadline(time.Now().Add(p.cfg.Timeout))
	if _, err := conn.Write(probe); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("write failed: %w", err)
	}

	// Wait for any response (WireGuard will respond with cookie reply or nothing)
	_ = conn.SetReadDeadline(time.Now().Add(p.cfg.Timeout))
	buf := make([]byte, 256)
	_, err = conn.Read(buf)
	if err != nil {
		// No response doesn't necessarily mean failure for UDP
		// but we treat timeout as "unreachable behind NAT"
		_ = conn.Close()
		return nil, fmt.Errorf("no response (likely behind restrictive NAT)")
	}

	// Reset deadlines for normal operation
	_ = conn.SetReadDeadline(time.Time{})
	_ = conn.SetWriteDeadline(time.Time{})

	return conn, nil
}

// trySTUN performs STUN binding to discover the mapped address,
// then attempts direct UDP using the discovered mapping
func (p *Proxy) trySTUN(ctx context.Context) (net.Conn, error) {
	stunAddr := p.cfg.NATTraversal.STUNServer

	// Perform STUN binding request to learn our public address
	conn, err := net.Dial("udp4", stunAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to STUN server: %w", err)
	}

	stunClient, err := stun.NewClient(conn)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("failed to create STUN client: %w", err)
	}

	var mappedAddr stun.XORMappedAddress
	var stunErr error

	message := stun.MustBuild(stun.TransactionID, stun.BindingRequest)
	if err := stunClient.Do(message, func(res stun.Event) {
		if res.Error != nil {
			stunErr = res.Error
			return
		}
		if err := mappedAddr.GetFrom(res.Message); err != nil {
			stunErr = err
		}
	}); err != nil {
		_ = stunClient.Close()
		return nil, fmt.Errorf("STUN request failed: %w", err)
	}
	_ = stunClient.Close()

	if stunErr != nil {
		return nil, fmt.Errorf("STUN binding failed: %w", stunErr)
	}

	p.log.Info("STUN mapped address: %s:%d", mappedAddr.IP, mappedAddr.Port)

	// Now try direct connection - the STUN binding may have opened a NAT mapping
	// that allows the server to reach us back
	dialer := net.Dialer{Timeout: p.cfg.Timeout}
	directConn, err := dialer.DialContext(ctx, "udp4", p.cfg.ServerEndpoint)
	if err != nil {
		return nil, fmt.Errorf("post-STUN direct connection failed: %w", err)
	}

	// Test reachability with a probe
	probe := []byte{0x01, 0x00, 0x00, 0x00}
	_ = directConn.SetWriteDeadline(time.Now().Add(p.cfg.Timeout))
	_, _ = directConn.Write(probe)

	_ = directConn.SetReadDeadline(time.Now().Add(p.cfg.Timeout))
	buf := make([]byte, 256)
	if _, err := directConn.Read(buf); err != nil {
		_ = directConn.Close()
		return nil, fmt.Errorf("STUN-assisted connection failed (symmetric NAT likely)")
	}

	_ = directConn.SetReadDeadline(time.Time{})
	_ = directConn.SetWriteDeadline(time.Time{})

	return directConn, nil
}

// tryTURN establishes a TURN relay allocation and returns a relayed connection
func (p *Proxy) tryTURN(ctx context.Context) (net.Conn, error) {
	nat := p.cfg.NATTraversal

	// Connect to TURN server
	turnConn, err := net.Dial("udp4", nat.TURNServer)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to TURN server: %w", err)
	}

	// Create TURN client
	turnCfg := &turn.ClientConfig{
		STUNServerAddr: nat.TURNServer,
		TURNServerAddr: nat.TURNServer,
		Conn:           turn.NewSTUNConn(turnConn),
		Username:       nat.TURNUsername,
		Password:       nat.TURNCredential,
	}

	client, err := turn.NewClient(turnCfg)
	if err != nil {
		_ = turnConn.Close()
		return nil, fmt.Errorf("failed to create TURN client: %w", err)
	}

	if err := client.Listen(); err != nil {
		client.Close()
		return nil, fmt.Errorf("TURN listen failed: %w", err)
	}

	// Allocate a relay address
	relayConn, err := client.Allocate()
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("TURN allocation failed: %w", err)
	}

	p.log.Info("TURN relay allocated: %s", relayConn.LocalAddr())

	// Resolve the server endpoint
	serverAddr, err := net.ResolveUDPAddr("udp4", p.cfg.ServerEndpoint)
	if err != nil {
		_ = relayConn.Close()
		client.Close()
		return nil, fmt.Errorf("failed to resolve server endpoint: %w", err)
	}

	// Return a wrapper that implements net.Conn using the relay
	return &turnRelayConn{
		relayConn:  relayConn,
		client:     client,
		serverAddr: serverAddr,
		log:        p.log,
	}, nil
}

// tryTCPTunnel connects via TCP with length-prefixed framing
func (p *Proxy) tryTCPTunnel(ctx context.Context) (net.Conn, error) {
	nat := p.cfg.NATTraversal
	tcpAddr := fmt.Sprintf("%s:%d", nat.TCPTunnelHost, nat.TCPTunnelPort)

	dialer := net.Dialer{Timeout: p.cfg.Timeout}
	tcpConn, err := dialer.DialContext(ctx, "tcp4", tcpAddr)
	if err != nil {
		return nil, fmt.Errorf("TCP tunnel connection failed: %w", err)
	}

	// Return a wrapper that handles length-prefixed framing
	return &tcpTunnelConn{
		tcpConn: tcpConn,
		log:     p.log,
	}, nil
}

// forward bidirectionally proxies between local WireGuard and remote connection
func (p *Proxy) forward(ctx context.Context, local net.PacketConn, remote net.Conn) error {
	var clientAddr net.Addr // Address of the WireGuard process
	var clientAddrMu sync.RWMutex

	// Stats ticker
	statsTicker := time.NewTicker(60 * time.Second)
	defer statsTicker.Stop()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-statsTicker.C:
				rx := p.stats.bytesRx.Load()
				tx := p.stats.bytesTx.Load()
				pkts := p.stats.packets.Load()
				p.log.Info("Stats: %s rx, %s tx, %d packets via %s",
					formatBytes(rx), formatBytes(tx), pkts, p.method)
			}
		}
	}()

	errCh := make(chan error, 2)

	// Local (WireGuard) -> Remote (server)
	go func() {
		buf := make([]byte, 65535)
		for {
			select {
			case <-ctx.Done():
				errCh <- nil
				return
			default:
			}

			_ = local.SetReadDeadline(time.Now().Add(30 * time.Second))
			n, addr, err := local.ReadFrom(buf)
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					continue
				}
				errCh <- fmt.Errorf("local read error: %w", err)
				return
			}

			// Remember client address for return traffic
			clientAddrMu.Lock()
			clientAddr = addr
			clientAddrMu.Unlock()

			_ = remote.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, err := remote.Write(buf[:n]); err != nil {
				errCh <- fmt.Errorf("remote write error: %w", err)
				return
			}

			p.stats.bytesTx.Add(int64(n))
			p.stats.packets.Add(1)
		}
	}()

	// Remote (server) -> Local (WireGuard)
	go func() {
		buf := make([]byte, 65535)
		for {
			select {
			case <-ctx.Done():
				errCh <- nil
				return
			default:
			}

			_ = remote.SetReadDeadline(time.Now().Add(120 * time.Second))
			n, err := remote.Read(buf)
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					continue
				}
				errCh <- fmt.Errorf("remote read error: %w", err)
				return
			}

			clientAddrMu.RLock()
			dst := clientAddr
			clientAddrMu.RUnlock()

			if dst == nil {
				continue // No client connected yet
			}

			_ = local.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, err := local.WriteTo(buf[:n], dst); err != nil {
				errCh <- fmt.Errorf("local write error: %w", err)
				return
			}

			p.stats.bytesRx.Add(int64(n))
			p.stats.packets.Add(1)
		}
	}()

	select {
	case <-ctx.Done():
		_ = remote.Close()
		return nil
	case err := <-errCh:
		_ = remote.Close()
		return err
	}
}

// ============================================================================
// TURN Relay Connection Wrapper
// ============================================================================

// turnRelayConn wraps a pion/turn relay PacketConn as a net.Conn
type turnRelayConn struct {
	relayConn  net.PacketConn
	client     *turn.Client
	serverAddr *net.UDPAddr
	log        *Logger
}

func (c *turnRelayConn) Read(b []byte) (int, error) {
	n, _, err := c.relayConn.ReadFrom(b)
	return n, err
}

func (c *turnRelayConn) Write(b []byte) (int, error) {
	return c.relayConn.WriteTo(b, c.serverAddr)
}

func (c *turnRelayConn) Close() error {
	_ = c.relayConn.Close()
	c.client.Close()
	return nil
}

func (c *turnRelayConn) LocalAddr() net.Addr {
	return c.relayConn.LocalAddr()
}

func (c *turnRelayConn) RemoteAddr() net.Addr {
	return c.serverAddr
}

func (c *turnRelayConn) SetDeadline(t time.Time) error {
	return c.relayConn.SetDeadline(t)
}

func (c *turnRelayConn) SetReadDeadline(t time.Time) error {
	return c.relayConn.SetReadDeadline(t)
}

func (c *turnRelayConn) SetWriteDeadline(t time.Time) error {
	return c.relayConn.SetWriteDeadline(t)
}

// ============================================================================
// TCP Tunnel Connection Wrapper
// ============================================================================

// tcpTunnelConn wraps a TCP connection with length-prefixed UDP framing
type tcpTunnelConn struct {
	tcpConn net.Conn
	log     *Logger
}

func (c *tcpTunnelConn) Read(b []byte) (int, error) {
	// Read 2-byte length header
	header := make([]byte, 2)
	if _, err := io.ReadFull(c.tcpConn, header); err != nil {
		return 0, err
	}

	length := binary.BigEndian.Uint16(header)
	if int(length) > len(b) {
		return 0, fmt.Errorf("frame too large: %d bytes", length)
	}

	// Read payload
	return io.ReadFull(c.tcpConn, b[:length])
}

func (c *tcpTunnelConn) Write(b []byte) (int, error) {
	// The frame length is a 2-byte header; reject an oversized frame rather
	// than silently truncating the length (mirrors the Read side's check).
	if len(b) > 0xFFFF {
		return 0, fmt.Errorf("frame too large: %d bytes", len(b))
	}
	// Write 2-byte length header + payload
	header := make([]byte, 2)
	binary.BigEndian.PutUint16(header, uint16(len(b))) // #nosec G115 -- length bounded by the guard above

	if _, err := c.tcpConn.Write(header); err != nil {
		return 0, err
	}
	return c.tcpConn.Write(b)
}

func (c *tcpTunnelConn) Close() error {
	return c.tcpConn.Close()
}

func (c *tcpTunnelConn) LocalAddr() net.Addr {
	return c.tcpConn.LocalAddr()
}

func (c *tcpTunnelConn) RemoteAddr() net.Addr {
	return c.tcpConn.RemoteAddr()
}

func (c *tcpTunnelConn) SetDeadline(t time.Time) error {
	return c.tcpConn.SetDeadline(t)
}

func (c *tcpTunnelConn) SetReadDeadline(t time.Time) error {
	return c.tcpConn.SetReadDeadline(t)
}

func (c *tcpTunnelConn) SetWriteDeadline(t time.Time) error {
	return c.tcpConn.SetWriteDeadline(t)
}

// ============================================================================
// Helpers
// ============================================================================

func formatBytes(bytes int64) string {
	if bytes == 0 {
		return "0 B"
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	i := 0
	val := float64(bytes)
	for val >= 1024 && i < len(units)-1 {
		val /= 1024
		i++
	}
	return fmt.Sprintf("%.1f %s", val, units[i])
}
