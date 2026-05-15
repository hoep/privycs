package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"strings"
)

// ============================================================================
// OpenVPN Client Configuration Generator
// ============================================================================
// Generates complete .ovpn configuration files with embedded certificates.
// All certificates are decrypted before embedding into the configuration.
// Server address is resolved from agent_configurations table.
// ============================================================================

// OpenVPNConfigGenerator handles generation of OpenVPN client configurations
type OpenVPNConfigGenerator struct {
	db              *sql.DB
	agentKeyManager *AgentKeyManager
}

// NewOpenVPNConfigGenerator creates a new OpenVPN config generator
func NewOpenVPNConfigGenerator(db *sql.DB, agentKeyManager *AgentKeyManager) *OpenVPNConfigGenerator {
	return &OpenVPNConfigGenerator{
		db:              db,
		agentKeyManager: agentKeyManager,
	}
}

// ConfigGenerationData holds all data needed to generate a client configuration
type ConfigGenerationData struct {
	// Client info
	Client *OpenVPNClient

	// Interface info
	Interface *OpenVPNInterface

	// CA info
	CA *OpenVPNCA

	// Server endpoint info
	ServerAddress string
	ServerPort    int

	// Decrypted certificates and keys
	CACertPEM     string
	ClientCertPEM string
	ClientKeyPEM  string
	TLSAuthKey    string
	TLSCryptKey   string

	// DNS servers (from agent_configurations)
	DNSServers []string
}

// GenerateClientConfig generates a complete .ovpn configuration file for a client
func (g *OpenVPNConfigGenerator) GenerateClientConfig(ctx context.Context, clientID int) (string, error) {
	// Gather all required data
	data, err := g.gatherConfigData(ctx, clientID)
	if err != nil {
		return "", fmt.Errorf("failed to gather config data: %w", err)
	}

	// Generate the configuration
	config := g.buildConfig(data)
	return config, nil
}

// gatherConfigData collects all necessary data for config generation
func (g *OpenVPNConfigGenerator) gatherConfigData(ctx context.Context, clientID int) (*ConfigGenerationData, error) {
	data := &ConfigGenerationData{}

	// 1. Get client
	clientRepo := NewOpenVPNClientsRepository(g.db)
	client, err := clientRepo.GetByID(ctx, clientID)
	if err != nil {
		return nil, fmt.Errorf("failed to get client: %w", err)
	}
	if client.CertificateRevoked {
		return nil, fmt.Errorf("client certificate is revoked")
	}
	data.Client = client

	// 2. Get interface
	interfaceRepo := NewOpenVPNInterfacesRepository(g.db)
	iface, err := interfaceRepo.GetByID(ctx, client.InterfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get interface: %w", err)
	}
	data.Interface = iface
	data.ServerPort = iface.ListenPort

	// 3. Get CA certificate
	if iface.CAID != nil {
		caRepo := NewOpenVPNCARepository(g.db)
		ca, err := caRepo.GetByID(ctx, *iface.CAID)
		if err != nil {
			return nil, fmt.Errorf("failed to get CA: %w", err)
		}
		data.CA = ca
		data.CACertPEM = ca.CACert
	}

	// 4. Get server address from agent_configurations
	serverAddr, err := g.resolveServerAddress(ctx, iface.AgentID)
	if err != nil {
		logger.Warning("Failed to resolve server address for agent %s: %v", iface.AgentID, err)
		data.ServerAddress = "<server-address>" // Fallback placeholder
	} else {
		data.ServerAddress = serverAddr
	}

	// 5. Decrypt client certificate and key
	if client.CertificatePEM != nil && *client.CertificatePEM != "" {
		data.ClientCertPEM = *client.CertificatePEM
	}

	if client.PrivateKeyEncrypted != nil && *client.PrivateKeyEncrypted != "" {
		decryptedKey, err := g.agentKeyManager.decryptKey(*client.PrivateKeyEncrypted)
		if err != nil {
			logger.Warning("Failed to decrypt client private key: %v", err)
			// Try without decryption - key might be stored in plain PEM for development
			data.ClientKeyPEM = *client.PrivateKeyEncrypted
		} else {
			data.ClientKeyPEM = decryptedKey
		}
	}

	// 6. Get TLS keys from interface
	if iface.TLSAuthKey != nil && *iface.TLSAuthKey != "" {
		data.TLSAuthKey = *iface.TLSAuthKey
	}
	if iface.TLSCryptKey != nil && *iface.TLSCryptKey != "" {
		data.TLSCryptKey = *iface.TLSCryptKey
	}

	// 7. Load DNS servers from agent_configurations
	data.DNSServers = g.loadDNSServers(ctx, iface.AgentID)

	return data, nil
}

