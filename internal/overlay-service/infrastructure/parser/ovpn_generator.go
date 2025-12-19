package parser

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

// ConfigGenerator generates OpenVPN configuration files
type ConfigGenerator struct{}

// NewConfigGenerator creates a new config generator
func NewConfigGenerator() *ConfigGenerator {
	return &ConfigGenerator{}
}

// GenerateExitConfig generates a complete .ovpn config for an overlay exit
func (g *ConfigGenerator) GenerateExitConfig(
	provider *entities.OpenVPNOverlayProvider,
	exit *entities.OpenVPNOverlayExit,
	clientKey string, // Decrypted client key
	authPassword string, // Decrypted auth password (if needed)
) (string, string, error) {
	var sb strings.Builder

	// Client mode
	sb.WriteString("client\n")
	sb.WriteString("pull\n")

	// Device type
	sb.WriteString("dev tun\n")
	sb.WriteString("dev-type tun\n")

	// Remote server
	protocol := exit.Protocol
	port := exit.Port
	hostname := exit.ServerHostname

	// Use resolved IP if available for stability
	if exit.ServerIP != nil && *exit.ServerIP != "" {
		sb.WriteString(fmt.Sprintf("remote %s %d %s\n", *exit.ServerIP, port, protocol))
		// Also add hostname as backup
		sb.WriteString(fmt.Sprintf("remote %s %d %s\n", hostname, port, protocol))
	} else {
		sb.WriteString(fmt.Sprintf("remote %s %d %s\n", hostname, port, protocol))
	}

	sb.WriteString(fmt.Sprintf("proto %s\n", protocol))

	// Resolve retry
	sb.WriteString("resolv-retry infinite\n")
	sb.WriteString("nobind\n")

	// Persist settings
	sb.WriteString("persist-key\n")
	sb.WriteString("persist-tun\n")

	// Cipher and auth
	cipher := provider.DefaultCipher
	if exit.Cipher != nil && *exit.Cipher != "" {
		cipher = *exit.Cipher
	}
	sb.WriteString(fmt.Sprintf("cipher %s\n", cipher))

	auth := provider.DefaultAuth
	if exit.Auth != nil && *exit.Auth != "" {
		auth = *exit.Auth
	}
	sb.WriteString(fmt.Sprintf("auth %s\n", auth))

	// TLS settings
	sb.WriteString("remote-cert-tls server\n")
	sb.WriteString("tls-client\n")

	// DCO (Data Channel Offload)
	if provider.UseDCO {
		sb.WriteString("# Enable kernel data channel offload\n")
		// DCO is auto-detected by modern OpenVPN
	}

	// User/pass auth
	if provider.AuthType.RequiresUserPass() {
		sb.WriteString("auth-user-pass /etc/openvpn/overlays/auth.txt\n")
	}

	// Verbosity
	sb.WriteString("verb 3\n")
	sb.WriteString("mute-replay-warnings\n")

	// Extra options from provider
	if provider.ExtraOptions != nil && *provider.ExtraOptions != "" {
		sb.WriteString("\n# Provider extra options\n")
		sb.WriteString(*provider.ExtraOptions)
		sb.WriteString("\n")
	}

	// Inline CA certificate
	sb.WriteString("\n<ca>\n")
	sb.WriteString(strings.TrimSpace(provider.CACertificate))
	sb.WriteString("\n</ca>\n")

	// Inline client certificate (if certificate auth)
	if provider.AuthType.RequiresCertificate() && provider.ClientCertificate != nil {
		sb.WriteString("\n<cert>\n")
		sb.WriteString(strings.TrimSpace(*provider.ClientCertificate))
		sb.WriteString("\n</cert>\n")

		// Inline client key
		if clientKey != "" {
			sb.WriteString("\n<key>\n")
			sb.WriteString(strings.TrimSpace(clientKey))
			sb.WriteString("\n</key>\n")
		}
	}

	// TLS Auth or TLS Crypt
	if provider.TLSCryptKey != nil && *provider.TLSCryptKey != "" {
		sb.WriteString("\n<tls-crypt>\n")
		sb.WriteString(strings.TrimSpace(*provider.TLSCryptKey))
		sb.WriteString("\n</tls-crypt>\n")
	} else if provider.TLSAuthKey != nil && *provider.TLSAuthKey != "" {
		sb.WriteString("\n<tls-auth>\n")
		sb.WriteString(strings.TrimSpace(*provider.TLSAuthKey))
		sb.WriteString("\n</tls-auth>\n")
		if provider.TLSAuthDirection != nil {
			sb.WriteString(fmt.Sprintf("key-direction %d\n", *provider.TLSAuthDirection))
		}
	}

	config := sb.String()

	// Calculate hash
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(config)))

	return config, hash, nil
}

