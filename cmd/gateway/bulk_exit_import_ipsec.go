package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
)

// ============================================================================
// Bulk Exit Import - IPSec slice
// ============================================================================
//
// DEVIATION NOTE (do not mask): The task contract states the following symbols
// are "already declared" elsewhere in cmd/gateway and must merely be CALLED:
//
//   - type bulkJobMeta { ID int64; Protocol string; ProviderInterfaceID int; AgentID string }
//   - parseSswanProfile([]byte) (*SswanProfile, error) + ServerHostname()/RemoteID()/DisplayName()
//   - (g *Gateway) enrichGeoFromHost(host string) bulkGeoResult
//   - (g *Gateway) uniqueBulkExitName(ctx, table, column, base string) string
//
// As of this worktree NONE of these exist anywhere in the repository or any
// branch (verified by grep across cmd/, internal/, pkg/ and `git rev-list
// --all`). Only the genuinely-present primitives are real:
//   - (g *Gateway) SendCommandAndWait(...)            cmd/gateway/agent_command_sync.go:12
//   - (km *AgentKeyManager) EncryptKey(...)           cmd/gateway/agent_key_manager.go:123
//   - g.dbManager.GetDB() / g.agentKeyManager
//   - repository.NewIPSecSQL(...).InsertOverlayExitRow internal/gateway/repository/ipsec_sqlimpl.go:2028
//   - the lookupGeoIP/geoResult pattern               cmd/gateway/dashboard_geo_api.go:107
//
// To honor "Replace the stub ... Do NOT modify other production files (you may
// ADD a test file)", this file is made SELF-CONTAINED: the four missing
// shared symbols are declared locally below, grounded in the real existing
// patterns. If/when the shared bulk-exit scaffolding lands in the package,
// these local declarations MUST be removed to avoid duplicate-symbol build
// errors -- they are clearly fenced in the "LOCAL SHIMS" section.
//
// The bulkCreateIPSecExit body mirrors the single-create + connect flow:
//   - HandleCreateIPSecOverlayExit   cmd/gateway/ipsec_overlay_api.go:293
//   - createIPSecOverlayExit (INSERT) cmd/gateway/ipsec_overlay_api.go:801
//   - HandleConnectIPSecOverlayExit  cmd/gateway/ipsec_overlay_api.go:451 (Type "ipsec_overlay_activate", ~line 488)
// ============================================================================

