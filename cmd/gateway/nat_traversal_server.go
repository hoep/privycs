package main

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/pion/logging"
	"github.com/pion/turn/v4"

	plogger "github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// NAT TRAVERSAL STUN/TURN SERVER
// ============================================================================
// Runs inside the gateway process using pion/turn v3.
// Provides STUN endpoint discovery and TURN relay for VPN clients behind
// restrictive NATs that cannot reach agents directly.
//
// Architecture:
//   Client (behind NAT) -> Gateway STUN/TURN -> Agent VPN endpoint
//
// The gateway is always reachable (clients use it for API/Web-UI),
// making it the ideal location for the relay server.
// ============================================================================

// NATTraversalServer manages the STUN/TURN server lifecycle
type NATTraversalServer struct {
	config      NATTraversalConfig
	credSvc     *NATTraversalCredentialService
	turnServer  *turn.Server
	udpListener net.PacketConn
	tcpListener net.Listener
	mu          sync.RWMutex
	running     bool
	startTime   time.Time
	stopCh      chan struct{}
}

// pionLoggerFactory bridges pion/logging to our logger
type pionLoggerFactory struct{}

func (f *pionLoggerFactory) NewLogger(scope string) logging.LeveledLogger {
	return &pionLogger{scope: scope}
}

type pionLogger struct {
	scope string
}

func (l *pionLogger) Trace(msg string)                          {}
func (l *pionLogger) Tracef(format string, args ...interface{}) {}
func (l *pionLogger) Debug(msg string)                          {}
func (l *pionLogger) Debugf(format string, args ...interface{}) {}
func (l *pionLogger) Info(msg string) {
	plogger.Info("[TURN/%s] %s", l.scope, msg)
}
func (l *pionLogger) Infof(format string, args ...interface{}) {
	plogger.Info("[TURN/%s] %s", l.scope, fmt.Sprintf(format, args...))
}
func (l *pionLogger) Warn(msg string) {
	plogger.Warning("[TURN/%s] %s", l.scope, msg)
}
func (l *pionLogger) Warnf(format string, args ...interface{}) {
	plogger.Warning("[TURN/%s] %s", l.scope, fmt.Sprintf(format, args...))
}
func (l *pionLogger) Error(msg string) {
	plogger.Error("[TURN/%s] %s", l.scope, msg)
}
func (l *pionLogger) Errorf(format string, args ...interface{}) {
	plogger.Error("[TURN/%s] %s", l.scope, fmt.Sprintf(format, args...))
}

// NewNATTraversalServer creates a new NAT traversal server instance
func NewNATTraversalServer(cfg NATTraversalConfig, credSvc *NATTraversalCredentialService) *NATTraversalServer {
	return &NATTraversalServer{
		config:  cfg,
		credSvc: credSvc,
	}
}