// resolveServerAddress gets the server address from agent_configurations
func (g *OpenVPNConfigGenerator) resolveServerAddress(ctx context.Context, agentID string) (string, error) {
	var publicIPv4, publicIPv6, publicFQDN, endpointPreference sql.NullString

	query := `
		SELECT public_ipv4, public_ipv6, public_fqdn, endpoint_preference
		FROM agent_configurations
		WHERE agent_id = $1`

	err := g.db.QueryRowContext(ctx, query, agentID).Scan(
		&publicIPv4, &publicIPv6, &publicFQDN, &endpointPreference,
	)
	if err != nil {
		return "", fmt.Errorf("failed to query agent configuration: %w", err)
	}

	preference := "auto"
	if endpointPreference.Valid {
		preference = endpointPreference.String
	}

	// Resolve based on preference
	switch preference {
	case "fqdn":
		if publicFQDN.Valid && publicFQDN.String != "" {
			return publicFQDN.String, nil
		}
	case "ipv6":
		if publicIPv6.Valid && publicIPv6.String != "" {
			return publicIPv6.String, nil
		}
	case "ipv4":
		if publicIPv4.Valid && publicIPv4.String != "" {
			return publicIPv4.String, nil
		}
	default: // "auto" - prefer FQDN > IPv4 > IPv6
		if publicFQDN.Valid && publicFQDN.String != "" {
			return publicFQDN.String, nil
		}
		if publicIPv4.Valid && publicIPv4.String != "" {
			return publicIPv4.String, nil
		}
		if publicIPv6.Valid && publicIPv6.String != "" {
			return publicIPv6.String, nil
		}
	}

	return "", fmt.Errorf("no valid server address found")
}

