package value_objects

import "fmt"

// OpenVPNProviderType defines known VPN provider types
type OpenVPNProviderType string

const (
	// Mullvad - Mullvad VPN provider
	Mullvad OpenVPNProviderType = "mullvad"

	// NordVPN - NordVPN provider
	NordVPN OpenVPNProviderType = "nordvpn"

	// ProtonVPN - ProtonVPN provider
	ProtonVPN OpenVPNProviderType = "protonvpn"

	// ExpressVPN - ExpressVPN provider
	ExpressVPN OpenVPNProviderType = "expressvpn"

	// Surfshark - Surfshark VPN provider
	Surfshark OpenVPNProviderType = "surfshark"

	// Custom - Custom/self-hosted OpenVPN server
	Custom OpenVPNProviderType = "custom"
)

// AllOpenVPNProviderTypes returns all valid provider types
func AllOpenVPNProviderTypes() []OpenVPNProviderType {
	return []OpenVPNProviderType{
		Mullvad,
		NordVPN,
		ProtonVPN,
		ExpressVPN,
		Surfshark,
		Custom,
	}
}

// IsValid validates the provider type value
func (p OpenVPNProviderType) IsValid() bool {
	switch p {
	case Mullvad, NordVPN, ProtonVPN, ExpressVPN, Surfshark, Custom:
		return true
	default:
		return false
	}
}

// String returns the string representation
func (p OpenVPNProviderType) String() string {
	return string(p)
}

// Validate returns an error if invalid
func (p OpenVPNProviderType) Validate() error {
	if !p.IsValid() {
		return fmt.Errorf("invalid OpenVPN provider type: %s", p)
	}
	return nil
}

// DefaultPort returns the default port for this provider
func (p OpenVPNProviderType) DefaultPort() int {
	switch p {
	case NordVPN:
		return 1194
	case Mullvad:
		return 1301
	case ProtonVPN:
		return 1194
	default:
		return 1194
	}
}

// DefaultProtocol returns the default protocol for this provider
func (p OpenVPNProviderType) DefaultProtocol() string {
	return "udp"
}

// SupportsDCO checks if provider supports Data Channel Offload
func (p OpenVPNProviderType) SupportsDCO() bool {
	// All providers support DCO if the kernel module is available
	return true
}

// DefaultCipher returns the recommended cipher for this provider
func (p OpenVPNProviderType) DefaultCipher() string {
	switch p {
	case NordVPN:
		return "AES-256-GCM"
	case Mullvad:
		return "AES-256-GCM"
	case ProtonVPN:
		return "AES-256-GCM"
	default:
		return "AES-256-GCM"
	}
}

// DefaultAuth returns the recommended auth digest for this provider
func (p OpenVPNProviderType) DefaultAuth() string {
	return "SHA512"
}

// OpenVPNProviderTypeFromString creates an OpenVPNProviderType from a string
func OpenVPNProviderTypeFromString(s string) OpenVPNProviderType {
	switch s {
	case "mullvad":
		return Mullvad
	case "nordvpn":
		return NordVPN
	case "protonvpn":
		return ProtonVPN
	case "expressvpn":
		return ExpressVPN
	case "surfshark":
		return Surfshark
	case "custom":
		return Custom
	default:
		return Custom
	}
}
