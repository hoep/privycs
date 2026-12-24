package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// The traffic rollups of all VPN protocols, read as one table. A peer is
// identified by protocol, site, interface and key: a key alone is not unique
// (twins share it).

// vpnRollups selects the rollup tables of a tier: 1min, 5min, hourly or daily.
// IPSec clients are known by their certificate name or identity; a shielded
// client reports under "<interface>-bypass-<certificate>".
func vpnRollups(tier string) string {
	return `(
		SELECT 'wireguard' AS protocol, time, agent_id, interface_name, peer_public_key AS peer, rx_bytes, tx_bytes, is_connected,
			last_handshake, COALESCE(HOST(connected_ip), '') AS address, NULL::text AS endpoint,
			NULL::float AS latency_ms, NULL::float AS packet_loss
		FROM peer_traffic_metrics_` + tier + `
		UNION ALL
		SELECT 'openvpn', time, agent_id, interface_name, common_name, rx_bytes, tx_bytes, is_connected,
			NULL, COALESCE(HOST(virtual_address), ''), real_address, latency_ms_avg, packet_loss_percent_avg
		FROM openvpn_traffic_metrics_` + tier + `
		UNION ALL
		SELECT 'ipsec', time, agent_id, split_part(interface_name, '-bypass-', 1), ` + ipsecPeerKey("remote_id", "connection_name") + `,
			rx_bytes, tx_bytes, is_connected, NULL, COALESCE(virtual_ip, ''), remote_address, latency_ms_avg, packet_loss_percent_avg
		FROM ipsec_traffic_metrics_` + tier + `
	)`
}

// ipsecPeerKey reduces "client@domain" and "O=x, CN=client" to the client.
func ipsecPeerKey(identity, fallback string) string {
	return "lower(COALESCE(substring(" + identity + " from 'CN=([^,]+)'), NULLIF(split_part(" + identity + ", '@', 1), ''), " + fallback + "))"
}

// ipsecPeerIDOffset separates the ids of IPSec clients from those of OpenVPN
// clients; both are negative because WireGuard peers use the positive ones.
const ipsecPeerIDOffset = 100000

// vpnPeerDirectory lists the configured peers of all protocols.
var vpnPeerDirectory = `(
		SELECT 'wireguard' AS protocol, p.id::bigint AS id, COALESCE(NULLIF(p.peer_name, ''), 'Unnamed Peer') AS name,
			i.agent_id, i.interface_name, p.public_key AS peer, COALESCE(p.peer_type, 'other') AS peer_type,
			COALESCE(p.endpoint, '') AS endpoint, COALESCE(p.is_connected, FALSE) AS is_connected,
			COALESCE(p.rx_bytes, 0) AS rx_bytes, COALESCE(p.tx_bytes, 0) AS tx_bytes, p.last_handshake AS last_seen
		FROM wireguard_peers p JOIN wireguard_interfaces i ON i.id = p.interface_id
		UNION ALL
		SELECT 'openvpn', -c.id::bigint, COALESCE(NULLIF(c.client_name, ''), 'Unnamed Client'),
			i.agent_id, i.interface_name, c.certificate_cn, 'openvpn_client',
			COALESCE(c.real_address, ''), COALESCE(c.is_connected, FALSE),
			COALESCE(c.bytes_received, 0), COALESCE(c.bytes_sent, 0), c.connected_since
		FROM openvpn_clients c JOIN openvpn_interfaces i ON i.id = c.interface_id WHERE c.certificate_revoked = FALSE
		UNION ALL
		SELECT 'ipsec', -(c.id::bigint + ` + strconv.Itoa(ipsecPeerIDOffset) + `), COALESCE(NULLIF(c.connection_name, ''), 'Unnamed Connection'),
			i.agent_id, i.interface_name, ` + ipsecPeerKey("c.remote_id", "c.connection_name") + `, 'ipsec_client',
			COALESCE(c.remote_address, ''), COALESCE(c.is_connected, FALSE),
			COALESCE(c.bytes_in, 0), COALESCE(c.bytes_out, 0), c.connected_since
		FROM ipsec_connections c JOIN ipsec_interfaces i ON i.id = c.interface_id
	)`

// VPNPeerFilter narrows the peer analytics. PeerID 0 means all peers.
type VPNPeerFilter struct {
	Tier          string
	Since         time.Time
	PeerID        int
	AgentID       string
	InterfaceName string
}

// where returns the condition for an alias with the columns of vpnRollups and
// its arguments, starting with $1.
func (f VPNPeerFilter) where() (string, []interface{}) {
	conditions, args := []string{"v.time >= $1"}, []interface{}{f.Since}
	add := func(condition string, value interface{}) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}
	if f.PeerID != 0 {
		add("(v.protocol, v.agent_id, v.interface_name, v.peer) = (SELECT protocol, agent_id, interface_name, peer FROM "+vpnPeerDirectory+" d WHERE d.id = $%d)", f.PeerID)
	}
	if f.AgentID != "" {
		add("v.agent_id = $%d", f.AgentID)
	}
	if f.InterfaceName != "" {
		add("v.interface_name = $%d", f.InterfaceName)
	}
	return strings.Join(conditions, " AND "), args
}

// VPNPeerTotals are the totals of the selected peers. Stability is the share of
// time in which they were connected, in percent.
type VPNPeerTotals struct {
	RxBytes, TxBytes   int64
	Connected          int
	HandshakeAge       float64
	ConnectedTimeShare float64
}

