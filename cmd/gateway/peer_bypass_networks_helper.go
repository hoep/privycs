package main

import (
	"context"
	"database/sql"
	"github.com/hoep/privycs/pkg/logger"
	"strings"
)

// ============================================================================
// PEER BYPASS NETWORKS HELPER
// ============================================================================
//
// This file provides helper functions to read bypass networks from the
// peer_bypass_networks table and reconstruct CSV strings for backwards
// compatibility with Agent WebSocket commands.
//
// MIGRATION: Phase 2 - Centralized table access
// All code should use these helpers instead of reading server_networks field

// GetPeerBypassNetworksCSV reads bypass networks from peer_bypass_networks table
// and returns them as comma-separated string for Agent compatibility
func GetPeerBypassNetworksCSV(ctx context.Context, db *sql.DB, peerID int) (string, error) {
	query := `
		SELECT network::text
		FROM peer_bypass_networks
		WHERE peer_id = $1 AND enabled = true
		ORDER BY priority DESC, network ASC
	`

	rows, err := db.QueryContext(ctx, query, peerID)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	var networks []string
	for rows.Next() {
		var network string
		if err := rows.Scan(&network); err != nil {
			logger.Error("Failed to scan bypass network for peer %d: %v", peerID, err)
			continue
		}
		networks = append(networks, network)
	}

	if err := rows.Err(); err != nil {
		return "", err
	}

	// Return comma-separated string
	return strings.Join(networks, ","), nil
}

// GetPeerBypassNetworksCSVWithFallback reads from table with fallback to CSV field
// This provides backwards compatibility during migration period
func GetPeerBypassNetworksCSVWithFallback(ctx context.Context, db *sql.DB, peerID int, csvFallback string) string {
	// Try to read from table first
	networksFromTable, err := GetPeerBypassNetworksCSV(ctx, db, peerID)
	if err != nil {
		logger.Warning("Failed to read bypass networks from table for peer %d: %v - using CSV fallback", peerID, err)
		return csvFallback
	}

	// If table has networks, use them
	if networksFromTable != "" {
		return networksFromTable
	}

	// Fallback to CSV field if table is empty (during migration period)
	if csvFallback != "" {
		logger.Warning("Peer %d still using deprecated server_networks CSV field - migration pending", peerID)
		return csvFallback
	}

	// No networks found in either source
	return ""
}
