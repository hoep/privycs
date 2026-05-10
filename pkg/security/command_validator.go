package security

import (
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	// ErrInvalidCommand is returned when a command contains dangerous characters
	ErrInvalidCommand = errors.New("invalid command: contains dangerous characters")

	// ErrInvalidPath is returned when a path is invalid or contains traversal attempts
	ErrInvalidPath = errors.New("invalid path: contains path traversal or dangerous characters")

	// ErrInvalidArgument is returned when an argument contains dangerous characters
	ErrInvalidArgument = errors.New("invalid argument: contains dangerous characters")
)

// Safe command whitelist - only these base commands are allowed
var safeCommands = map[string]bool{
	// Network tools
	"ip":        true,
	"iptables":  true,
	"ip6tables": true,
	"nft":       true,
	"wg":        true,
	"wg-quick":  true,
	"awg":       true, // AmneziaWG userspace netlink frontend (parallel to wg)
	"awg-quick": true, // AmneziaWG systemd-unit dispatcher (parallel to wg-quick)
	"ifconfig":  true,
	"route":     true,
	"ping":      true, // Latency monitoring

	// System management
	"systemctl": true,
	"service":   true,
	"sysctl":    true,
	"kill":      true,
	"pkill":     true,

	// File operations
	"mkdir": true,
	"rm":    true,
	"cp":    true,
	"mv":    true,
	"chmod": true,
	"chown": true,
	"ln":    true,

	// SSL/Certificate tools
	"nginx":   true,
	"openssl": true,
	"certbot": true,

	// CrowdSec
	"cscli":    true,
	"crowdsec": true,

	// Suricata IDS/IPS
	"suricata":        true,
	"suricata-update": true,
	"suricatasc":      true,

	// OpenVPN
	"openvpn":  true,
	"easy-rsa": true,

	// Package management (read-only operations)
	"apt-cache": true,

	// Other system tools
	"cat":   true,
	"grep":  true,
	"awk":   true,
	"sed":   true,
	"sh":    true,
	"bash":  true,
	"sudo":  true,
	"tee":   true,
	"dmesg": true, // Kernel ring buffer for WireGuard kernel monitoring
}

// Dangerous patterns that should never appear in commands or arguments
var dangerousPatterns = []*regexp.Regexp{
	regexp.MustCompile("[;&|><$`]"),        // Shell metacharacters
	regexp.MustCompile("\\$\\{"),           // Variable expansion
	regexp.MustCompile("\\$\\("),           // Command substitution
	regexp.MustCompile("\\.\\./"),          // Path traversal
	regexp.MustCompile("\\bsu\\s"),         // su command
	regexp.MustCompile("\\bsudo\\s+su\\b"), // sudo su
	regexp.MustCompile("\\beval\\b"),       // eval command
	regexp.MustCompile("\\bexec\\b"),       // exec command
}

// ValidateCommand validates that a command is safe to execute
func ValidateCommand(command string) error {
	if command == "" {
		return ErrInvalidCommand
	}

	// Check if command is in whitelist
	if !safeCommands[command] {
		return fmt.Errorf("%w: command '%s' not in whitelist", ErrInvalidCommand, command)
	}

	return nil
}

// ValidateArgument validates that an argument is safe
func ValidateArgument(arg string) error {
	if arg == "" {
		return nil // Empty arguments are allowed
	}

	// Check for dangerous patterns
	for _, pattern := range dangerousPatterns {
		if pattern.MatchString(arg) {
			return fmt.Errorf("%w: matches dangerous pattern %s", ErrInvalidArgument, pattern.String())
		}
	}

	return nil
}

// ValidateArguments validates all arguments
func ValidateArguments(args []string) error {
	for i, arg := range args {
		if err := ValidateArgument(arg); err != nil {
			return fmt.Errorf("argument %d: %w", i, err)
		}
	}
	return nil
}

