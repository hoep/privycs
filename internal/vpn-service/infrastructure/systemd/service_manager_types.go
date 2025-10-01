package systemd

import (
	"sync"
	"time"
)

// ServiceManager manages systemd services for WireGuard interfaces
type ServiceManager struct {
	serviceTimeout time.Duration
	mutex          sync.RWMutex
	services       map[string]*ServiceInfo
}

// ServiceInfo represents information about a systemd service
type ServiceInfo struct {
	Name         string            `json:"name"`
	Unit         string            `json:"unit"`
	LoadState    string            `json:"load_state"`
	ActiveState  string            `json:"active_state"`
	SubState     string            `json:"sub_state"`
	Description  string            `json:"description"`
	ExecMainPID  int               `json:"exec_main_pid"`
	MainPID      int               `json:"main_pid"`
	LoadedTime   time.Time         `json:"loaded_time"`
	ActiveTime   time.Time         `json:"active_time"`
	InactiveTime time.Time         `json:"inactive_time"`
	Properties   map[string]string `json:"properties"`
}

// ServiceOperation represents a service operation result
type ServiceOperation struct {
	Service   string        `json:"service"`
	Operation string        `json:"operation"`
	Success   bool          `json:"success"`
	Duration  time.Duration `json:"duration"`
	Error     string        `json:"error,omitempty"`
	Output    string        `json:"output,omitempty"`
	Timestamp time.Time     `json:"timestamp"`
}

// WireGuardServiceConfig represents WireGuard service configuration
type WireGuardServiceConfig struct {
	InterfaceName string `json:"interface_name"`
	ConfigPath    string `json:"config_path"`
	Description   string `json:"description"`
	WantedBy      string `json:"wanted_by"`
	After         string `json:"after"`
	Restart       string `json:"restart"`
	RestartSec    int    `json:"restart_sec"`
}
