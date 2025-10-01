package openvpn

import (
	"sync"
	"time"
)

// ServerManager manages OpenVPN server instances and configurations
type ServerManager struct {
	configDir string
	logDir    string
	pidDir    string
	mutex     sync.RWMutex
	servers   map[string]*ServerInstance
	caManager *CertificateAuthority
	templates *ConfigTemplates
}

// ServerInstance represents a running OpenVPN server instance
type ServerInstance struct {
	Name          string                 `json:"name"`
	ConfigPath    string                 `json:"config_path"`
	LogPath       string                 `json:"log_path"`
	StatusPath    string                 `json:"status_path"`
	PidPath       string                 `json:"pid_path"`
	Port          int                    `json:"port"`
	Protocol      string                 `json:"protocol"`
	Network       string                 `json:"network"`
	Netmask       string                 `json:"netmask"`
	IsRunning     bool                   `json:"is_running"`
	PID           int                    `json:"pid"`
	StartTime     time.Time              `json:"start_time"`
	ClientCount   int                    `json:"client_count"`
	BytesReceived int64                  `json:"bytes_received"`
	BytesSent     int64                  `json:"bytes_sent"`
	Status        string                 `json:"status"`
	ErrorMessage  string                 `json:"error_message,omitempty"`
	Configuration *ServerConfig          `json:"configuration"`
	Clients       []*ConnectedClient     `json:"clients"`
	Statistics    map[string]interface{} `json:"statistics"`
}

// ServerConfig represents OpenVPN server configuration
type ServerConfig struct {
	// Server settings
	ServerName string `json:"server_name"`
	Port       int    `json:"port"`
	Protocol   string `json:"protocol"` // udp or tcp
	Network    string `json:"network"`
	Netmask    string `json:"netmask"`

	// Certificate settings
	CAPath      string `json:"ca_path"`
	CertPath    string `json:"cert_path"`
	KeyPath     string `json:"key_path"`
	DHPath      string `json:"dh_path"`
	TLSAuthPath string `json:"tls_auth_path"`

	// Encryption settings
	Cipher  string `json:"cipher"`
	Auth    string `json:"auth"`
	KeySize int    `json:"key_size"`

	// Networking settings
	DNS1       string   `json:"dns1"`
	DNS2       string   `json:"dns2"`
	Routes     []string `json:"routes"`
	PushRoutes []string `json:"push_routes"`

	// Client settings
	MaxClients     int  `json:"max_clients"`
	Duplicate      bool `json:"duplicate"`
	ClientToClient bool `json:"client_to_client"`

	// Logging and monitoring
	Verbosity  int    `json:"verbosity"`
	StatusFile string `json:"status_file"`
	LogFile    string `json:"log_file"`

	// Advanced settings
	CompLZO          bool     `json:"comp_lzo"`
	PersistKey       bool     `json:"persist_key"`
	PersistTun       bool     `json:"persist_tun"`
	KeepAlive        string   `json:"keep_alive"`
	Management       string   `json:"management"`
	CustomDirectives []string `json:"custom_directives"`
}

// ConnectedClient represents a connected OpenVPN client
type ConnectedClient struct {
	CommonName     string    `json:"common_name"`
	RealAddress    string    `json:"real_address"`
	VirtualAddress string    `json:"virtual_address"`
	BytesReceived  int64     `json:"bytes_received"`
	BytesSent      int64     `json:"bytes_sent"`
	ConnectedSince time.Time `json:"connected_since"`
	LastRef        time.Time `json:"last_ref"`
}

// ServerOperation represents a server operation result
type ServerOperation struct {
	Server    string        `json:"server"`
	Operation string        `json:"operation"`
	Success   bool          `json:"success"`
	Duration  time.Duration `json:"duration"`
	Error     string        `json:"error,omitempty"`
	Output    string        `json:"output,omitempty"`
	Timestamp time.Time     `json:"timestamp"`
}
