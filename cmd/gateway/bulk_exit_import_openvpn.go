package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/overlay-service/application/services"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/parser"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
	"github.com/hoep/privycs/pkg/logger"
)

// bulkCreateOpenVPNExit parses one OpenVPN .ovpn profile, creates an OpenVPN
// overlay exit on job.ProviderInterfaceID and synchronously activates its
// namespace. Returns the created exit id (>0 once the row exists, even if
// activation later fails) and an error.
//
// This mirrors the single "Add OpenVPN exit" flow, which is split across two
// gateway handlers:
//   - HandleCreateOpenVPNOverlayExit (cmd/gateway/openvpn_overlay_exits_api.go:157)
//     builds the entity via entities.NewOpenVPNOverlayExit (provider_id,
//     exit_name, server_hostname, port, protocol), applies SetGeoLocation,
//     encrypts the auth password with g.agentKeyManager.EncryptKey, resolves
//     interface_id and persists via manager.CreateExit (line ~273).
//   - HandleActivateOpenVPNOverlayExit (line 856) generates the .ovpn config
//     from the exit+provider via g.generateOpenVPNOverlayConfig, decrypts the
//     auth credentials (per-exit, falling back to provider) and sends the
//     consolidated "ovpn_overlay_activate" command, then SetActive(true).
//
// PROVIDER_ID MAPPING: job.ProviderInterfaceID is an openvpn_interfaces.id with
// interface_role='overlay_providers'. The exit's provider_id is an
// openvpn_overlay_providers.id. The single path's
// GetProviderOverlayInterfaceIDRow (overlay_routing_sqlimpl.go:1037) establishes
// the canonical linkage: openvpn_overlay_providers.agent_id =
// openvpn_interfaces.agent_id for the overlay_providers interface. We resolve
// the provider in that same direction below (resolveOpenVPNOverlayProviderID).
//
// DEVIATION (documented, no functional change): the prompt lists the three
// agent sub-commands ovpn_overlay_namespace_create -> ovpn_overlay_setup_routing
// -> ovpn_overlay_start. The single-create activation path -- the behaviour we
// must mirror -- does NOT send those individually; it sends ONE consolidated
// "ovpn_overlay_activate" command whose handler (ovpnOverlayActivateCommand,
// cmd/agent/websocket_agent_ovpn_overlay_namespace.go:731) performs exactly that
// sequence internally (create namespace -> veth pair -> setup routing -> start
// OpenVPN) plus agent state management. We send that same single command,
// synchronously via SendCommandAndWait, so the bulk loop learns the
// per-interface result. The gateway never triggers the three sub-commands
// directly anywhere, so issuing them here would diverge from the real flow.
func (g *Gateway) bulkCreateOpenVPNExit(ctx context.Context, job bulkJobMeta, exitName string, content []byte) (int, error) {
	// 1. Parse the .ovpn profile.
	cfg, err := parser.NewParser().Parse(string(content))
	if err != nil {
		return 0, fmt.Errorf("parse .ovpn: %w", err)
	}
	remote := cfg.GetPrimaryRemote()
	if remote == nil || remote.Hostname == "" {
		return 0, fmt.Errorf("parse .ovpn: no remote server defined")
	}
	serverHostname := remote.Hostname
	port := cfg.GetEffectivePort()
	if port <= 0 {
		port = 1194
	}
	protocol := normalizeBulkOpenVPNProtocol(cfg.GetEffectiveProtocol())

	// 2. Resolve provider_id (openvpn_overlay_providers.id) from the provider
	//    interface, mirroring the agent_id linkage of the single path.
	providerID, err := g.resolveOpenVPNOverlayProviderID(ctx, job.ProviderInterfaceID, job.AgentID)
	if err != nil {
		return 0, err
	}

	// 3. Allocate a collision-free exit name.
	uniqueName := g.uniqueBulkExitName(ctx, "openvpn_overlay_exits", "exit_name", exitName)

	// 4. Build the exit entity exactly as HandleCreateOpenVPNOverlayExit does.
	exit, err := entities.NewOpenVPNOverlayExit(providerID, uniqueName, serverHostname, port, protocol)
	if err != nil {
		return 0, fmt.Errorf("build exit: %w", err)
	}

	// Geo enrichment from the remote host -> SetGeoLocation (region left empty,
	// same as the single path when only country/city/lat/lon are known).
	geo := g.enrichGeoFromHost(serverHostname)
	if geo.CountryCode != "" || geo.CountryName != "" || geo.City != "" || geo.Latitude != 0 || geo.Longitude != 0 {
		if err := exit.SetGeoLocation(geo.CountryCode, geo.CountryName, geo.City, "", geo.Latitude, geo.Longitude); err != nil {
			// Non-fatal: a bad geo code must not block exit creation (the bulk
			// rule is "create the exit regardless"). Log and continue.
			logger.Warning("[BulkImport] geo set failed for %s: %v", serverHostname, err)
		}
	}

	// auth-user-pass: the standard .ovpn carries the directive but no inline
	// credentials, so they are inherited from the provider at activation time.
	// If a profile ever embeds them inline, store the username and encrypt the
	// password exactly as the single path does.
	if user, pass, ok := extractBulkOpenVPNUserPass(cfg); ok {
		if user != "" {
			exit.AuthUsername = &user
		}
		if pass != "" {
			encrypted, encErr := g.agentKeyManager.EncryptKey(pass)
			if encErr != nil {
				return 0, fmt.Errorf("encrypt auth password: %w", encErr)
			}
			exit.AuthPasswordEncrypted = &encrypted
		}
	}

	// Resolve interface_id from the provider interface, identical in effect to
	// HandleCreateOpenVPNOverlayExit (openvpn_overlay_exits_api.go:262), where it
	// is looked up from the provider's overlay_providers interface. Here the
	// provider interface id is supplied directly on the job.
	ifaceID := job.ProviderInterfaceID
	exit.InterfaceID = &ifaceID

	// 5. Persist via the same manager.CreateExit the single path uses.
	db := g.dbManager.GetDB()
	providerRepo := persistence.NewPostgresOpenVPNOverlayProviderRepository(db)
	exitRepo := persistence.NewPostgresOpenVPNOverlayExitRepository(db)
	manager := services.NewOpenVPNOverlayManager(providerRepo, exitRepo)

	if err := manager.CreateExit(ctx, exit); err != nil {
		return 0, fmt.Errorf("create exit: %w", err)
	}
	logger.Info("[BulkImport] created OpenVPN overlay exit '%s' (id=%d) for provider %d", uniqueName, exit.ID, providerID)

	// Row exists from here on: any failure returns (exit.ID, err) so it is kept.

	// 6. Activate synchronously, mirroring HandleActivateOpenVPNOverlayExit.
	provider, err := providerRepo.GetByID(ctx, providerID)
	if err != nil {
		return exit.ID, fmt.Errorf("load provider for activation: %w", err)
	}

	configContent := g.generateOpenVPNOverlayConfig(exit, provider)
	if configContent == "" {
		return exit.ID, fmt.Errorf("failed to generate OpenVPN configuration")
	}

	authContent := g.buildBulkOpenVPNAuthContent(exit, provider)

	cmdArgs := map[string]interface{}{
		"exit_id":        exit.ID,
		"exit_name":      exit.ExitName,
		"provider_id":    exit.ProviderID,
		"config_content": configContent,
		"autostart":      exit.Autostart,
		"vpn_endpoint":   fmt.Sprintf("%s:%d", exit.ServerHostname, exit.Port),
		"use_dco":        provider.UseDCO,
	}
	if authContent != "" {
		cmdArgs["auth_content"] = authContent
	}

	if _, err := g.SendCommandAndWait(job.AgentID, "ovpn_overlay_activate", cmdArgs, bulkActivateTimeout); err != nil {
		return exit.ID, fmt.Errorf("activate exit: %w", err)
	}

	// Mark active in DB, mirroring HandleActivateOpenVPNOverlayExit.
	if err := exitRepo.SetActive(ctx, exit.ID, true); err != nil {
		logger.Warning("[BulkImport] exit %d activated but SetActive failed: %v", exit.ID, err)
	}

	logger.Info("[BulkImport] activated OpenVPN overlay exit %d (%s)", exit.ID, exit.ExitName)
	return exit.ID, nil
}