// GenerateAuthFile generates the auth-user-pass file content
func (g *ConfigGenerator) GenerateAuthFile(username, password string) string {
	return fmt.Sprintf("%s\n%s\n", username, password)
}

// GenerateNamespaceStartScript generates a script to start OpenVPN in a namespace
func (g *ConfigGenerator) GenerateNamespaceStartScript(
	namespace string,
	configPath string,
	useDCO bool,
) string {
	var sb strings.Builder

	sb.WriteString("#!/bin/bash\n")
	sb.WriteString("set -e\n\n")

	sb.WriteString(fmt.Sprintf("NAMESPACE=\"%s\"\n", namespace))
	sb.WriteString(fmt.Sprintf("CONFIG=\"%s\"\n", configPath))
	sb.WriteString("\n")

	// Check if namespace exists
	sb.WriteString("if ! ip netns list | grep -q \"$NAMESPACE\"; then\n")
	sb.WriteString("    echo \"Namespace $NAMESPACE does not exist\"\n")
	sb.WriteString("    exit 1\n")
	sb.WriteString("fi\n\n")

	// Start OpenVPN in namespace
	sb.WriteString("echo \"Starting OpenVPN in namespace $NAMESPACE...\"\n")

	if useDCO {
		sb.WriteString("# With DCO kernel offload\n")
		sb.WriteString("ip netns exec $NAMESPACE openvpn \\\n")
		sb.WriteString("    --config $CONFIG \\\n")
		sb.WriteString("    --daemon openvpn-$NAMESPACE \\\n")
		sb.WriteString("    --writepid /var/run/openvpn-$NAMESPACE.pid \\\n")
		sb.WriteString("    --log /var/log/openvpn-$NAMESPACE.log\n")
	} else {
		sb.WriteString("ip netns exec $NAMESPACE openvpn \\\n")
		sb.WriteString("    --config $CONFIG \\\n")
		sb.WriteString("    --daemon openvpn-$NAMESPACE \\\n")
		sb.WriteString("    --writepid /var/run/openvpn-$NAMESPACE.pid \\\n")
		sb.WriteString("    --log /var/log/openvpn-$NAMESPACE.log \\\n")
		sb.WriteString("    --disable-dco\n")
	}

	sb.WriteString("\necho \"OpenVPN started in namespace $NAMESPACE\"\n")

	return sb.String()
}

// GenerateNamespaceStopScript generates a script to stop OpenVPN in a namespace
func (g *ConfigGenerator) GenerateNamespaceStopScript(namespace string) string {
	var sb strings.Builder

	sb.WriteString("#!/bin/bash\n")
	sb.WriteString("set -e\n\n")

	sb.WriteString(fmt.Sprintf("NAMESPACE=\"%s\"\n", namespace))
	sb.WriteString("PIDFILE=\"/var/run/openvpn-$NAMESPACE.pid\"\n\n")

	sb.WriteString("if [ -f $PIDFILE ]; then\n")
	sb.WriteString("    PID=$(cat $PIDFILE)\n")
	sb.WriteString("    if kill -0 $PID 2>/dev/null; then\n")
	sb.WriteString("        echo \"Stopping OpenVPN (PID $PID) in namespace $NAMESPACE...\"\n")
	sb.WriteString("        kill $PID\n")
	sb.WriteString("        sleep 2\n")
	sb.WriteString("        if kill -0 $PID 2>/dev/null; then\n")
	sb.WriteString("            echo \"Force killing OpenVPN...\"\n")
	sb.WriteString("            kill -9 $PID\n")
	sb.WriteString("        fi\n")
	sb.WriteString("    fi\n")
	sb.WriteString("    rm -f $PIDFILE\n")
	sb.WriteString("fi\n\n")

	sb.WriteString("echo \"OpenVPN stopped in namespace $NAMESPACE\"\n")

	return sb.String()
}