// buildConfig generates the .ovpn configuration string
func (g *OpenVPNConfigGenerator) buildConfig(data *ConfigGenerationData) string {
	var sb strings.Builder

	// Header comment
	sb.WriteString("# OpenVPN Client Configuration\n")
	sb.WriteString(fmt.Sprintf("# Client: %s\n", data.Client.ClientName))
	sb.WriteString(fmt.Sprintf("# Interface: %s\n", data.Interface.InterfaceName))
	sb.WriteString(fmt.Sprintf("# Generated by Privycs Gateway\n"))
	sb.WriteString("#\n")
	sb.WriteString("# IMPORTANT: Keep this file secure - it contains your private key!\n")
	sb.WriteString("\n")

	// Basic client configuration
	sb.WriteString("client\n")
	sb.WriteString(fmt.Sprintf("dev %s\n", data.Interface.DeviceType))
	// Normalize protocol to the v4/v6-agnostic family for the CLIENT side.
	// Server-side keeps udp6 / tcp6 (Linux dual-stack listen via IPV6_V6ONLY=0)
	// but the client .ovpn must use proto udp / tcp — those let the resolver
	// fetch BOTH A and AAAA records and connect via whichever family the
	// kernel selects (Happy Eyeballs RFC 8305 on 2.6+). proto udp6 in the
	// client.ovpn forces AAAA-only resolution with no v4 fallback: on
	// Windows clients with v6-broken networks this fails with
	// "Cannot resolve host address ... [AF_INET6]" and infinite restart.
	clientProto := strings.TrimSuffix(strings.TrimSuffix(data.Interface.Protocol, "6"), "6")
	if clientProto == "" {
		clientProto = "udp"
	}
	sb.WriteString(fmt.Sprintf("proto %s\n", clientProto))
	sb.WriteString(fmt.Sprintf("remote %s %d\n", data.ServerAddress, data.ServerPort))
	sb.WriteString("resolv-retry infinite\n")
	sb.WriteString("nobind\n")
	sb.WriteString("persist-key\n")
	sb.WriteString("persist-tun\n")
	sb.WriteString("\n")

	// Security settings
	sb.WriteString(fmt.Sprintf("cipher %s\n", data.Interface.Cipher))
	sb.WriteString(fmt.Sprintf("auth %s\n", data.Interface.AuthDigest))
	if data.Interface.TLSVersionMin != "" {
		sb.WriteString(fmt.Sprintf("tls-version-min %s\n", data.Interface.TLSVersionMin))
	}
	sb.WriteString("\n")

	// Connection settings
	if data.Interface.KeepaliveInterval > 0 && data.Interface.KeepaliveTimeout > 0 {
		sb.WriteString(fmt.Sprintf("keepalive %d %d\n", data.Interface.KeepaliveInterval, data.Interface.KeepaliveTimeout))
	}

	// NOTE: Persistent tunnel (ping-restart 0) is handled server-side via CCD push
	// The "ping-restart" option can ONLY be pushed by the server, not set in client config
	// See: cmd/agent/websocket_agent_openvpn_client.go -> updateOpenVPNClientCCDCommand()

	// Compression (if configured)
	if data.Interface.Compress != nil && *data.Interface.Compress != "" {
		compress := *data.Interface.Compress
		if compress == "lz4" || compress == "lz4-v2" {
			sb.WriteString(fmt.Sprintf("compress %s\n", compress))
		} else if compress == "lzo" {
			sb.WriteString("comp-lzo\n")
		}
	}
	sb.WriteString("\n")

	// MTU settings for overlay clients (double encapsulation: OpenVPN + WireGuard exit tunnel)
	// Standard OpenVPN MTU: 1500 - OpenVPN overhead (~70) = ~1430
	// Overlay OpenVPN MTU: 1500 - WG outer (60) - OpenVPN (70) - headroom (50) = 1320
	if data.Interface.InterfaceRole == "overlay_clients" {
		sb.WriteString("# MTU reduced for overlay routing (double encapsulation)\n")
		sb.WriteString("tun-mtu 1320\n")
		sb.WriteString("mssfix 1280\n")
	}
	sb.WriteString("\n")

	// DNS servers (pushed to client via dhcp-option)
	if len(data.DNSServers) > 0 {
		sb.WriteString("# DNS servers for VPN\n")
		for _, dns := range data.DNSServers {
			sb.WriteString(fmt.Sprintf("dhcp-option DNS %s\n", dns))
		}
		sb.WriteString("\n")
	}

	// Remote certificate verification
	sb.WriteString("remote-cert-tls server\n")
	sb.WriteString("\n")

	// Verbosity
	sb.WriteString(fmt.Sprintf("verb %d\n", data.Interface.LogVerbosity))
	sb.WriteString("\n")

	// Mute repeated messages
	sb.WriteString("mute-replay-warnings\n")
	sb.WriteString("\n")

	// Embedded CA certificate
	if data.CACertPEM != "" {
		sb.WriteString("<ca>\n")
		sb.WriteString(ensurePEMNewlines(data.CACertPEM))
		sb.WriteString("</ca>\n")
		sb.WriteString("\n")
	}

	// Embedded client certificate
	if data.ClientCertPEM != "" {
		sb.WriteString("<cert>\n")
		sb.WriteString(ensurePEMNewlines(data.ClientCertPEM))
		sb.WriteString("</cert>\n")
		sb.WriteString("\n")
	}

	// Embedded client private key
	if data.ClientKeyPEM != "" {
		sb.WriteString("<key>\n")
		sb.WriteString(ensurePEMNewlines(data.ClientKeyPEM))
		sb.WriteString("</key>\n")
		sb.WriteString("\n")
	}

	// TLS-Auth key (if configured)
	if data.TLSAuthKey != "" {
		sb.WriteString("key-direction 1\n")
		sb.WriteString("<tls-auth>\n")
		sb.WriteString(ensurePEMNewlines(data.TLSAuthKey))
		sb.WriteString("</tls-auth>\n")
		sb.WriteString("\n")
	} else if data.TLSCryptKey != "" {
		// TLS-Crypt (newer, preferred over TLS-Auth)
		sb.WriteString("<tls-crypt>\n")
		sb.WriteString(ensurePEMNewlines(data.TLSCryptKey))
		sb.WriteString("</tls-crypt>\n")
		sb.WriteString("\n")
	}

	return sb.String()
}

// ensurePEMNewlines ensures the PEM content has proper newlines
func ensurePEMNewlines(pem string) string {
	// Trim any leading/trailing whitespace
	pem = strings.TrimSpace(pem)

	// Ensure it ends with a newline
	if !strings.HasSuffix(pem, "\n") {
		pem += "\n"
	}

	return pem
}

