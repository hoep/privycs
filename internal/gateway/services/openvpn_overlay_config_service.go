package services

import (
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

// BuildOpenVPNOverlayConfig renders the .ovpn client config for an overlay exit
// from its provider + exit-point entities. Extracted verbatim from cmd/gateway's
// Gateway.generateOpenVPNOverlayConfig; the one side effect -- decrypting the
// client key via the gateway key manager -- is lifted out, so the caller passes
// the already-decrypted client key PEM in (decryptedClientKey). The <key> block
// is still gated on provider.ClientKeyEncrypted being non-empty, exactly as
// before, so output is byte-identical.
func BuildOpenVPNOverlayConfig(exit *entities.OpenVPNOverlayExit, provider *entities.OpenVPNOverlayProvider, decryptedClientKey string) string {
	var config strings.Builder

	// Basic client configuration
	config.WriteString("client\n")
	config.WriteString("dev tun\n")
	config.WriteString(fmt.Sprintf("proto %s\n", exit.Protocol))
	config.WriteString(fmt.Sprintf("remote %s %d\n", exit.ServerHostname, exit.Port))
	config.WriteString("resolv-retry infinite\n")
	config.WriteString("nobind\n")
	// Note: persist-key and persist-tun are deprecated in OpenVPN 2.6+ (keys are always persisted)

	// Security settings
	// remote-cert-tls server ensures the peer certificate has server EKU
	// This is sufficient security for commercial VPN providers
	config.WriteString("remote-cert-tls server\n")

	// Cipher and Auth - exit overrides provider defaults
	cipher := provider.DefaultCipher
	if exit.Cipher != nil && *exit.Cipher != "" {
		cipher = *exit.Cipher
	}
	if cipher != "" {
		config.WriteString(fmt.Sprintf("cipher %s\n", cipher))
	}

	auth := provider.DefaultAuth
	if exit.Auth != nil && *exit.Auth != "" {
		auth = *exit.Auth
	}
	if auth != "" {
		config.WriteString(fmt.Sprintf("auth %s\n", auth))
	}

	// Data Channel Offload (DCO)
	if provider.UseDCO {
		config.WriteString("# Data Channel Offload enabled\n")
	}

	// User/Pass auth reference (actual credentials in separate file)
	if provider.AuthType.RequiresUserPass() {
		config.WriteString("auth-user-pass /tmp/ovpn-auth.txt\n")
	}

	// Verbosity
	config.WriteString("verb 3\n")
	config.WriteString("mute 20\n")

	// CA Certificate
	if provider.CACertificate != "" {
		config.WriteString("\n<ca>\n")
		config.WriteString(strings.TrimSpace(provider.CACertificate))
		config.WriteString("\n</ca>\n")
	}

	// Client Certificate (if certificate auth)
	if provider.ClientCertificate != nil && *provider.ClientCertificate != "" {
		config.WriteString("\n<cert>\n")
		config.WriteString(strings.TrimSpace(*provider.ClientCertificate))
		config.WriteString("\n</cert>\n")
	}

	// Client Key — stored plaintext PEM (the "_encrypted" name is
	// historical); the caller passes the decrypted value (PEM passes through,
	// a genuine envelope is decrypted), so the <key> block is never silently
	// dropped.
	if provider.ClientKeyEncrypted != nil && *provider.ClientKeyEncrypted != "" {
		config.WriteString("\n<key>\n")
		config.WriteString(strings.TrimSpace(decryptedClientKey))
		config.WriteString("\n</key>\n")
	}

	// TLS-Crypt (preferred over TLS-Auth)
	if provider.TLSCryptKey != nil && *provider.TLSCryptKey != "" {
		config.WriteString("\n<tls-crypt>\n")
		config.WriteString(strings.TrimSpace(*provider.TLSCryptKey))
		config.WriteString("\n</tls-crypt>\n")
	} else if provider.TLSAuthKey != nil && *provider.TLSAuthKey != "" {
		// TLS-Auth with direction
		config.WriteString("\n<tls-auth>\n")
		config.WriteString(strings.TrimSpace(*provider.TLSAuthKey))
		config.WriteString("\n</tls-auth>\n")
		if provider.TLSAuthDirection != nil {
			config.WriteString(fmt.Sprintf("key-direction %d\n", *provider.TLSAuthDirection))
		}
	}

	// Provider extra options
	if provider.ExtraOptions != nil && *provider.ExtraOptions != "" {
		config.WriteString("\n# Provider extra options\n")
		config.WriteString(*provider.ExtraOptions)
		config.WriteString("\n")
	}

	// Exit-specific extra config
	if exit.ExtraConfig != nil && *exit.ExtraConfig != "" {
		config.WriteString("\n# Exit-specific config\n")
		config.WriteString(*exit.ExtraConfig)
		config.WriteString("\n")
	}

	return config.String()
}
