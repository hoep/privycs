package value_objects

import "fmt"

// OpenVPNAuthType defines the authentication type for OpenVPN providers
type OpenVPNAuthType string

const (
	// Certificate - Client certificate authentication only
	Certificate OpenVPNAuthType = "certificate"

	// UserPass - Username/password authentication only
	UserPass OpenVPNAuthType = "userpass"

	// CertificateUserPass - Both certificate and username/password
	CertificateUserPass OpenVPNAuthType = "certificate_userpass"
)

// AllOpenVPNAuthTypes returns all valid auth types
func AllOpenVPNAuthTypes() []OpenVPNAuthType {
	return []OpenVPNAuthType{
		Certificate,
		UserPass,
		CertificateUserPass,
	}
}

// IsValid validates the auth type value
func (a OpenVPNAuthType) IsValid() bool {
	switch a {
	case Certificate, UserPass, CertificateUserPass:
		return true
	default:
		return false
	}
}

// String returns the string representation
func (a OpenVPNAuthType) String() string {
	return string(a)
}

// Validate returns an error if invalid
func (a OpenVPNAuthType) Validate() error {
	if !a.IsValid() {
		return fmt.Errorf("invalid OpenVPN auth type: %s", a)
	}
	return nil
}

// RequiresCertificate checks if auth type needs client certificate
func (a OpenVPNAuthType) RequiresCertificate() bool {
	return a == Certificate || a == CertificateUserPass
}

// RequiresUserPass checks if auth type needs username/password
func (a OpenVPNAuthType) RequiresUserPass() bool {
	return a == UserPass || a == CertificateUserPass
}

// OpenVPNAuthTypeFromString creates an OpenVPNAuthType from a string
func OpenVPNAuthTypeFromString(s string) OpenVPNAuthType {
	switch s {
	case "certificate":
		return Certificate
	case "userpass":
		return UserPass
	case "certificate_userpass":
		return CertificateUserPass
	default:
		return Certificate
	}
}