// loadDNSServers retrieves DNS server addresses from agent_configurations
// for the given agent ID.
func (g *OpenVPNConfigGenerator) loadDNSServers(ctx context.Context, agentID string) []string {
	query := `
		SELECT ac.dns_ipv4_primary, ac.dns_ipv4_secondary,
		       ac.dns_ipv6_primary, ac.dns_ipv6_secondary
		FROM agent_configurations ac
		WHERE ac.agent_id = $1`

	var dnsV4Pri, dnsV4Sec, dnsV6Pri, dnsV6Sec sql.NullString
	err := g.db.QueryRowContext(ctx, query, agentID).Scan(&dnsV4Pri, &dnsV4Sec, &dnsV6Pri, &dnsV6Sec)
	if err != nil {
		logger.Warning("Failed to load DNS servers for agent %s: %v", agentID, err)
		return nil
	}

	var servers []string
	for _, s := range []sql.NullString{dnsV4Pri, dnsV4Sec, dnsV6Pri, dnsV6Sec} {
		if s.Valid && s.String != "" {
			servers = append(servers, s.String)
		}
	}
	return servers
}

// UpdateClientConfigFile updates the stored config_file for a client
func (g *OpenVPNConfigGenerator) UpdateClientConfigFile(ctx context.Context, clientID int) error {
	config, err := g.GenerateClientConfig(ctx, clientID)
	if err != nil {
		return fmt.Errorf("failed to generate config: %w", err)
	}

	query := `UPDATE openvpn_clients SET config_file = $1, updated_at = NOW() WHERE id = $2`
	_, err = g.db.ExecContext(ctx, query, config, clientID)
	if err != nil {
		return fmt.Errorf("failed to update config file: %w", err)
	}

	logger.Info("Updated config file for client %d", clientID)
	return nil
}

// RegenerateAllClientConfigs regenerates configs for all clients of an interface
// Call this when interface settings change (e.g., server address, cipher)
func (g *OpenVPNConfigGenerator) RegenerateAllClientConfigs(ctx context.Context, interfaceID int) error {
	query := `SELECT id FROM openvpn_clients WHERE interface_id = $1 AND certificate_revoked = false`

	rows, err := g.db.QueryContext(ctx, query, interfaceID)
	if err != nil {
		return fmt.Errorf("failed to query clients: %w", err)
	}
	defer rows.Close()

	var clientIDs []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			logger.Warning("Failed to scan client ID: %v", err)
			continue
		}
		clientIDs = append(clientIDs, id)
	}

	logger.Info("Regenerating configs for %d clients of interface %d", len(clientIDs), interfaceID)

	for _, clientID := range clientIDs {
		if err := g.UpdateClientConfigFile(ctx, clientID); err != nil {
			logger.Error("Failed to regenerate config for client %d: %v", clientID, err)
			// Continue with other clients
		}
	}

	return nil
}

// ConfigMetadata contains metadata about a generated configuration
type ConfigMetadata struct {
	ClientID      int    `json:"client_id"`
	ClientName    string `json:"client_name"`
	InterfaceID   int    `json:"interface_id"`
	InterfaceName string `json:"interface_name"`
	ServerAddress string `json:"server_address"`
	ServerPort    int    `json:"server_port"`
	Protocol      string `json:"protocol"`
	Cipher        string `json:"cipher"`
	HasCA         bool   `json:"has_ca"`
	HasClientCert bool   `json:"has_client_cert"`
	HasClientKey  bool   `json:"has_client_key"`
	HasTLSAuth    bool   `json:"has_tls_auth"`
	HasTLSCrypt   bool   `json:"has_tls_crypt"`
}

// GetConfigMetadata returns metadata about a client's configuration
func (g *OpenVPNConfigGenerator) GetConfigMetadata(ctx context.Context, clientID int) (*ConfigMetadata, error) {
	data, err := g.gatherConfigData(ctx, clientID)
	if err != nil {
		return nil, err
	}

	return &ConfigMetadata{
		ClientID:      data.Client.ID,
		ClientName:    data.Client.ClientName,
		InterfaceID:   data.Interface.ID,
		InterfaceName: data.Interface.InterfaceName,
		ServerAddress: data.ServerAddress,
		ServerPort:    data.ServerPort,
		Protocol:      data.Interface.Protocol,
		Cipher:        data.Interface.Cipher,
		HasCA:         data.CACertPEM != "",
		HasClientCert: data.ClientCertPEM != "",
		HasClientKey:  data.ClientKeyPEM != "",
		HasTLSAuth:    data.TLSAuthKey != "",
		HasTLSCrypt:   data.TLSCryptKey != "",
	}, nil
}
