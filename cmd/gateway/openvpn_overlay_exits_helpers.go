package main

import (
	"context"
	"database/sql"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	gwservices "github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

// OpenVPN overlay exit helper functions -- split out of
// openvpn_overlay_exits_api.go for cohesion. Pure same-package relocation,
// no logic change.

// ============================================================================
// Helper Functions
// ============================================================================

// formatExitResponse formats an exit entity for JSON response
func (g *Gateway) formatExitResponse(exit *entities.OpenVPNOverlayExit) map[string]interface{} {
	return map[string]interface{}{
		"id":                   exit.ID,
		"provider_id":          exit.ProviderID,
		"exit_name":            exit.ExitName,
		"description":          exit.Description,
		"server_hostname":      exit.ServerHostname,
		"server_ip":            exit.ServerIP,
		"port":                 exit.Port,
		"protocol":             exit.Protocol,
		"cipher":               exit.Cipher,
		"auth":                 exit.Auth,
		"auth_username":        exit.AuthUsername,
		"has_auth_password":    exit.AuthPasswordEncrypted != nil && *exit.AuthPasswordEncrypted != "",
		"extra_config":         exit.ExtraConfig,
		"country_code":         exit.CountryCode,
		"country_name":         exit.CountryName,
		"city":                 exit.City,
		"region":               exit.Region,
		"latitude":             exit.Latitude,
		"longitude":            exit.Longitude,
		"network_namespace":    exit.NetworkNamespace,
		"veth_host":            exit.VethHost,
		"veth_namespace":       exit.VethNamespace,
		"veth_subnet":          exit.VethSubnet,
		"tunnel_ip":            exit.TunnelIP,
		"is_active":            exit.IsActive,
		"health_status":        exit.HealthStatus.String(),
		"latency_ms":           exit.LatencyMs,
		"last_health_check":    exit.LastHealthCheck,
		"consecutive_failures": exit.ConsecutiveFailures,
		"bytes_received":       exit.BytesReceived,
		"bytes_sent":           exit.BytesSent,
		"max_connections":      exit.MaxConnections,
		"current_connections":  exit.CurrentConnections,
		"weight":               exit.Weight,
		"autostart":            exit.Autostart,
		"config_hash":          exit.ConfigHash,
		"created_at":           exit.CreatedAt,
		"updated_at":           exit.UpdatedAt,
	}
}

// lookupProviderInterfaceName finds the OpenVPN interface associated with a provider
// The interface name is typically derived from the provider name (e.g., "ovnVPNProviders1 Provider" -> "ovnVPNProviders1")
func (g *Gateway) lookupProviderInterfaceName(ctx context.Context, providerName string) string {
	// Remove common suffixes to get the base name
	baseName := strings.TrimSuffix(providerName, " Provider")
	baseName = strings.TrimSuffix(baseName, " provider")
	baseName = strings.TrimSpace(baseName)

	if baseName == "" {
		return ""
	}

	// Query for an interface with a matching name
	var interfaceName sql.NullString
	err := repository.NewOverlayRoutingSQL(g.dbManager.GetDB()).GetOpenVPNInterfaceNameByNameRow(ctx, baseName).Scan(&interfaceName)

	if err == nil && interfaceName.Valid {
		return interfaceName.String
	}

	// If exact match not found, return the base name as fallback
	return baseName
}

// generateOpenVPNOverlayConfig is a thin adapter over
// services.BuildOpenVPNOverlayConfig: it lifts the one side effect (decrypting
// the client key via the gateway key manager) out and passes the plaintext PEM
// into the pure renderer. The decrypt is gated identically to the <key> block,
// so behavior is byte-identical.
func (g *Gateway) generateOpenVPNOverlayConfig(exit *entities.OpenVPNOverlayExit, provider *entities.OpenVPNOverlayProvider) string {
	clientKey := ""
	if provider.ClientKeyEncrypted != nil && *provider.ClientKeyEncrypted != "" {
		clientKey = g.decryptKeyMaterial("", *provider.ClientKeyEncrypted)
	}
	return gwservices.BuildOpenVPNOverlayConfig(exit, provider, clientKey)
}

// Suppress unused import warning for sql
var _ = sql.ErrNoRows
