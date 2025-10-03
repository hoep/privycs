package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

// HandleGetPeers returns all peers with their interface information
func (g *Gateway) HandleGetPeers(w http.ResponseWriter, r *http.Request) {
	if g.dbManager == nil {
		http.Error(w, "Database not available", http.StatusInternalServerError)
		return
	}

	db := g.dbManager.GetDB()
	if db == nil {
		http.Error(w, "Database connection not available", http.StatusInternalServerError)
		return
	}

	// Query all peers with interface details and connection status
	query := `
		SELECT
			p.id,
			p.peer_name,
			p.public_key,
			p.allowed_ips,
			p.endpoint,
			p.persistent_keepalive,
			p.preshared_key_encrypted,
			p.created_at,
			p.updated_at,
			i.id as interface_id,
			i.interface_name,
			i.agent_id,
			i.status as interface_status,
			COALESCE(tm.is_connected, false) as is_connected,
			tm.last_handshake,
			COALESCE(tm.rx_bytes, 0) as transfer_rx,
			COALESCE(tm.tx_bytes, 0) as transfer_tx
		FROM wireguard_peers p
		INNER JOIN wireguard_interfaces i ON p.interface_id = i.id
		LEFT JOIN LATERAL (
			SELECT
				is_connected,
				last_handshake,
				rx_bytes,
				tx_bytes
			FROM peer_traffic_metrics ptm
			WHERE ptm.agent_id = i.agent_id
			  AND ptm.interface_name = i.interface_name
			  AND ptm.peer_public_key = p.public_key
			ORDER BY ptm.timestamp DESC
			LIMIT 1
		) tm ON true
		ORDER BY i.interface_name, p.id
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Failed to query peers: %v", err)
		http.Error(w, "Failed to query peers", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var peers []map[string]interface{}
	for rows.Next() {
		var (
			id, interfaceID                                           int
			peerName, publicKey, endpoint, agentID, interfaceName, interfaceStatus string
			allowedIPsRaw                                             string
			persistentKeepalive                                       int
			presharedKeyEncrypted                                     string
			createdAt, updatedAt, lastHandshakeTime                   interface{}
			isConnected                                               bool
			transferRx, transferTx                                    int64
		)

		err := rows.Scan(
			&id,
			&peerName,
			&publicKey,
			&allowedIPsRaw,
			&endpoint,
			&persistentKeepalive,
			&presharedKeyEncrypted,
			&createdAt,
			&updatedAt,
			&interfaceID,
			&interfaceName,
			&agentID,
			&interfaceStatus,
			&isConnected,
			&lastHandshakeTime,
			&transferRx,
			&transferTx,
		)
		if err != nil {
			log.Printf("Failed to scan peer row: %v", err)
			continue
		}

		// Parse allowed IPs - handle both JSON array and comma-separated string
		var allowedIPsList []string

		// Try JSON first
		if err := json.Unmarshal([]byte(allowedIPsRaw), &allowedIPsList); err != nil {
			// Fallback to comma-separated string
			if allowedIPsRaw != "" {
				allowedIPsList = strings.Split(allowedIPsRaw, ",")
				// Trim whitespace from each IP
				for i, ip := range allowedIPsList {
					allowedIPsList[i] = strings.TrimSpace(ip)
				}
			} else {
				allowedIPsList = []string{}
			}
		}

		peer := map[string]interface{}{
			"id":                   id,
			"peer_name":            peerName,
			"public_key":           publicKey,
			"allowed_ips":          allowedIPsList,
			"endpoint":             endpoint,
			"persistent_keepalive": persistentKeepalive,
			"created_at":           createdAt,
			"updated_at":           updatedAt,
			"interface_id":         interfaceID,
			"interface_name":       interfaceName,
			"agent_id":             agentID,
			"interface_status":     interfaceStatus,
			"is_connected":         isConnected,
			"last_handshake_time":  lastHandshakeTime,
			"transfer_rx":          transferRx,
			"transfer_tx":          transferTx,
		}

		peers = append(peers, peer)
	}

	if peers == nil {
		peers = []map[string]interface{}{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(peers)
}
