package vpn

import (
	"context"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/infrastructure/advanced"
	"github.com/hoep/privycs/internal/vpn-service/infrastructure/openvpn"
	"github.com/hoep/privycs/internal/vpn-service/infrastructure/systemd"
)

// AgentVPNManager manages VPN services for remote deployment via Agent
type AgentVPNManager struct {
	serverID     string
	location     string
	capabilities []string
	// wireguardManager would be interface to WireGuard system
	openvpnManager     *openvpn.ServerManager
	splitTunnelManager *advanced.SplitTunnelManager
	killSwitchManager  *advanced.KillSwitch
	serviceManager     *systemd.ServiceManager
	// performanceEngine would be interface to performance system
	monitoringEnabled bool
	healthCheck       *HealthChecker
	deploymentStatus  DeploymentStatus
	mutex             sync.RWMutex
	metricsService    *MetricsWebSocketService
}

// DeploymentStatus represents the deployment status of VPN services
type DeploymentStatus struct {
	WireGuard    ServiceStatus `json:"wireguard"`
	OpenVPN      ServiceStatus `json:"openvpn"`
	SplitTunnel  ServiceStatus `json:"split_tunnel"`
	KillSwitch   ServiceStatus `json:"kill_switch"`
	Performance  ServiceStatus `json:"performance"`
	LastUpdated  time.Time     `json:"last_updated"`
	OverallState string        `json:"overall_state"` // healthy, degraded, failed
}

// ServiceStatus represents individual service status
type ServiceStatus struct {
	Enabled     bool                   `json:"enabled"`
	Running     bool                   `json:"running"`
	Healthy     bool                   `json:"healthy"`
	LastChecked time.Time              `json:"last_checked"`
	Error       string                 `json:"error,omitempty"`
	Metrics     map[string]interface{} `json:"metrics,omitempty"`
}

// HealthChecker monitors VPN service health
type HealthChecker struct {
	interval    time.Duration
	enabled     bool
	ctx         context.Context
	cancel      context.CancelFunc
	callbacks   []HealthCallback
	lastResults map[string]HealthResult
	mutex       sync.RWMutex
}

// HealthCallback is called when health status changes
type HealthCallback func(service string, result HealthResult)

// HealthResult represents health check result
type HealthResult struct {
	Service      string                 `json:"service"`
	Healthy      bool                   `json:"healthy"`
	Timestamp    time.Time              `json:"timestamp"`
	ResponseTime time.Duration          `json:"response_time"`
	Error        string                 `json:"error,omitempty"`
	Metrics      map[string]interface{} `json:"metrics,omitempty"`
}

// RemoteDeploymentRequest represents a VPN deployment request from central management
type RemoteDeploymentRequest struct {
	ServerID     string                 `json:"server_id"`
	Location     string                 `json:"location"`
	VPNType      string                 `json:"vpn_type"` // wireguard, openvpn, both
	Config       map[string]interface{} `json:"config"`
	Features     []string               `json:"features"` // split_tunnel, kill_switch, performance
	Monitoring   bool                   `json:"monitoring"`
	HealthChecks bool                   `json:"health_checks"`
	AutoScale    bool                   `json:"auto_scale"`
}
