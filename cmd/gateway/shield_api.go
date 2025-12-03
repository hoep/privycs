package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// ShieldConnection represents an active overlay client connection
type ShieldConnection struct {
	ID                    int       `json:"id"`
	PeerID                int       `json:"peer_id"`
	PeerName              string    `json:"peer_name"`
	PeerPublicKey         string    `json:"peer_public_key"`
	InterfaceName         string    `json:"interface_name"`
	InterfaceRole         string    `json:"interface_role"`
	ClientIP              string    `json:"client_ip"`
	ClientCountry         string    `json:"client_country_name"`
	ClientCountryCode     string    `json:"client_country_code"`
	ClientCity            string    `json:"client_city"`
	ClientLatitude        float64   `json:"client_latitude"`
	ClientLongitude       float64   `json:"client_longitude"`
	ExitPeerID            int       `json:"exit_peer_id"`
	ExitPeerName          string    `json:"exit_peer_name"`
	ExitCountry           string    `json:"exit_country_name"`
	ExitCountryCode       string    `json:"exit_country_code"`
	ExitCity              string    `json:"exit_city"`
	ExitLatitude          float64   `json:"exit_latitude"`
	ExitLongitude         float64   `json:"exit_longitude"`
	ConnectionStatus      string    `json:"connection_status"`
	LatencyMs             float64   `json:"latency_ms"`
	BandwidthUpMbps       float64   `json:"bandwidth_up_mbps"`
	BandwidthDownMbps     float64   `json:"bandwidth_down_mbps"`
	PacketLoss            float64   `json:"packet_loss_percent"`
	RoutingPolicy         string    `json:"routing_policy"`
	RoutingVia            string    `json:"routing_via"`
	ConnectedAt           time.Time `json:"connected_at"`
	LastHandshake         time.Time `json:"last_handshake"`
	UpdatedAt             time.Time `json:"updated_at"`
	LatencyQuality        string    `json:"latency_quality"`
	SecondsSinceHandshake int       `json:"seconds_since_handshake"`
}

// shieldConnectionDB is for scanning nullable database columns
type shieldConnectionDB struct {
	ID                    int
	PeerID                int
	PeerName              string
	PeerPublicKey         string
	ClientIP              string
	ClientCountryCode     string
	ClientCountry         string
	ClientCity            string
	ClientLatitude        sql.NullFloat64
	ClientLongitude       sql.NullFloat64
	ExitPeerID            sql.NullInt32
	ExitPeerName          string
	ExitCountryCode       string
	ExitCountry           string
	ExitCity              string
	ExitLatitude          sql.NullFloat64
	ExitLongitude         sql.NullFloat64
	ConnectionStatus      string
	LatencyMs             sql.NullFloat64
	BandwidthUpMbps       sql.NullFloat64
	BandwidthDownMbps     sql.NullFloat64
	PacketLoss            sql.NullFloat64
	RoutingPolicy         string
	RoutingVia            string
	InterfaceName         string
	InterfaceRole         string
	ConnectedAt           time.Time
	LastHandshake         time.Time
	UpdatedAt             time.Time
	LatencyQuality        string
	SecondsSinceHandshake int
}

// toShieldConnection converts DB struct with NullFloat64 to API struct
func (db *shieldConnectionDB) toShieldConnection() ShieldConnection {
	return ShieldConnection{
		ID:                    db.ID,
		PeerID:                db.PeerID,
		PeerName:              db.PeerName,
		PeerPublicKey:         db.PeerPublicKey,
		InterfaceName:         db.InterfaceName,
		InterfaceRole:         db.InterfaceRole,
		ClientIP:              db.ClientIP,
		ClientCountry:         db.ClientCountry,
		ClientCountryCode:     db.ClientCountryCode,
		ClientCity:            db.ClientCity,
		ClientLatitude:        db.ClientLatitude.Float64,
		ClientLongitude:       db.ClientLongitude.Float64,
		ExitPeerID:            int(db.ExitPeerID.Int32),
		ExitPeerName:          db.ExitPeerName,
		ExitCountry:           db.ExitCountry,
		ExitCountryCode:       db.ExitCountryCode,
		ExitCity:              db.ExitCity,
		ExitLatitude:          db.ExitLatitude.Float64,
		ExitLongitude:         db.ExitLongitude.Float64,
		ConnectionStatus:      db.ConnectionStatus,
		LatencyMs:             db.LatencyMs.Float64,
		BandwidthUpMbps:       db.BandwidthUpMbps.Float64,
		BandwidthDownMbps:     db.BandwidthDownMbps.Float64,
		PacketLoss:            db.PacketLoss.Float64,
		RoutingPolicy:         db.RoutingPolicy,
		RoutingVia:            db.RoutingVia,
		ConnectedAt:           db.ConnectedAt,
		LastHandshake:         db.LastHandshake,
		UpdatedAt:             db.UpdatedAt,
		LatencyQuality:        db.LatencyQuality,
		SecondsSinceHandshake: db.SecondsSinceHandshake,
	}
}