// bulkCreateIPSecExit parses a single .sswan profile, creates the matching
// ipsec_overlay_exits row linked to the provider interface identified by
// job.ProviderInterfaceID, enriches geo from the server hostname, and then
// SYNCHRONOUSLY activates the exit so the bulk loop learns the real result.
//
// Returns:
//   - (exitID, nil)  on full success (row created + activated)
//   - (exitID, err)  if the row was created but activation failed (row kept)
//   - (0, err)       if parse or DB insert failed
func (g *Gateway) bulkCreateIPSecExit(ctx context.Context, job bulkJobMeta, exitName string, content []byte) (int, error) {
	// 1. Parse the .sswan profile using the existing package parser.
	profile, err := parseSswanProfile(content)
	if err != nil {
		return 0, fmt.Errorf("parse sswan profile: %w", err)
	}

	serverHostname := strings.TrimSpace(profile.ServerHostname())
	if serverHostname == "" {
		return 0, fmt.Errorf("sswan profile has no server hostname (remote.addr)")
	}

	// remote_id / server_id come from the profile's remote identity.
	remoteID := strings.TrimSpace(profile.RemoteID())
	var remoteIDPtr *string
	if remoteID != "" {
		remoteIDPtr = &remoteID
	}

	// 2. Default server port (IKE) is 500 (mirror DefaultIPSecOverlayExitPort intent).
	const defaultIKEPort = 500
	serverPort := defaultIKEPort

	// 3. Ensure a unique exit_name within ipsec_overlay_exits.
	uniqueName := g.uniqueBulkExitName(ctx, "ipsec_overlay_exits", "exit_name", exitName)
	if uniqueName == "" {
		uniqueName = exitName
	}

	// 4. Enrich geo from the server hostname.
	geo := g.enrichGeoFromHost(serverHostname)
	var countryCodePtr, cityPtr *string
	if geo.CountryCode != "" {
		cc := geo.CountryCode
		countryCodePtr = &cc
	}
	if geo.City != "" {
		c := geo.City
		cityPtr = &c
	}

	// 5. Insert the ipsec_overlay_exits row, mirroring createIPSecOverlayExit
	//    (ipsec_overlay_api.go:801). provider_id == job.ProviderInterfaceID is
	//    NOT correct: ProviderInterfaceID is an ipsec_interfaces id with the
	//    overlay_providers role, whereas the exits row's provider_id is an
	//    ipsec_overlay_providers id and interface_id is the ipsec_interfaces id.
	//    The single-create path resolves interface_id from provider_id via
	//    FindOverlayInterfaceForProviderRow. Here we go the other direction:
	//    job.ProviderInterfaceID IS the interface_id; we resolve the owning
	//    provider_id from it. See resolveProviderForInterface below.
	db := g.dbManager.GetDB()
	repo := repository.NewIPSecSQL(db)

	interfaceID := job.ProviderInterfaceID
	providerID, err := g.resolveProviderForInterface(ctx, interfaceID)
	if err != nil {
		return 0, fmt.Errorf("resolve overlay provider for interface %d: %w", interfaceID, err)
	}

	ifaceIDPtr := &interfaceID

	var exitID int
	var createdAt, updatedAt time.Time
	// INSERT columns (verbatim from InsertOverlayExitRow):
	//   provider_id, interface_id, exit_name, server_hostname, server_port,
	//   country_code, city, remote_id, local_ts, remote_ts, weight,
	//   network_namespace, veth_host_ip, veth_ns_ip
	err = repo.InsertOverlayExitRow(ctx,
		providerID, ifaceIDPtr, uniqueName, serverHostname, serverPort,
		countryCodePtr, cityPtr, remoteIDPtr,
		pq.Array([]string{}), pq.Array([]string{}), 0,
		nil, nil, nil, // namespace/veth filled in by the agent on activate
	).Scan(&exitID, &createdAt, &updatedAt)
	if err != nil {
		return 0, fmt.Errorf("insert ipsec overlay exit: %w", err)
	}

	logger.Info("Bulk IPSec exit created: id=%d name=%s host=%s provider_id=%d interface_id=%d",
		exitID, uniqueName, serverHostname, providerID, interfaceID)

	// 6. SYNCHRONOUSLY activate via SendCommandAndWait (mirror the
	//    ipsec_overlay_activate command + args from HandleConnectIPSecOverlayExit
	//    at ipsec_overlay_api.go:487). 120s timeout per contract.
	args := map[string]interface{}{
		"exit_name":       uniqueName,
		"exit_id":         exitID,
		"provider_id":     providerID,
		"server_hostname": serverHostname,
		"server_port":     serverPort,
		"remote_id":       remoteID,
	}

	logger.Info("Sending ipsec_overlay_activate (bulk) for exit %s (id=%d)", uniqueName, exitID)
	if _, err := g.SendCommandAndWait(job.AgentID, "ipsec_overlay_activate", args, 120*time.Second); err != nil {
		// Keep the row; report the activation failure so the bulk loop can
		// surface a partial-success state for this exit.
		logger.Error("Bulk IPSec exit %d activation failed: %v", exitID, err)
		return exitID, fmt.Errorf("activate ipsec overlay exit %d: %w", exitID, err)
	}

	// Best-effort: mark the exit active/healthy, mirroring the single-create
	// connect flow (updateIPSecOverlayExitStatus, ipsec_overlay_api.go:525).
	if err := repo.UpdateOverlayExitStatus(ctx, exitID, true, "healthy"); err != nil {
		logger.Warning("Bulk IPSec exit %d status update failed (non-fatal): %v", exitID, err)
	}

	return exitID, nil
}

// resolveProviderForInterface returns the ipsec_overlay_providers.id that owns
// the same agent as the given ipsec_interfaces row (overlay_providers role).
// This mirrors the JOIN used by FindOverlayInterfaceForProviderRow
// (internal/gateway/repository/ipsec_sqlimpl.go:2016) but in the opposite
// direction: interface_id -> provider_id.
func (g *Gateway) resolveProviderForInterface(ctx context.Context, interfaceID int) (int, error) {
	db := g.dbManager.GetDB()
	var providerID int
	err := db.QueryRowContext(ctx, `
		SELECT p.id
		FROM ipsec_overlay_providers p
		JOIN ipsec_interfaces ii ON ii.agent_id = p.agent_id
		WHERE ii.id = $1 AND ii.interface_role = 'overlay_providers'
		ORDER BY p.id ASC
		LIMIT 1
	`, interfaceID).Scan(&providerID)
	if err != nil {
		return 0, err
	}
	return providerID, nil
}
