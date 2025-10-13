package security

import (
	"testing"
)

// TestValidateIPAddress_IPv6Formats tests IPv6 validation with various formats
func TestValidateIPAddress_IPv6Formats(t *testing.T) {
	tests := []struct {
		name      string
		ip        string
		shouldErr bool
	}{
		// Valid IPv6 formats - compressed notation
		{"Valid IPv6 compressed - 2001:db8::1", "2001:db8::1", false},
		{"Valid IPv6 compressed - fe80::1", "fe80::1", false},
		{"Valid IPv6 compressed - ::1", "::1", false},
		{"Valid IPv6 all zeros - ::", "::", false},
		{"Valid IPv6 compressed start - ::ffff:192.0.2.1", "::ffff:192.0.2.1", false},
		{"Valid IPv6 compressed middle - 2001:db8::8a2e:370:7334", "2001:db8::8a2e:370:7334", false},

		// Valid IPv6 formats - full notation
		{"Valid IPv6 full notation", "2001:0db8:0000:0000:0000:0000:0000:0001", false},
		{"Valid IPv6 full without leading zeros", "2001:db8:0:0:0:0:0:1", false},
		{"Valid IPv6 loopback full", "0000:0000:0000:0000:0000:0000:0000:0001", false},

		// Valid IPv6 formats - mixed notation
		{"Valid IPv6 mixed notation - ::ffff:192.168.1.1", "::ffff:192.168.1.1", false},
		{"Valid IPv6 mixed notation - ::192.168.1.1", "::192.168.1.1", false},
		{"Valid IPv6 mixed notation - 64:ff9b::192.0.2.1", "64:ff9b::192.0.2.1", false},

		// Valid IPv6 formats - link-local
		{"Valid IPv6 link-local - fe80::1", "fe80::1", false},
		{"Valid IPv6 link-local full", "fe80:0000:0000:0000:0000:0000:0000:0001", false},

		// Valid IPv6 formats - special addresses
		{"Valid IPv6 multicast - ff02::1", "ff02::1", false},
		{"Valid IPv6 unique local - fc00::1", "fc00::1", false},
		{"Valid IPv6 documentation - 2001:db8::1", "2001:db8::1", false},

		// Invalid IPv6 formats
		{"Invalid IPv6 - too many groups", "2001:0db8:0000:0000:0000:0000:0000:0001:ffff", true},
		{"Invalid IPv6 - invalid hex", "2001:xyz::1", true},
		{"Invalid IPv6 - too many compressions", "2001::db8::1", true},
		{"Invalid IPv6 - invalid characters", "2001:db8:@:1", true},
		{"Invalid IPv6 - empty group", "2001:db8:::1", true},

		// Valid IPv4 (should still work)
		{"Valid IPv4", "192.168.1.1", false},
		{"Valid IPv4 - 10.0.0.1", "10.0.0.1", false},

		// Invalid inputs
		{"Invalid - empty string", "", true},
		{"Invalid - not an IP", "not-an-ip", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateIPAddress(tt.ip)
			if tt.shouldErr && err == nil {
				t.Errorf("ValidateIPAddress(%q) expected error, got nil", tt.ip)
			}
			if !tt.shouldErr && err != nil {
				t.Errorf("ValidateIPAddress(%q) unexpected error: %v", tt.ip, err)
			}
		})
	}
}

// TestValidateCIDR_IPv6Formats tests CIDR validation with IPv6
func TestValidateCIDR_IPv6Formats(t *testing.T) {
	tests := []struct {
		name      string
		cidr      string
		shouldErr bool
	}{
		// Valid IPv6 CIDR
		{"Valid IPv6 CIDR - 2001:db8::/32", "2001:db8::/32", false},
		{"Valid IPv6 CIDR - fe80::/10", "fe80::/10", false},
		{"Valid IPv6 CIDR - ::1/128", "::1/128", false},
		{"Valid IPv6 CIDR - ::/0", "::/0", false},
		{"Valid IPv6 CIDR - 2001:db8::/48", "2001:db8::/48", false},
		{"Valid IPv6 CIDR - fc00::/7", "fc00::/7", false},

		// Valid IPv6 CIDR - full notation
		{"Valid IPv6 CIDR full - 2001:0db8:0000:0000:0000:0000:0000:0000/32", "2001:0db8:0000:0000:0000:0000:0000:0000/32", false},

		// Valid IPv6 CIDR - mixed notation
		{"Valid IPv6 CIDR mixed - ::ffff:192.0.2.0/120", "::ffff:192.0.2.0/120", false},

		// Invalid IPv6 CIDR
		{"Invalid IPv6 CIDR - prefix too large", "2001:db8::/129", true},
		{"Invalid IPv6 CIDR - negative prefix", "2001:db8::/-1", true},
		{"Invalid IPv6 CIDR - invalid IP", "2001:xyz::/32", true},
		{"Invalid IPv6 CIDR - no prefix", "2001:db8::", true},
		{"Invalid IPv6 CIDR - invalid prefix format", "2001:db8::/abc", true},

		// Valid IPv4 CIDR (should still work)
		{"Valid IPv4 CIDR", "192.168.1.0/24", false},
		{"Valid IPv4 CIDR - 10.0.0.0/8", "10.0.0.0/8", false},

		// Invalid inputs
		{"Invalid - empty string", "", true},
		{"Invalid - not a CIDR", "not-a-cidr", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCIDR(tt.cidr)
			if tt.shouldErr && err == nil {
				t.Errorf("ValidateCIDR(%q) expected error, got nil", tt.cidr)
			}
			if !tt.shouldErr && err != nil {
				t.Errorf("ValidateCIDR(%q) unexpected error: %v", tt.cidr, err)
			}
		})
	}
}