// ExitPoint represents an available VPN exit point
type ExitPoint struct {
	ID            int     `json:"id"`
	PeerName      string  `json:"peer_name"`
	AgentID       string  `json:"agent_id"`
	CountryCode   string  `json:"country_code"`
	CountryName   string  `json:"country_name"`
	City          string  `json:"city"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	ActiveClients int     `json:"active_clients"`
	AvgLatencyMs  float64 `json:"avg_latency_ms"`
	Status        string  `json:"status"`
}

// HandleGetActiveShields returns all active overlay client connections
// GET /api/v1/vpn/overlay/active-shields
// Requires: JWT Authentication
func (g *Gateway) HandleGetActiveShields(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Query parameters for filtering
	interfaceName := r.URL.Query().Get("interface")
	routingPolicy := r.URL.Query().Get("policy")
	latencyMax := r.URL.Query().Get("max_latency")

	logger.Debug("GET /api/v1/vpn/overlay/active-shields | interface=%s, policy=%s, max_latency=%s",
		interfaceName, routingPolicy, latencyMax)

	// Build SQL query with filters - get only latest entry per peer
	query := `
		SELECT DISTINCT ON (osc.peer_id)
			osc.id, osc.peer_id, COALESCE(wp.peer_name, osc.peer_name) as peer_name, osc.peer_public_key,
			osc.client_ip, osc.client_country_code, osc.client_country_name,
			osc.client_city, osc.client_latitude, osc.client_longitude,
			osc.exit_peer_id, osc.exit_peer_name,
			osc.exit_country_code, osc.exit_country_name, osc.exit_city,
			osc.exit_latitude, osc.exit_longitude,
			osc.connection_status, osc.latency_ms,
			osc.bandwidth_up_mbps, osc.bandwidth_down_mbps, osc.packet_loss_percent,
			osc.routing_policy, osc.routing_via,
			wi.interface_name, wi.interface_role,
			osc.connected_at, osc.last_handshake, osc.updated_at,
			CASE
				WHEN osc.latency_ms < 50 THEN 'excellent'
				WHEN osc.latency_ms < 100 THEN 'good'
				WHEN osc.latency_ms < 200 THEN 'acceptable'
				ELSE 'poor'
			END as latency_quality,
			EXTRACT(EPOCH FROM (NOW() - osc.last_handshake))::INTEGER as seconds_since_handshake
		FROM overlay_shield_connections osc
		JOIN wireguard_interfaces wi ON osc.interface_id = wi.id
		LEFT JOIN wireguard_peers wp ON osc.peer_id = wp.id
		WHERE osc.connection_status = 'active'
		  AND osc.updated_at > NOW() - INTERVAL '5 minutes'
		  AND wi.interface_role = 'overlay_clients'
	`

	args := []interface{}{}
	argCount := 1

	if interfaceName != "" {
		query += fmt.Sprintf(" AND wi.interface_name = $%d", argCount)
		args = append(args, interfaceName)
		argCount++
	}

	if routingPolicy != "" {
		query += fmt.Sprintf(" AND osc.routing_policy = $%d", argCount)
		args = append(args, routingPolicy)
		argCount++
	}

	if latencyMax != "" {
		query += fmt.Sprintf(" AND osc.latency_ms <= $%d", argCount)
		args = append(args, latencyMax)
		argCount++
	}

	query += " ORDER BY osc.peer_id, osc.updated_at DESC"

	// Execute query
	rows, err := g.dbManager.GetDB().QueryContext(ctx, query, args...)
	if err != nil {
		logger.Error("Failed to query active shields: %v", err)
		http.Error(w, "Database query failed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	logger.Debug("Query executed successfully, reading rows...")
	shields := []ShieldConnection{}
	rowCount := 0
	for rows.Next() {
		rowCount++
		var dbShield shieldConnectionDB
		err := rows.Scan(
			&dbShield.ID,
			&dbShield.PeerID,
			&dbShield.PeerName,
			&dbShield.PeerPublicKey,
			&dbShield.ClientIP,
			&dbShield.ClientCountryCode,
			&dbShield.ClientCountry,
			&dbShield.ClientCity,
			&dbShield.ClientLatitude,
			&dbShield.ClientLongitude,
			&dbShield.ExitPeerID,
			&dbShield.ExitPeerName,
			&dbShield.ExitCountryCode,
			&dbShield.ExitCountry,
			&dbShield.ExitCity,
			&dbShield.ExitLatitude,
			&dbShield.ExitLongitude,
			&dbShield.ConnectionStatus,
			&dbShield.LatencyMs,
			&dbShield.BandwidthUpMbps,
			&dbShield.BandwidthDownMbps,
			&dbShield.PacketLoss,
			&dbShield.RoutingPolicy,
			&dbShield.RoutingVia,
			&dbShield.InterfaceName,
			&dbShield.InterfaceRole,
			&dbShield.ConnectedAt,
			&dbShield.LastHandshake,
			&dbShield.UpdatedAt,
			&dbShield.LatencyQuality,
			&dbShield.SecondsSinceHandshake,
		)
		if err != nil {
			logger.Error("CRITICAL: Failed to scan shield row %d: %v", rowCount, err)
			logger.Error("Row data types may not match struct fields")
			continue
		}
		shield := dbShield.toShieldConnection()
		shields = append(shields, shield)
		logger.Debug("Scanned shield: peer=%s, interface=%s, latency=%.1fms", shield.PeerName, shield.InterfaceName, shield.LatencyMs)
	}

	logger.Info("Processed %d rows, successfully scanned %d shields", rowCount, len(shields))

	// Calculate statistics
	stats := g.calculateShieldStats(shields)

	response := map[string]interface{}{
		"status":    "success",
		"shields":   shields,
		"count":     len(shields),
		"stats":     stats,
		"timestamp": time.Now().Unix(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	logger.Info("API Request: GET /api/v1/vpn/overlay/active-shields | Shields: %d", len(shields))
}

// HandleGetShieldDetails returns detailed information for a specific shield
// GET /api/v1/vpn/overlay/shields/{peer_id}
func (g *Gateway) HandleGetShieldDetails(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	peerID := vars["peer_id"]

	logger.Debug("GET /api/v1/vpn/overlay/shields/%s", peerID)

	query := `
		SELECT
			osc.id, osc.peer_id, osc.peer_name, osc.peer_public_key,
			osc.client_ip, osc.client_country_code, osc.client_country_name,
			osc.client_city, osc.client_latitude, osc.client_longitude,
			osc.exit_peer_id, osc.exit_peer_name,
			osc.exit_country_code, osc.exit_country_name, osc.exit_city,
			osc.exit_latitude, osc.exit_longitude,
			osc.connection_status, osc.latency_ms,
			osc.bandwidth_up_mbps, osc.bandwidth_down_mbps, osc.packet_loss_percent,
			osc.routing_policy, osc.routing_via,
			wi.interface_name, wi.interface_role,
			osc.connected_at, osc.last_handshake, osc.updated_at
		FROM overlay_shield_connections osc
		JOIN wireguard_interfaces wi ON osc.interface_id = wi.id
		WHERE osc.peer_id = $1
	`

	var shield ShieldConnection
	err := g.dbManager.GetDB().QueryRowContext(ctx, query, peerID).Scan(
		&shield.ID,
		&shield.PeerID,
		&shield.PeerName,
		&shield.PeerPublicKey,
		&shield.ClientIP,
		&shield.ClientCountryCode,
		&shield.ClientCountry,
		&shield.ClientCity,
		&shield.ClientLatitude,
		&shield.ClientLongitude,
		&shield.ExitPeerID,
		&shield.ExitPeerName,
		&shield.ExitCountryCode,
		&shield.ExitCountry,
		&shield.ExitCity,
		&shield.ExitLatitude,
		&shield.ExitLongitude,
		&shield.ConnectionStatus,
		&shield.LatencyMs,
		&shield.BandwidthUpMbps,
		&shield.BandwidthDownMbps,
		&shield.PacketLoss,
		&shield.RoutingPolicy,
		&shield.RoutingVia,
		&shield.InterfaceName,
		&shield.InterfaceRole,
		&shield.ConnectedAt,
		&shield.LastHandshake,
		&shield.UpdatedAt,
	)

	if err != nil {
		logger.Error("Failed to get shield details for peer %s: %v", peerID, err)
		http.Error(w, "Shield not found", http.StatusNotFound)
		return
	}

	response := map[string]interface{}{
		"status": "success",
		"shield": shield,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// HandleChangeShieldExit changes the exit point for a specific overlay client
// POST /api/v1/vpn/overlay/shields/{peer_id}/change-exit
// Requires: JWT Authentication
func (g *Gateway) HandleChangeShieldExit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract peer_id from URL
	vars := mux.Vars(r)
	peerID := vars["peer_id"]

	logger.Debug("POST /api/v1/vpn/overlay/shields/%s/change-exit", peerID)

	// Parse request body
	var req struct {
		NewExitPeerID int    `json:"new_exit_peer_id"`
		Reason        string `json:"reason"` // manual, latency_optimization, geo_optimization
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Invalid request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Input validation
	if req.NewExitPeerID <= 0 {
		http.Error(w, "Invalid exit peer ID", http.StatusBadRequest)
		return
	}

	// Validate new exit peer exists and is an exit point
	var exitPeerName string
	var exitAgentID string
	var interfaceID int
	err := g.dbManager.GetDB().QueryRowContext(ctx, `
		SELECT p.peer_name, i.agent_id, i.id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1 AND i.interface_role = 'overlay_providers'
	`, req.NewExitPeerID).Scan(&exitPeerName, &exitAgentID, &interfaceID)

	if err != nil {
		logger.Error("Invalid exit peer ID %d: %v", req.NewExitPeerID, err)
		http.Error(w, "Invalid exit peer", http.StatusBadRequest)
		return
	}

	// Update routing rule in database (keep existing routing_policy)
	_, err = g.dbManager.GetDB().ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET routing_provider_peer_id = $1,
			updated_at = NOW()
		WHERE peer_id = $2
	`, req.NewExitPeerID, peerID)

	if err != nil {
		logger.Error("Failed to update routing rule: %v", err)
		http.Error(w, "Database update failed", http.StatusInternalServerError)
		return
	}

	// Trigger routing update on agent
	peerIDInt := 0
	fmt.Sscanf(peerID, "%d", &peerIDInt)
	g.triggerRoutingUpdate(ctx, peerIDInt, req.NewExitPeerID, interfaceID)

	logger.Info("Shield exit changed: peer=%s, new_exit=%s (ID=%d), reason=%s",
		peerID, exitPeerName, req.NewExitPeerID, req.Reason)

	response := map[string]interface{}{
		"status":        "success",
		"message":       "Exit point changed successfully",
		"new_exit_name": exitPeerName,
		"peer_id":       peerID,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// HandleGetExitPoints returns available VPN exit points
// GET /api/v1/vpn/overlay/exit-points?peer_id=123
func (g *Gateway) HandleGetExitPoints(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get peer_id from query parameter to filter by routing policy
	peerIDStr := r.URL.Query().Get("peer_id")
	var routingPolicy string
	var clientCountryCode string
	var clientLatency float64

	if peerIDStr != "" {
		var peerID int
		if _, err := fmt.Sscanf(peerIDStr, "%d", &peerID); err == nil {
			// Get routing policy, client country, and client latency for this peer
			err := g.dbManager.GetDB().QueryRowContext(ctx, `
				SELECT COALESCE(routing_policy, 'geo'),
				       COALESCE(client_country_code, ''),
				       COALESCE(latency_ms, 0)
				FROM overlay_shield_connections
				WHERE peer_id = $1 AND connection_status = 'active'
				LIMIT 1
			`, peerID).Scan(&routingPolicy, &clientCountryCode, &clientLatency)

			if err != nil {
				logger.Debug("No routing policy found for peer_id %d, using 'geo' as default", peerID)
				routingPolicy = "geo"
			}
		}
	} else {
		// No peer_id provided, default to 'geo'
		routingPolicy = "geo"
	}

	logger.Debug("GET /api/v1/vpn/overlay/exit-points (peer_id=%s, routing_policy=%s, client_country=%s, client_latency=%.2f)", peerIDStr, routingPolicy, clientCountryCode, clientLatency)

	var query string
	var args []interface{}

	if routingPolicy == "geo" && clientCountryCode != "" {
		// GEO routing: Try to get exit points in same country first, fallback to nearest by total latency
		query = `
			WITH same_country AS (
				SELECT
					p.id,
					p.peer_name,
					i.agent_id,
					COALESCE(p.provider_country_code, p.country_code, '') as country_code,
					COALESCE(p.provider_country_code, p.country_code, '') as country_name,
					COALESCE(p.provider_city, '') as city,
					0 as latitude,
					0 as longitude,
					COUNT(osc.id) as active_clients,
					COALESCE(p.latency_ms, 0) as avg_latency_ms,
					'online' as status,
					($2 + COALESCE(p.latency_ms, 0)) as total_latency
				FROM wireguard_peers p
				JOIN wireguard_interfaces i ON p.interface_id = i.id
				LEFT JOIN overlay_shield_connections osc ON osc.exit_peer_id = p.id AND osc.connection_status = 'active'
				WHERE i.interface_role = 'overlay_providers'
				  AND p.is_connected = true
				  AND p.health_status = 'healthy'
				  AND COALESCE(p.provider_country_code, p.country_code) = $1
				GROUP BY p.id, p.peer_name, i.agent_id, p.provider_country_code,
						 p.country_code, p.provider_city, p.latency_ms
				ORDER BY total_latency ASC
			),
			nearby AS (
				SELECT
					p.id,
					p.peer_name,
					i.agent_id,
					COALESCE(p.provider_country_code, p.country_code, '') as country_code,
					COALESCE(p.provider_country_code, p.country_code, '') as country_name,
					COALESCE(p.provider_city, '') as city,
					0 as latitude,
					0 as longitude,
					COUNT(osc.id) as active_clients,
					COALESCE(p.latency_ms, 0) as avg_latency_ms,
					'online' as status,
					($2 + COALESCE(p.latency_ms, 0)) as total_latency
				FROM wireguard_peers p
				JOIN wireguard_interfaces i ON p.interface_id = i.id
				LEFT JOIN overlay_shield_connections osc ON osc.exit_peer_id = p.id AND osc.connection_status = 'active'
				WHERE i.interface_role = 'overlay_providers'
				  AND p.is_connected = true
				  AND p.health_status = 'healthy'
				  AND COALESCE(p.provider_country_code, p.country_code) != $1
				GROUP BY p.id, p.peer_name, i.agent_id, p.provider_country_code,
						 p.country_code, p.provider_city, p.latency_ms
				ORDER BY total_latency ASC
				LIMIT 5
			)
			SELECT id, peer_name, agent_id, country_code, country_name, city, latitude, longitude, active_clients, avg_latency_ms, status
			FROM (
				SELECT *, 1 as priority FROM same_country
				UNION ALL
				SELECT *, 2 as priority FROM nearby WHERE (SELECT COUNT(*) FROM same_country) = 0
			) combined
			ORDER BY priority, total_latency ASC
		`
		args = []interface{}{clientCountryCode, clientLatency}
	} else {
		// MANUAL routing or no country: return all healthy exit points
		query = `
			SELECT
				p.id,
				p.peer_name,
				i.agent_id,
				COALESCE(p.provider_country_code, p.country_code, ''),
				COALESCE(p.provider_country_code, p.country_code, ''),
				COALESCE(p.provider_city, ''),
				0 as latitude,
				0 as longitude,
				COUNT(osc.id) as active_clients,
				COALESCE(p.latency_ms, 0) as avg_latency_ms,
				'online' as status
			FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			LEFT JOIN overlay_shield_connections osc ON osc.exit_peer_id = p.id AND osc.connection_status = 'active'
			WHERE i.interface_role = 'overlay_providers'
			  AND p.is_connected = true
			  AND p.health_status = 'healthy'
			GROUP BY p.id, p.peer_name, i.agent_id, p.provider_country_code,
					 p.country_code, p.provider_city, p.latency_ms
			ORDER BY active_clients DESC, avg_latency_ms ASC
		`
	}

	var rows *sql.Rows
	var err error
	if len(args) > 0 {
		rows, err = g.dbManager.GetDB().QueryContext(ctx, query, args...)
	} else {
		rows, err = g.dbManager.GetDB().QueryContext(ctx, query)
	}
	if err != nil {
		logger.Error("Failed to query exit points: %v", err)
		http.Error(w, "Database query failed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	exitPoints := []ExitPoint{}
	for rows.Next() {
		var ep ExitPoint
		err := rows.Scan(
			&ep.ID,
			&ep.PeerName,
			&ep.AgentID,
			&ep.CountryCode,
			&ep.CountryName,
			&ep.City,
			&ep.Latitude,
			&ep.Longitude,
			&ep.ActiveClients,
			&ep.AvgLatencyMs,
			&ep.Status,
		)
		if err != nil {
			logger.Error("Failed to scan exit point row: %v", err)
			continue
		}
		exitPoints = append(exitPoints, ep)
	}

	response := map[string]interface{}{
		"status":      "success",
		"exit_points": exitPoints,
		"count":       len(exitPoints),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	logger.Info("API Request: GET /api/v1/vpn/overlay/exit-points | Count: %d", len(exitPoints))
}

// HandleGetShieldStats returns statistics for active shields
// GET /api/v1/vpn/overlay/shield-stats
func (g *Gateway) HandleGetShieldStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	logger.Debug("GET /api/v1/vpn/overlay/shield-stats")

	// Query all active shields
	query := `
		SELECT
			osc.latency_ms,
			osc.client_country_code
		FROM overlay_shield_connections osc
		WHERE osc.connection_status = 'active'
		  AND osc.updated_at > NOW() - INTERVAL '5 minutes'
	`

	rows, err := g.dbManager.GetDB().QueryContext(ctx, query)
	if err != nil {
		logger.Error("Failed to query shield stats: %v", err)
		http.Error(w, "Database query failed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	shields := []ShieldConnection{}
	for rows.Next() {
		var shield ShieldConnection
		if err := rows.Scan(&shield.LatencyMs, &shield.ClientCountryCode); err != nil {
			continue
		}
		shields = append(shields, shield)
	}

	stats := g.calculateShieldStats(shields)

	response := map[string]interface{}{
		"status":    "success",
		"stats":     stats,
		"timestamp": time.Now().Unix(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// calculateShieldStats generates statistics for active shields
func (g *Gateway) calculateShieldStats(shields []ShieldConnection) map[string]interface{} {
	if len(shields) == 0 {
		return map[string]interface{}{
			"total_active":       0,
			"countries":          0,
			"avg_latency_ms":     0,
			"latency_excellent":  0,
			"latency_good":       0,
			"latency_acceptable": 0,
			"latency_poor":       0,
		}
	}

	countrySet := make(map[string]bool)
	var totalLatency float64
	latencyBuckets := map[string]int{
		"excellent":  0, // < 50ms
		"good":       0, // 50-100ms
		"acceptable": 0, // 100-200ms
		"poor":       0, // > 200ms
	}

	for _, shield := range shields {
		if shield.ClientCountryCode != "" {
			countrySet[shield.ClientCountryCode] = true
		}
		totalLatency += shield.LatencyMs

		// Categorize latency
		if shield.LatencyMs < 50 {
			latencyBuckets["excellent"]++
		} else if shield.LatencyMs < 100 {
			latencyBuckets["good"]++
		} else if shield.LatencyMs < 200 {
			latencyBuckets["acceptable"]++
		} else {
			latencyBuckets["poor"]++
		}
	}

	return map[string]interface{}{
		"total_active":       len(shields),
		"countries":          len(countrySet),
		"avg_latency_ms":     totalLatency / float64(len(shields)),
		"latency_excellent":  latencyBuckets["excellent"],
		"latency_good":       latencyBuckets["good"],
		"latency_acceptable": latencyBuckets["acceptable"],
		"latency_poor":       latencyBuckets["poor"],
	}
}

// Note: triggerRoutingUpdate is already implemented in overlay_client_routing_api.go
// This method sends WebSocket commands to agents to update routing for overlay clients