// GetPeerTotals sums the traffic of the selected peers.
func (r *VPNAnalyticsRepository) GetPeerTotals(ctx context.Context, f VPNPeerFilter) (*VPNPeerTotals, error) {
	where, args := f.where()
	// #nosec G202 -- the tier is a fixed literal, every value is an argument
	query := `WITH selected AS (SELECT * FROM ` + vpnRollups(f.Tier) + ` v WHERE ` + where + `),
		peers AS (
			SELECT SUM(rx_bytes) AS rx, SUM(tx_bytes) AS tx, MAX(last_handshake) AS last_handshake,
				(array_agg(is_connected ORDER BY time DESC))[1] AS is_connected
			FROM selected GROUP BY protocol, agent_id, interface_name, peer)
		SELECT COALESCE(SUM(rx), 0)::bigint, COALESCE(SUM(tx), 0)::bigint, COUNT(*) FILTER (WHERE is_connected),
			COALESCE(AVG(EXTRACT(EPOCH FROM NOW() - last_handshake)) FILTER (WHERE is_connected), 0)::float,
			COALESCE((SELECT AVG(CASE WHEN is_connected THEN 100.0 ELSE 0 END) FROM selected), 0)::float
		FROM peers`
	var t VPNPeerTotals
	err := r.getDB().QueryRowContext(ctx, query, args...).Scan(&t.RxBytes, &t.TxBytes, &t.Connected, &t.HandshakeAge, &t.ConnectedTimeShare)
	if err != nil {
		return nil, fmt.Errorf("failed to sum the peer traffic: %w", err)
	}
	return &t, nil
}

// VPNTrafficBucket is the traffic of one period.
type VPNTrafficBucket struct {
	Time             time.Time
	RxBytes, TxBytes int64
}

// ListPeerTraffic returns the traffic of the selected peers per period.
func (r *VPNAnalyticsRepository) ListPeerTraffic(ctx context.Context, f VPNPeerFilter) ([]VPNTrafficBucket, error) {
	where, args := f.where()
	// #nosec G202 -- the tier is a fixed literal, every value is an argument
	rows, err := r.getDB().QueryContext(ctx, `SELECT time, SUM(rx_bytes)::bigint, SUM(tx_bytes)::bigint FROM `+vpnRollups(f.Tier)+` v
		WHERE `+where+` GROUP BY time ORDER BY time`, args...)
	buckets := []VPNTrafficBucket{}
	err = eachRow(rows, err, func(scan func(...interface{}) error) error {
		var b VPNTrafficBucket
		err := scan(&b.Time, &b.RxBytes, &b.TxBytes)
		buckets = append(buckets, b)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query the peer traffic: %w", err)
	}
	return buckets, nil
}

// VPNPeerState is a configured peer with its current state.
type VPNPeerState struct {
	ID                           int
	Name, InterfaceName, AgentID string
	Connected                    bool
	RxBytes, TxBytes             int64
	LastSeen                     *time.Time
}

// ListPeerStates lists the configured peers of all protocols.
func (r *VPNAnalyticsRepository) ListPeerStates(ctx context.Context, f VPNPeerFilter) ([]VPNPeerState, error) {
	rows, err := r.getDB().QueryContext(ctx, `SELECT id, name, interface_name, agent_id, is_connected, rx_bytes, tx_bytes, last_seen
		FROM `+vpnPeerDirectory+` d
		WHERE ($1 = 0 OR id = $1) AND ($2 = '' OR agent_id = $2) AND ($3 = '' OR interface_name = $3)
		ORDER BY name`, f.PeerID, f.AgentID, f.InterfaceName)
	peers := []VPNPeerState{}
	err = eachRow(rows, err, func(scan func(...interface{}) error) error {
		var p VPNPeerState
		err := scan(&p.ID, &p.Name, &p.InterfaceName, &p.AgentID, &p.Connected, &p.RxBytes, &p.TxBytes, &p.LastSeen)
		peers = append(peers, p)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list the peers: %w", err)
	}
	return peers, nil
}

// VPNPeerConnection says whether a peer was connected in a period.
type VPNPeerConnection struct {
	Time      time.Time
	PeerID    int
	Name      string
	Connected bool
}

// ListPeerConnections returns the connection history of the selected peers.
func (r *VPNAnalyticsRepository) ListPeerConnections(ctx context.Context, f VPNPeerFilter) ([]VPNPeerConnection, error) {
	where, args := f.where()
	// #nosec G202 -- the tier is a fixed literal, every value is an argument
	rows, err := r.getDB().QueryContext(ctx, `SELECT v.time, d.id, d.name, COALESCE(v.is_connected, FALSE) FROM `+vpnRollups(f.Tier)+` v
		JOIN `+vpnPeerDirectory+` d USING (protocol, agent_id, interface_name, peer)
		WHERE `+where+` ORDER BY v.time, d.id`, args...)
	history := []VPNPeerConnection{}
	err = eachRow(rows, err, func(scan func(...interface{}) error) error {
		var c VPNPeerConnection
		err := scan(&c.Time, &c.PeerID, &c.Name, &c.Connected)
		history = append(history, c)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query the connection history: %w", err)
	}
	return history, nil
}

// eachRow calls read for every row and reports the first error, also the one
// that ended the rows early.
func eachRow(rows *sql.Rows, err error, read func(scan func(...interface{}) error) error) error {
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := read(rows.Scan); err != nil {
			return err
		}
	}
	return rows.Err()
}
