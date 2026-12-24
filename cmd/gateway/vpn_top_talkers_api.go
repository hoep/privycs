package main

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// TopTalkerClient is a single ranked client by today's transferred bytes.
type TopTalkerClient struct {
	Name      string `json:"name"`
	Protocol  string `json:"protocol"`
	Interface string `json:"interface"`
	RxBytes   int64  `json:"rx_bytes"`
	TxBytes   int64  `json:"tx_bytes"`
}

// TopTalkerInterface aggregates today's client traffic per interface.
type TopTalkerInterface struct {
	Interface string `json:"interface"`
	Protocol  string `json:"protocol"`
	RxBytes   int64  `json:"rx_bytes"`
	TxBytes   int64  `json:"tx_bytes"`
	Clients   int    `json:"clients"`
}

// TopTalkersResponse is the unified "most active" payload for the VPN overview.
type TopTalkersResponse struct {
	Success    bool                 `json:"success"`
	Period     string               `json:"period"`
	Since      time.Time            `json:"since"`
	Clients    []TopTalkerClient    `json:"clients"`
	Interfaces []TopTalkerInterface `json:"interfaces"`
}

// topTalkersInternalLimit is how many rows we always compute and cache; the
// handler slices down to the caller's requested limit. One cache entry then
// serves every reasonable limit.
const topTalkersInternalLimit = 50

