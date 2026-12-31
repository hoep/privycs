package wireguard

import (
	"sync"
	"time"
)

// WireGuardMonitor handles monitoring and syncing WireGuard configurations (WebSocket-only)
type WireGuardMonitor struct {
	// NamespaceInterfaces lists the WireGuard interfaces in all network
	// namespaces as "<namespace>:<interface>" without starting programs. Without
	// it, or when it fails, the monitor asks with ip and wg.
	NamespaceInterfaces func() ([]string, error)

	agentID            string
	configDir          string
	checkInterval      time.Duration
	stopChan           chan struct{}
	configTimestamps   map[string]int64 // map[filename]mtime
	mu                 sync.RWMutex
	encryption         *EncryptionService
	wsAgent            WebSocketAgentInterface         // Interface for WebSocket communication
	lastSeenInterfaces map[string]bool                 // Track which interfaces were active in last check
	lastSeenPeers      map[string]*PeerConnectionState // Track peer connection states for auto-routing
	endpointFlaps      map[string]*endpointFlapTracker // Endpoint history per peer (two-device detection)
}

// PeerConnectionState tracks peer connection status for auto-routing trigger
type PeerConnectionState struct {
	PublicKey     string
	InterfaceName string
	Endpoint      string
	EndpointIP    string
	LastHandshake time.Time
	Connected     bool
	FirstSeenAt   time.Time
	LastRx        int64     // cumulative RX at last poll (for RX-growth detection)
	LastRxSignal  time.Time // last poll where RX grew (anchors the disconnect grace)
}

// Interface represents a WireGuard interface configuration
type Interface struct {
	ID                  int
	Name                string
	Type                string // "server", "client", "routing"
	ListenPort          *int
	PrivateKey          string // Plain text (only in memory)
	PrivateKeyEncrypted string // Encrypted for database storage
	PublicKey           string
	Address             []string
	DNS                 []string
	MTU                 int
	PreUp               []string
	PostUp              []string
	PreDown             []string
	PostDown            []string
	ConfigFilePath      string
	ConfigFileMTime     int64
	Status              string
	Peers               []Peer
}

// Peer represents a WireGuard peer configuration
type Peer struct {
	ID                    int
	InterfaceID           int
	PublicKey             string
	PeerName              string
	PresharedKey          string // Plain text (only in memory)
	PresharedKeyEncrypted string // Encrypted for database storage
	Endpoint              string
	ConnectedIP           string // Actual IP address extracted from endpoint
	AllowedIPs            []string
	PersistentKeepalive   *int
	PeerType              string // "routing", "client", "server"
	LastHandshake         *time.Time
	RxBytes               int64
	TxBytes               int64
	IsConnected           bool
	LatencyMs             *float64
}

// InterfaceStats holds runtime statistics for an interface
type InterfaceStats struct {
	PublicKey string
	Peers     map[string]*PeerStats
}

// PeerStats holds runtime statistics for a peer
type PeerStats struct {
	Endpoint            string
	ConnectedIP         string // Actual IP address extracted from endpoint
	LastHandshake       *time.Time
	RxBytes             int64
	TxBytes             int64
	AllowedIPs          []string
	PersistentKeepalive *int
}
