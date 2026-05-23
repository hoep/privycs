package security

import (
	"testing"
)

func TestValidateCommand(t *testing.T) {
	tests := []struct {
		name    string
		command string
		wantErr bool
	}{
		{"valid ip command", "ip", false},
		{"valid iptables command", "iptables", false},
		{"valid wg command", "wg", false},
		{"invalid command", "malicious", true},
		{"empty command", "", true},
		{"command with path", "/usr/bin/ip", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCommand(tt.command)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCommand() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateArgument(t *testing.T) {
	tests := []struct {
		name    string
		arg     string
		wantErr bool
	}{
		{"simple string", "add", false},
		{"with hyphen", "--help", false},
		{"with equals", "key=value", false},
		{"with semicolon", "test; rm -rf /", true},
		{"with pipe", "test | cat", true},
		{"with backtick", "`whoami`", true},
		{"with dollar", "$USER", true},
		{"with path traversal", "../../../etc/passwd", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateArgument(tt.arg)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateArgument() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePath(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{"valid absolute path", "/etc/wireguard/wg0.conf", false},
		{"valid deep path", "/var/lib/privycs/data/config.json", false},
		{"path traversal", "/etc/../../../etc/passwd", true},
		{"relative path", "etc/passwd", true},
		{"empty path", "", true},
		{"with semicolon", "/etc/file;rm -rf", true},
		{"with pipe", "/etc/file | cat", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePath(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePath() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePathWithBase(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		baseDir string
		wantErr bool
	}{
		{"path within base", "/etc/wireguard/wg0.conf", "/etc/wireguard", false},
		{"path outside base", "/var/log/syslog", "/etc/wireguard", true},
		{"path equals base", "/etc/wireguard", "/etc/wireguard", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePathWithBase(tt.path, tt.baseDir)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePathWithBase() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateInterface(t *testing.T) {
	tests := []struct {
		name    string
		iface   string
		wantErr bool
	}{
		{"valid simple", "wg0", false},
		{"valid with hyphen", "eth-lan", false},
		{"valid with underscore", "vlan_100", false},
		{"too long", "interface_name_that_is_too_long", true},
		{"with space", "wg 0", true},
		{"with semicolon", "wg0; rm", true},
		{"empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateInterface(tt.iface)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateInterface() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateIPAddress(t *testing.T) {
	tests := []struct {
		name    string
		ip      string
		wantErr bool
	}{
		{"valid IPv4", "192.168.1.1", false},
		{"valid IPv4 localhost", "127.0.0.1", false},
		{"valid IPv6 localhost", "::1", false},
		{"valid IPv6 any", "::", false},
		{"invalid format", "256.256.256.256", true}, // net.ParseIP correctly rejects out-of-range octets
		{"with semicolon", "127.0.0.1; rm", true},
		{"empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateIPAddress(tt.ip)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateIPAddress() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePort(t *testing.T) {
	tests := []struct {
		name    string
		port    int
		wantErr bool
	}{
		{"valid port", 8080, false},
		{"min port", 1, false},
		{"max port", 65535, false},
		{"too low", 0, true},
		{"too high", 65536, true},
		{"negative", -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePort(tt.port)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePort() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