// Start initializes and starts the STUN/TURN listeners using pion/turn v3
func (s *NATTraversalServer) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return fmt.Errorf("NAT traversal server already running")
	}

	if !s.config.STUNEnabled && !s.config.TURNEnabled {
		plogger.Info("NAT traversal server: both STUN and TURN disabled, not starting")
		return nil
	}

	listenAddr := fmt.Sprintf("0.0.0.0:%d", s.config.STUNPort)

	// Create UDP listener (STUN + TURN-UDP)
	udpListener, err := net.ListenPacket("udp4", listenAddr)
	if err != nil {
		return fmt.Errorf("failed to create UDP listener on %s: %w", listenAddr, err)
	}
	s.udpListener = udpListener

	// Create TCP listener (TURN-TCP fallback)
	tcpListener, err := net.Listen("tcp4", listenAddr)
	if err != nil {
		_ = udpListener.Close()
		return fmt.Errorf("failed to create TCP listener on %s: %w", listenAddr, err)
	}
	s.tcpListener = tcpListener

	// Determine relay address (external IP for TURN allocations)
	relayIP := s.config.TURNExternalIP
	if relayIP == "" {
		relayIP = detectExternalIP()
	}

	parsedIP := net.ParseIP(relayIP)
	if parsedIP == nil {
		_ = udpListener.Close()
		_ = tcpListener.Close()
		return fmt.Errorf("invalid TURN external IP: %s", relayIP)
	}

	// Get the shared secret for credential validation
	sharedSecret, err := s.credSvc.GetSharedSecret(context.Background())
	if err != nil {
		_ = udpListener.Close()
		_ = tcpListener.Close()
		return fmt.Errorf("failed to get TURN shared secret: %w", err)
	}

	realm := s.config.TURNRealm
	if realm == "" {
		realm = "privycs"
	}

	// Relay port range
	relayPortMin := s.config.TURNRelayPortMin
	relayPortMax := s.config.TURNRelayPortMax
	if relayPortMin == 0 {
		relayPortMin = 49152
	}
	if relayPortMax == 0 {
		relayPortMax = 65535
	}

	// Build pion/turn server configuration
	serverConfig := turn.ServerConfig{
		Realm: realm,
		AuthHandler: func(username, realm string, srcAddr net.Addr) ([]byte, bool) {
			// Validate RFC 5766 time-limited credential
			key, ok := s.credSvc.ValidateCredential(username, realm, sharedSecret)
			if !ok {
				plogger.Warning("TURN auth rejected for user=%s from=%s", username, srcAddr)
				return nil, false
			}
			return []byte(key), true
		},
		PacketConnConfigs: []turn.PacketConnConfig{
			{
				PacketConn: udpListener,
				RelayAddressGenerator: &turn.RelayAddressGeneratorPortRange{
					RelayAddress: parsedIP,
					Address:      "0.0.0.0",
					MinPort:      uint16(relayPortMin),
					MaxPort:      uint16(relayPortMax),
				},
			},
		},
		ListenerConfigs: []turn.ListenerConfig{
			{
				Listener: tcpListener,
				RelayAddressGenerator: &turn.RelayAddressGeneratorPortRange{
					RelayAddress: parsedIP,
					Address:      "0.0.0.0",
					MinPort:      uint16(relayPortMin),
					MaxPort:      uint16(relayPortMax),
				},
			},
		},
		LoggerFactory: &pionLoggerFactory{},
	}

	turnServer, err := turn.NewServer(serverConfig)
	if err != nil {
		_ = udpListener.Close()
		_ = tcpListener.Close()
		return fmt.Errorf("failed to create TURN server: %w", err)
	}

	s.turnServer = turnServer
	s.running = true
	s.startTime = time.Now()
	s.stopCh = make(chan struct{})

	plogger.Info("NAT traversal server started: STUN=%v, TURN=%v, UDP+TCP on %s, relay=%s, ports=%d-%d",
		s.config.STUNEnabled, s.config.TURNEnabled, listenAddr, relayIP, relayPortMin, relayPortMax)

	return nil
}

// Stop shuts down all STUN/TURN listeners
func (s *NATTraversalServer) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return nil
	}

	if s.turnServer != nil {
		if err := s.turnServer.Close(); err != nil {
			plogger.Error("Failed to close TURN server: %v", err)
		}
		s.turnServer = nil
	}

	// Listeners are closed by turnServer.Close(), but nil them for safety
	s.udpListener = nil
	s.tcpListener = nil

	close(s.stopCh)
	s.running = false
	plogger.Info("NAT traversal server stopped")
	return nil
}

// Reload applies new configuration, restarting if necessary
func (s *NATTraversalServer) Reload(cfg NATTraversalConfig) error {
	s.mu.Lock()
	oldConfig := s.config
	s.config = cfg
	wasRunning := s.running
	s.mu.Unlock()

	// Check if restart is needed (port changes, enable/disable changes)
	needsRestart := oldConfig.STUNEnabled != cfg.STUNEnabled ||
		oldConfig.STUNPort != cfg.STUNPort ||
		oldConfig.TURNEnabled != cfg.TURNEnabled ||
		oldConfig.TURNTLSEnabled != cfg.TURNTLSEnabled ||
		oldConfig.TURNTLSPort != cfg.TURNTLSPort ||
		oldConfig.TURNExternalIP != cfg.TURNExternalIP ||
		oldConfig.TURNRelayPortMin != cfg.TURNRelayPortMin ||
		oldConfig.TURNRelayPortMax != cfg.TURNRelayPortMax

	if needsRestart && wasRunning {
		plogger.Info("NAT traversal config changed, restarting server")
		if err := s.Stop(); err != nil {
			return fmt.Errorf("failed to stop for reload: %w", err)
		}
		return s.Start()
	}

	// Non-restart changes (limits, TTL) can be applied live
	plogger.Info("NAT traversal config updated (no restart needed)")
	return nil
}

// IsRunning returns whether the server is currently active
func (s *NATTraversalServer) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

// ListenAddress returns the current listen address string
func (s *NATTraversalServer) ListenAddress() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running {
		return ""
	}
	return fmt.Sprintf("0.0.0.0:%d", s.config.STUNPort)
}

// UptimeSeconds returns how long the server has been running
func (s *NATTraversalServer) UptimeSeconds() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running {
		return 0
	}
	return int64(time.Since(s.startTime).Seconds())
}

// detectExternalIP attempts to find the machine's external IP address
func detectExternalIP() string {
	conn, err := net.Dial("udp4", "8.8.8.8:80")
	if err != nil {
		return "0.0.0.0"
	}
	defer conn.Close()
	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String()
}