// Shared CTE: per-client today totals across all three protocols.
// "Today" is since local midnight (date_trunc in session TZ).
//
// WHY THE SOURCES DIFFER PER PROTOCOL -- measured, not assumed. Against the one
// definition that is correct by construction (the sum of positive counter
// increments, which is immune to counter resets), on a full day of data:
//
//	WireGuard   rollup 99.3% of truth   |  MAX-MIN 648%   -> use the rollup
//	OpenVPN     rollup 0% (zeroes out)  |  MAX-MIN 8300%  -> use raw increments
//	IPSec       rollup 538%             |  MAX-MIN 99%*   -> use raw increments
//	                                       (*only by luck: few resets that day)
//
// MAX - MIN over a cumulative counter is WRONG whenever the peer reconnects and
// the counter restarts: MIN becomes a value from AFTER the reset and MAX one from
// BEFORE it, so the difference reports the whole pre-reset history as "today". On
// this deployment 190 of 446 peer groups (42.6%) reset within a single day, and the
// endpoint over-reported WireGuard traffic by 6.5x fleet-wide. That is what this
// change fixes; expect WireGuard figures to drop accordingly.
//
// WireGuard reads peer_traffic_metrics_5min: the rollup already stores per-window
// DELTAS, so it needs no reset handling, it is verified accurate, and it is ~756
// rows/day/client instead of the raw table's millions -- the raw scan alone cost
// ~9s per cache miss. OpenVPN and IPSec keep their raw tables because their rollups
// are demonstrably broken (0% and 538%) -- a separate defect worth its own fix --
// but they are trivially small (1235 and 344 rows/day), so summing increments there
// is cheap. Their first sample of the day contributes 0, exactly as MIN did before.
//
// WireGuard names are resolved AFTER aggregation (a LATERAL join over ~hundreds of
// grouped rows). WireGuard exit/provider interfaces are excluded so the ranking
// reflects clients, not upstream exit tunnels (matches the Protocol Mix donut).
const topTalkersCTE = `
WITH wg_agg AS (
	SELECT ptm.peer_public_key, ptm.agent_id, ptm.interface_name AS iface,
	       SUM(ptm.rx_bytes) AS rx,
	       SUM(ptm.tx_bytes) AS tx
	FROM peer_traffic_metrics_5min ptm
	WHERE ptm.time >= date_trunc('day', now())
	GROUP BY ptm.peer_public_key, ptm.agent_id, ptm.interface_name
),
wg AS (
	SELECT COALESCE(wp.peer_name, wp_any.peer_name, a.peer_public_key) AS name,
	       CASE WHEN wi.obfuscation_enabled THEN 'amneziawg' ELSE 'wireguard' END AS protocol,
	       a.iface, a.rx, a.tx
	FROM wg_agg a
	LEFT JOIN wireguard_interfaces wi
	       ON wi.interface_name = a.iface AND wi.agent_id = a.agent_id
	LEFT JOIN wireguard_peers wp
	       ON wp.public_key = a.peer_public_key AND wp.interface_id = wi.id
	LEFT JOIN LATERAL (
		SELECT wpx.peer_name FROM wireguard_peers wpx
		WHERE wpx.public_key = a.peer_public_key AND wpx.peer_name <> '' LIMIT 1
	) wp_any ON true
	WHERE COALESCE(wi.interface_role, '') NOT IN ('overlay_providers', 'overlay')
	  -- Exclude VPN exit points (upstream provider hops). A vpn_exit peer's
	  -- traffic lands in peer_traffic_metrics under interface_name = the exit's
	  -- own name (e.g. AT-VIE-MV-101), with no matching wireguard_interfaces row.
	  -- We match on interface_name (not public_key): the same key can also serve
	  -- a legitimate site-to-site peer on a real interface like wg0, which must
	  -- stay. Excluding by interface_name drops only the exit-namespace rows.
	  AND NOT EXISTS (
		SELECT 1 FROM wireguard_peers wpe
		WHERE wpe.peer_name = a.iface AND wpe.peer_type = 'vpn_exit'
	  )
),
ovpn_d AS (
	-- Positive increments only: a drop means the client reconnected and its
	-- counter restarted, so that step contributes nothing rather than a negative
	-- (and the pre-reset total is never mistaken for today's transfer).
	SELECT common_name, interface_name,
	       GREATEST(bytes_received - LAG(bytes_received) OVER w, 0) AS drx,
	       GREATEST(bytes_sent     - LAG(bytes_sent)     OVER w, 0) AS dtx
	FROM openvpn_traffic_timeseries
	WHERE time >= date_trunc('day', now())
	WINDOW w AS (PARTITION BY common_name, interface_name ORDER BY time)
),
ovpn AS (
	SELECT common_name AS name, 'openvpn' AS protocol, interface_name AS iface,
	       COALESCE(SUM(drx), 0) AS rx, COALESCE(SUM(dtx), 0) AS tx
	FROM ovpn_d
	GROUP BY 1, 2, 3
),
ips AS (
	-- Shielded IPSec clients report traffic under a synthetic swanctl child-SA
	-- name (e.g. "ipsShield1-bypass-O-Privycs-CN-foo-shielded") with remote_id
	-- carrying the cert subject. Resolve the friendly connection_name by matching
	-- the cert CN to ipsec_connections, and strip the SA suffix off the interface
	-- so the ranking shows the real client + shield interface, not the SA key.
	-- Positive increments only, for the same reset reason as OpenVPN above. The
	-- window partitions by the RAW child-SA name, before the '-bypass-' suffix is
	-- stripped, so two SAs of one shield interface never share a counter series.
	SELECT COALESCE(ic.connection_name, itt.connection_name) AS name, 'ipsec' AS protocol,
	       split_part(itt.interface_name, '-bypass-', 1) AS iface,
	       COALESCE(SUM(itt.drx), 0) AS rx,
	       COALESCE(SUM(itt.dtx), 0) AS tx
	FROM (
		SELECT connection_name, interface_name, remote_id,
		       GREATEST(bytes_in  - LAG(bytes_in)  OVER w, 0) AS drx,
		       GREATEST(bytes_out - LAG(bytes_out) OVER w, 0) AS dtx
		FROM ipsec_traffic_timeseries
		WHERE time >= date_trunc('day', now())
		WINDOW w AS (PARTITION BY connection_name, interface_name ORDER BY time)
	) itt
	LEFT JOIN (
		SELECT lower(split_part(remote_id, '@', 1)) AS cn_key, MIN(connection_name) AS connection_name
		FROM ipsec_connections
		WHERE remote_id IS NOT NULL AND remote_id <> ''
		GROUP BY 1
	) ic ON ic.cn_key = lower(COALESCE(substring(itt.remote_id from 'CN=([^,]+)'), split_part(itt.remote_id, '@', 1)))
	GROUP BY 1, 2, 3
),
allc AS (SELECT * FROM wg UNION ALL SELECT * FROM ovpn UNION ALL SELECT * FROM ips)
`

