package systemd

import (
	"time"
)

// NewServiceManager creates a new systemd service manager
func NewServiceManager() *ServiceManager {
	return &ServiceManager{
		serviceTimeout: 30 * time.Second,
		services:       make(map[string]*ServiceInfo),
	}
}