// TestValidateIPOrCIDR_IPv6Formats tests combined IP or CIDR validation
func TestValidateIPOrCIDR_IPv6Formats(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantIsIP  bool
		wantIsCIDR bool
		shouldErr bool
	}{
		// IPv6 addresses
		{"IPv6 compressed", "2001:db8::1", true, false, false},
		{"IPv6 full", "2001:0db8:0000:0000:0000:0000:0000:0001", true, false, false},
		{"IPv6 loopback", "::1", true, false, false},
		{"IPv6 mixed", "::ffff:192.0.2.1", true, false, false},

		// IPv6 CIDR
		{"IPv6 CIDR /32", "2001:db8::/32", false, true, false},
		{"IPv6 CIDR /48", "2001:db8::/48", false, true, false},
		{"IPv6 CIDR /128", "::1/128", false, true, false},

		// IPv4 addresses
		{"IPv4 address", "192.168.1.1", true, false, false},

		// IPv4 CIDR
		{"IPv4 CIDR /24", "192.168.1.0/24", false, true, false},

		// Invalid inputs
		{"Invalid IP", "not-an-ip", false, false, true},
		{"Empty string", "", false, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isIP, isCIDR, err := ValidateIPOrCIDR(tt.input)
			if tt.shouldErr && err == nil {
				t.Errorf("ValidateIPOrCIDR(%q) expected error, got nil", tt.input)
			}
			if !tt.shouldErr && err != nil {
				t.Errorf("ValidateIPOrCIDR(%q) unexpected error: %v", tt.input, err)
			}
			if isIP != tt.wantIsIP {
				t.Errorf("ValidateIPOrCIDR(%q) isIP = %v, want %v", tt.input, isIP, tt.wantIsIP)
			}
			if isCIDR != tt.wantIsCIDR {
				t.Errorf("ValidateIPOrCIDR(%q) isCIDR = %v, want %v", tt.input, isCIDR, tt.wantIsCIDR)
			}
		})
	}
}

// TestCrowdSecCompatibility tests formats that CrowdSec IpInRange expects
func TestCrowdSecCompatibility(t *testing.T) {
	// These are real-world IPv6 formats that CrowdSec's IpInRange should accept
	crowdsecFormats := []string{
		"2001:db8::1",             // Compressed documentation prefix
		"fe80::1",                 // Link-local
		"::1",                     // Loopback
		"::ffff:192.0.2.1",        // IPv4-mapped IPv6
		"2001:db8::/32",           // Documentation CIDR
		"fe80::/10",               // Link-local CIDR
		"fc00::/7",                // Unique local CIDR
		"::/0",                    // Default route
		"ff02::1",                 // Multicast all nodes
		"2001:0db8::1",            // With leading zeros
		"2001:db8:0:0:0:0:0:1",    // Expanded without compression
	}

	for _, format := range crowdsecFormats {
		t.Run("CrowdSec format: "+format, func(t *testing.T) {
			var err error
			if containsSlash(format) {
				err = ValidateCIDR(format)
			} else {
				err = ValidateIPAddress(format)
			}
			if err != nil {
				t.Errorf("ValidateIPAddress/ValidateCIDR(%q) failed, but CrowdSec expects this format: %v", format, err)
			}
		})
	}
}

// Helper function to check if string contains slash
func containsSlash(s string) bool {
	for _, c := range s {
		if c == '/' {
			return true
		}
	}
	return false
}
