package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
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
	CACertPEM        string
	ClientCertPEM    string
	ClientKeyPEM     string
	TLSAuthKey       string
	TLSCryptKey      string
	TLSMode          string
	TLSCryptV2Client string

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

	return g.configFromData(data)
}

// configFromData renders the client configuration from gathered data.
//
// A config without a server address cannot connect. It used to carry a
// "remote <server-address>" placeholder that clients accepted and then
// failed on; now no config is handed out until the site has an address.
func (g *OpenVPNConfigGenerator) configFromData(data *ConfigGenerationData) (string, error) {
	if data.ServerAddress == "" {
		return "", errOpenVPNNoServerAddress
	}
	return g.buildConfig(data), nil
}

// errOpenVPNNoServerAddress: the client's site has no public address (IPv4,
// IPv6 or FQDN), so no usable client configuration can be generated.
var errOpenVPNNoServerAddress = errors.New("the site has no public address, so a client configuration could not reach the server; set the site's public IPv4, IPv6 or FQDN under Sites > the site > Configuration > Endpoints, then download the configuration again")

// respondOpenVPNConfigError answers a failed client configuration: 409 with
// the reason when the site has no public address, otherwise 500.
func respondOpenVPNConfigError(w http.ResponseWriter, err error) {
	if errors.Is(err, errOpenVPNNoServerAddress) {
		respondWithJSON(w, http.StatusConflict, map[string]interface{}{
			"success": false,
			"code":    "site_has_no_public_address",
			"message": errOpenVPNNoServerAddress.Error(),
		})
		return
	}
	respondWithError(w, http.StatusInternalServerError, "Failed to generate configuration", nil)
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

	// 4. Get server address from agent_configurations. Left empty when the
	// site has none; GenerateClientConfig refuses then (see
	// errOpenVPNNoServerAddress), metadata just shows it as missing.
	serverAddr, err := g.resolveServerAddress(ctx, iface.AgentID)
	if err != nil {
		logger.Warning("Failed to resolve server address for agent %s: %v", iface.AgentID, err)
	} else {
		data.ServerAddress = serverAddr
	}

	// 5. Decrypt client certificate and key
	if client.CertificatePEM != nil && *client.CertificatePEM != "" {
		data.ClientCertPEM = *client.CertificatePEM
	}

	if client.PrivateKeyEncrypted != nil && *client.PrivateKeyEncrypted != "" {
		// Tolerant decrypt: handles plaintext PEM plus master-key and
		// agent-key envelopes (the latter from cloned clients).
		data.ClientKeyPEM = g.agentKeyManager.decryptKeyMaterial(iface.AgentID, *client.PrivateKeyEncrypted)
	}

	// 6. Get TLS keys from interface
	data.TLSMode = iface.TLSMode
	if iface.TLSAuthKey != nil && *iface.TLSAuthKey != "" {
		data.TLSAuthKey = *iface.TLSAuthKey
	}
	if iface.TLSCryptKey != nil && *iface.TLSCryptKey != "" {
		data.TLSCryptKey = *iface.TLSCryptKey
	}
	// TLS-Crypt-v2: per-client key (stored on the client row), embedded into
	// the .ovpn instead of the shared tls-auth/tls-crypt key.
	if iface.TLSMode == "tls-crypt-v2" {
		if v2Key, err := clientRepo.GetTLSCryptV2ClientKey(ctx, clientID); err == nil {
			data.TLSCryptV2Client = v2Key
		} else {
			logger.Warning("Failed to load tls-crypt-v2 client key for client %d: %v", clientID, err)
		}
	}

	// 7. Load DNS servers from agent_configurations
	data.DNSServers = g.loadDNSServers(ctx, iface.AgentID)

	return data, nil
}

// resolveServerAddress gets the server address from agent_configurations
func (g *OpenVPNConfigGenerator) resolveServerAddress(ctx context.Context, agentID string) (string, error) {
	var publicIPv4, publicIPv6, publicFQDN, endpointPreference sql.NullString

	err := repository.NewOpenVPNConfigGenSQL(g.db).GetAgentPublicAddressRow(ctx, agentID).Scan(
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
	// Pure assembly lives in services.BuildOpenVPNClientConfig; this adapter
	// maps the (DB-loaded, decrypted) ConfigGenerationData onto the flat params.
	compress := ""
	if data.Interface.Compress != nil {
		compress = *data.Interface.Compress
	}
	return services.BuildOpenVPNClientConfig(services.OpenVPNClientConfigParams{
		ClientName:        data.Client.ClientName,
		InterfaceName:     data.Interface.InterfaceName,
		DeviceType:        data.Interface.DeviceType,
		Protocol:          data.Interface.Protocol,
		ServerAddress:     data.ServerAddress,
		ServerPort:        data.ServerPort,
		Cipher:            data.Interface.Cipher,
		AuthDigest:        data.Interface.AuthDigest,
		TLSVersionMin:     data.Interface.TLSVersionMin,
		KeepaliveInterval: data.Interface.KeepaliveInterval,
		KeepaliveTimeout:  data.Interface.KeepaliveTimeout,
		Compress:          compress,
		InterfaceRole:     data.Interface.InterfaceRole,
		DNSServers:        data.DNSServers,
		LogVerbosity:      data.Interface.LogVerbosity,
		CACertPEM:         data.CACertPEM,
		ClientCertPEM:     data.ClientCertPEM,
		ClientKeyPEM:      data.ClientKeyPEM,
		TLSAuthKey:        data.TLSAuthKey,
		TLSCryptKey:       data.TLSCryptKey,
		TLSMode:           data.TLSMode,
		TLSCryptV2Client:  data.TLSCryptV2Client,
	})
}

// ensurePEMNewlines moved to internal/gateway/services.

// loadDNSServers retrieves DNS server addresses from agent_configurations
// for the given agent ID.
func (g *OpenVPNConfigGenerator) loadDNSServers(ctx context.Context, agentID string) []string {
	var dnsV4Pri, dnsV4Sec, dnsV6Pri, dnsV6Sec sql.NullString
	err := repository.NewOpenVPNConfigGenSQL(g.db).
		GetAgentDNSServersAllRow(ctx, agentID).Scan(&dnsV4Pri, &dnsV4Sec, &dnsV6Pri, &dnsV6Sec)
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

	err = repository.NewOpenVPNConfigGenSQL(g.db).SetOpenVPNClientConfigFile(ctx, config, clientID)
	if err != nil {
		return fmt.Errorf("failed to update config file: %w", err)
	}

	logger.Info("Updated config file for client %d", clientID)
	return nil
}

// RegenerateAllClientConfigs regenerates configs for all clients of an interface
// Call this when interface settings change (e.g., server address, cipher)
func (g *OpenVPNConfigGenerator) RegenerateAllClientConfigs(ctx context.Context, interfaceID int) error {
	rows, err := repository.NewOpenVPNConfigGenSQL(g.db).ListOpenVPNClientIDsForRegenRows(ctx, interfaceID)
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
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to query clients: %w", err)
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