// ValidatePath validates that a path is safe and doesn't contain traversal attempts
func ValidatePath(path string) error {
	if path == "" {
		return ErrInvalidPath
	}

	// Clean the path
	cleaned := filepath.Clean(path)

	// Check for path traversal attempts
	if strings.Contains(cleaned, "..") {
		return fmt.Errorf("%w: contains '..'", ErrInvalidPath)
	}

	// Check for absolute path starting with /
	if !filepath.IsAbs(cleaned) {
		return fmt.Errorf("%w: must be absolute path", ErrInvalidPath)
	}

	// Check for dangerous patterns
	for _, pattern := range dangerousPatterns {
		if pattern.MatchString(path) {
			return fmt.Errorf("%w: contains dangerous characters", ErrInvalidPath)
		}
	}

	return nil
}

// ValidatePathWithBase validates a path against a base directory
func ValidatePathWithBase(path, baseDir string) error {
	// Validate individual path
	if err := ValidatePath(path); err != nil {
		return err
	}

	// Clean both paths
	cleanPath := filepath.Clean(path)
	cleanBase := filepath.Clean(baseDir)

	// Ensure path is within base directory
	if !strings.HasPrefix(cleanPath, cleanBase) {
		return fmt.Errorf("%w: path '%s' is outside base directory '%s'", ErrInvalidPath, path, baseDir)
	}

	return nil
}

// ValidateInterface validates a network interface name
func ValidateInterface(iface string) error {
	if iface == "" {
		return errors.New("interface name cannot be empty")
	}

	// Interface names should be alphanumeric with hyphens/underscores
	validName := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !validName.MatchString(iface) {
		return fmt.Errorf("invalid interface name: %s", iface)
	}

	// Check reasonable length (Linux limit is 15 chars)
	if len(iface) > 15 {
		return fmt.Errorf("interface name too long: %s", iface)
	}

	return nil
}

// ValidateIPAddress validates an IP address (IPv4 or IPv6)
// Supports all valid IPv6 formats: compressed (2001:db8::1), full, mixed notation
func ValidateIPAddress(ip string) error {
	if ip == "" {
		return errors.New("IP address cannot be empty")
	}

	// Use Go's native net.ParseIP for robust IPv4/IPv6 validation
	// This supports ALL valid IPv6 formats:
	// - Compressed: 2001:db8::1
	// - Full: 2001:0db8:0000:0000:0000:0000:0000:0001
	// - Mixed: ::ffff:192.0.2.1
	// - Link-local: fe80::1
	// - Loopback: ::1
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return fmt.Errorf("invalid IP address: %s", ip)
	}

	return nil
}

// ValidateCIDR validates a CIDR notation (e.g., 192.168.1.0/24 or 2001:db8::/32)
// Supports all valid IPv6 CIDR formats using Go's native net.ParseCIDR
func ValidateCIDR(cidr string) error {
	if cidr == "" {
		return errors.New("CIDR notation cannot be empty")
	}

	// Use Go's native net.ParseCIDR for robust IPv4/IPv6 CIDR validation
	// This supports ALL valid formats:
	// - IPv4: 192.168.1.0/24
	// - IPv6 full: 2001:0db8:0000:0000:0000:0000:0000:0000/32
	// - IPv6 compressed: 2001:db8::/32
	// - IPv6 mixed: ::ffff:192.0.2.0/120
	_, _, err := net.ParseCIDR(cidr)
	if err != nil {
		return fmt.Errorf("invalid CIDR notation: %s (%w)", cidr, err)
	}

	return nil
}

// ValidateIPOrCIDR validates either an IP address or CIDR notation
func ValidateIPOrCIDR(input string) (isIP bool, isCIDR bool, err error) {
	if input == "" {
		return false, false, errors.New("input cannot be empty")
	}

	// Check if input contains CIDR notation
	if strings.Contains(input, "/") {
		err = ValidateCIDR(input)
		if err != nil {
			return false, false, err
		}
		return false, true, nil
	}

	// Validate as single IP
	err = ValidateIPAddress(input)
	if err != nil {
		return false, false, err
	}
	return true, false, nil
}

// ValidatePort validates a port number
func ValidatePort(port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("invalid port number: %d (must be 1-65535)", port)
	}
	return nil
}
