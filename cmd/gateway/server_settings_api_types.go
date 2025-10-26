package main

import "time"

// ServerSettings represents the complete server settings structure
type ServerSettings struct {
	ID        int               `json:"id,omitempty"`
	System    *SystemSettings   `json:"system"`
	Network   *NetworkSettings  `json:"network"`
	Security  *SecuritySettings `json:"security"`
	Backup    *BackupSettings   `json:"backup"`
	UpdatedAt time.Time         `json:"updated_at,omitempty"`
}

// SystemSettings represents system configuration
type SystemSettings struct {
	Hostname string `json:"hostname"`
	Timezone string `json:"timezone"`
	LogLevel string `json:"logLevel"`
}

// NetworkSettings represents network configuration
type NetworkSettings struct {
	PrimaryDNS     string `json:"primaryDns"`
	SecondaryDNS   string `json:"secondaryDns"`
	DefaultGateway string `json:"defaultGateway"`
}

// SecuritySettings represents security configuration
type SecuritySettings struct {
	FirewallEnabled      bool `json:"firewallEnabled"`
	AutoSecurityUpdates  bool `json:"autoSecurityUpdates"`
	SSHKeyAuthentication bool `json:"sshKeyAuthentication"`
}

// BackupSettings represents backup configuration
type BackupSettings struct {
	AutomaticBackups bool   `json:"automaticBackups"`
	BackupRetention  string `json:"backupRetention"`
	BackupLocation   string `json:"backupLocation"`
}