const topTalkersClientsQuery = topTalkersCTE + `
SELECT name, protocol, iface, rx, tx
FROM allc
WHERE (rx + tx) > 0
ORDER BY (rx + tx) DESC
LIMIT $1`

const topTalkersInterfacesQuery = topTalkersCTE + `
SELECT iface, MAX(protocol) AS protocol, SUM(rx) AS rx, SUM(tx) AS tx, COUNT(*) AS clients
FROM allc
WHERE (rx + tx) > 0
GROUP BY iface
ORDER BY (SUM(rx) + SUM(tx)) DESC
LIMIT $1`

// topTalkersCache holds the most recent computation. The underlying query scans
// ~millions of raw rows (~2s), so a short TTL keeps the endpoint well under the
// P95 budget for the common case while the data only shifts slowly.
type topTalkersCacheT struct {
	mu         sync.Mutex
	computedAt time.Time
	clients    []TopTalkerClient
	interfaces []TopTalkerInterface
}

const topTalkersTTL = 60 * time.Second

var topTalkersCache topTalkersCacheT

// HandleGetVPNTopTalkers returns today's most active clients and interfaces
// across WireGuard, AmneziaWG, OpenVPN and IPSec.
//
// GET /api/v1/vpn/top-talkers?limit=7
func (g *Gateway) HandleGetVPNTopTalkers(w http.ResponseWriter, r *http.Request) {
	limit := 7
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= topTalkersInternalLimit {
			limit = n
		}
	}

	clients, interfaces, err := g.getTopTalkersCached(r.Context())
	if err != nil {
		logger.Error("[TOP-TALKERS] query failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load most active data", err)
		return
	}

	respondWithJSON(w, http.StatusOK, TopTalkersResponse{
		Success:    true,
		Period:     "today",
		Since:      todayStart(),
		Clients:    sliceClients(clients, limit),
		Interfaces: sliceInterfaces(interfaces, limit),
	})
}

// getTopTalkersCached returns the cached top-50 lists, recomputing when stale.
func (g *Gateway) getTopTalkersCached(ctx context.Context) ([]TopTalkerClient, []TopTalkerInterface, error) {
	topTalkersCache.mu.Lock()
	defer topTalkersCache.mu.Unlock()

	if !topTalkersCache.computedAt.IsZero() && time.Since(topTalkersCache.computedAt) < topTalkersTTL {
		return topTalkersCache.clients, topTalkersCache.interfaces, nil
	}

	qctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	clients, err := queryTopTalkerClients(qctx, db, topTalkersInternalLimit)
	if err != nil {
		return nil, nil, err
	}
	interfaces, err := queryTopTalkerInterfaces(qctx, db, topTalkersInternalLimit)
	if err != nil {
		return nil, nil, err
	}

	topTalkersCache.clients = clients
	topTalkersCache.interfaces = interfaces
	topTalkersCache.computedAt = time.Now()
	return clients, interfaces, nil
}

func sliceClients(in []TopTalkerClient, limit int) []TopTalkerClient {
	if limit > len(in) {
		limit = len(in)
	}
	return in[:limit]
}

func sliceInterfaces(in []TopTalkerInterface, limit int) []TopTalkerInterface {
	if limit > len(in) {
		limit = len(in)
	}
	return in[:limit]
}

// todayStart returns local midnight, mirroring the SQL date_trunc('day', now()).
func todayStart() time.Time {
	n := time.Now()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, n.Location())
}

func queryTopTalkerClients(ctx context.Context, db *sql.DB, limit int) ([]TopTalkerClient, error) {
	rows, err := db.QueryContext(ctx, topTalkersClientsQuery, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]TopTalkerClient, 0, limit)
	for rows.Next() {
		var c TopTalkerClient
		if err := rows.Scan(&c.Name, &c.Protocol, &c.Interface, &c.RxBytes, &c.TxBytes); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func queryTopTalkerInterfaces(ctx context.Context, db *sql.DB, limit int) ([]TopTalkerInterface, error) {
	rows, err := db.QueryContext(ctx, topTalkersInterfacesQuery, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]TopTalkerInterface, 0, limit)
	for rows.Next() {
		var i TopTalkerInterface
		if err := rows.Scan(&i.Interface, &i.Protocol, &i.RxBytes, &i.TxBytes, &i.Clients); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}