// resolveOpenVPNOverlayProviderID maps a provider interface (openvpn_interfaces.id
// with interface_role='overlay_providers') to its owning OpenVPN overlay provider
// (openvpn_overlay_providers.id). It mirrors the agent_id linkage that the single
// path's GetProviderOverlayInterfaceIDRow uses in the opposite direction
// (overlay_routing_sqlimpl.go:1037). agentID is passed (already on the job) to
// avoid a redundant lookup; the JOIN re-asserts the interface really is an
// overlay_providers interface for that agent.
func (g *Gateway) resolveOpenVPNOverlayProviderID(ctx context.Context, providerInterfaceID int, agentID string) (int, error) {
	var providerID int
	err := g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT p.id
		FROM openvpn_overlay_providers p
		JOIN openvpn_interfaces oi ON oi.agent_id = p.agent_id
		WHERE oi.id = $1
		  AND oi.interface_role = 'overlay_providers'
		  AND p.agent_id = $2
		ORDER BY p.id ASC
		LIMIT 1
	`, providerInterfaceID, agentID).Scan(&providerID)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("no OpenVPN overlay provider found for interface %d (agent %s)", providerInterfaceID, agentID)
	}
	if err != nil {
		return 0, fmt.Errorf("resolve provider for interface %d: %w", providerInterfaceID, err)
	}
	return providerID, nil
}

// buildBulkOpenVPNAuthContent builds the "username\npassword\n" auth-user-pass
// content, prioritising per-exit credentials and falling back to provider
// credentials -- byte-identical to HandleActivateOpenVPNOverlayExit's logic.
func (g *Gateway) buildBulkOpenVPNAuthContent(exit *entities.OpenVPNOverlayExit, provider *entities.OpenVPNOverlayProvider) string {
	var authUsername, authPassword string

	if exit.AuthUsername != nil && *exit.AuthUsername != "" &&
		exit.AuthPasswordEncrypted != nil && *exit.AuthPasswordEncrypted != "" {
		authUsername = *exit.AuthUsername
		if decrypted, err := g.agentKeyManager.decryptKey(*exit.AuthPasswordEncrypted); err != nil {
			logger.Warning("[BulkImport] failed to decrypt exit auth password: %v", err)
		} else {
			authPassword = decrypted
		}
	} else if provider.AuthUsername != nil && *provider.AuthUsername != "" &&
		provider.AuthPasswordEncrypted != nil && *provider.AuthPasswordEncrypted != "" {
		authUsername = *provider.AuthUsername
		if decrypted, err := g.agentKeyManager.decryptKey(*provider.AuthPasswordEncrypted); err != nil {
			logger.Warning("[BulkImport] failed to decrypt provider auth password: %v", err)
		} else {
			authPassword = decrypted
		}
	}

	if authUsername != "" && authPassword != "" {
		return authUsername + "\n" + authPassword + "\n"
	}
	return ""
}

// normalizeBulkOpenVPNProtocol maps the parser's effective protocol onto the set
// entities.NewOpenVPNOverlayExit accepts (udp, tcp, udp6, tcp6). The parser
// already normalises tcp-client/tcp4/udp4; this is a defensive fallback so a
// stray value never fails creation.
func normalizeBulkOpenVPNProtocol(proto string) string {
	switch strings.ToLower(strings.TrimSpace(proto)) {
	case "udp", "tcp", "udp6", "tcp6":
		return strings.ToLower(proto)
	case "tcp-client", "tcp4":
		return "tcp"
	case "udp4":
		return "udp"
	default:
		return "udp"
	}
}

// extractBulkOpenVPNUserPass returns embedded auth-user-pass credentials if the
// profile carries them inline (uncommon). The standard "auth-user-pass"
// directive with no inline block yields no credentials -- they are inherited
// from the provider at activation time, so ok=false in that case. The parser
// (ovpn_parser.go) does not surface an inline credentials block, so this is a
// deliberate no-op kept as a single, named extension point.
func extractBulkOpenVPNUserPass(cfg *parser.OVPNConfig) (user, pass string, ok bool) {
	_ = cfg
	return "", "", false
}
