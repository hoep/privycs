package main

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// Live funnel API (admin, read only) behind the two dashboard cards:
//
//	GET /api/v1/live/traffic-funnel                 current throughput
//	GET /api/v1/live/attack-funnel?alert=&ban=&decision=   alerts and bans since the cursor

const liveQueryTimeout = 5 * time.Second

// LiveFunnelAPI serves the live funnel endpoints.
type LiveFunnelAPI struct {
	db    func() *sql.DB
	ipsec *liveCounterTracker
}

// NewLiveFunnelAPI creates the handler set.
func NewLiveFunnelAPI(db func() *sql.DB) *LiveFunnelAPI {
	return &LiveFunnelAPI{db: db, ipsec: newLiveCounterTracker()}
}

// RegisterLiveFunnelRoutes registers the endpoints (admin, rate limited).
func (api *LiveFunnelAPI) RegisterLiveFunnelRoutes(router *mux.Router, am *AuthMiddleware) {
	chain := func(h http.HandlerFunc) http.HandlerFunc {
		return am.CORSMiddleware(am.SecurityHeadersMiddleware(am.RateLimitMiddleware(am.RequireAdmin(h))))
	}
	router.HandleFunc("/api/v1/live/traffic-funnel", chain(api.HandleTrafficFunnel)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/live/attack-funnel", chain(api.HandleAttackFunnel)).Methods("GET", "OPTIONS")
}

// HandleTrafficFunnel returns the current throughput by client, ingress,
// agent, exit country and site-to-site peer, plus 15 minutes of history.
func (api *LiveFunnelAPI) HandleTrafficFunnel(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), liveQueryTimeout)
	defer cancel()
	resp, err := api.liveTraffic(ctx, time.Now())
	if err != nil {
		logger.Warning("[LiveFunnel] traffic: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to load live traffic", nil)
		return
	}
	writeCatalogJSON(w, resp)
}

func (api *LiveFunnelAPI) liveTraffic(ctx context.Context, now time.Time) (LiveTrafficResponse, error) {
	db := api.db()
	meta, err := loadLivePeerMeta(ctx, db)
	if err != nil {
		return LiveTrafficResponse{}, err
	}
	raw, err := loadLiveSamples(ctx, db, liveRawSamplesSQL, now.Add(-liveRateWindow))
	if err != nil {
		return LiveTrafficResponse{}, err
	}
	links, err := loadLiveShieldLinks(ctx, db)
	if err != nil {
		return LiveTrafficResponse{}, err
	}
	ovpn, err := loadLiveSamples(ctx, db, liveOpenVPNSamplesSQL, now.Add(-liveOpenVPNWindow))
	if err != nil {
		return LiveTrafficResponse{}, err
	}
	ovpnLinks, err := loadLiveOpenVPNExitLinks(ctx, db)
	if err != nil {
		return LiveTrafficResponse{}, err
	}
	ipsec, err := api.liveIPSecClients(ctx, db)
	if err != nil {
		return LiveTrafficResponse{}, err
	}
	minutes, err := loadLiveSamples(ctx, db, liveMinuteSamplesSQL, now.Add(-(liveSeriesMinutes+1)*time.Minute))
	if err != nil {
		return LiveTrafficResponse{}, err
	}
	series, err := api.liveSeries(ctx, db, now, minutes, meta, links, ovpnLinks)
	if err != nil {
		return LiveTrafficResponse{}, err
	}
	if len(series) > liveSeriesMinutes {
		series = series[len(series)-liveSeriesMinutes:]
	}
	return buildLiveTraffic(liveTrafficInput{
		Meta: meta, Rates: liveRate(raw), Links: links,
		Extra:  append(liveOpenVPNClients(ovpn, ovpnLinks), ipsec...),
		Series: series, Generate: now,
	}), nil
}

// liveSeries builds the 15-minute history: WireGuard from the per-minute
// rollup, plus OpenVPN and IPSec clients routed through an exit.
func (api *LiveFunnelAPI) liveSeries(ctx context.Context, db *sql.DB, now time.Time, minutes []liveSample,
	meta map[liveSeriesKey]livePeerMeta, links map[int64]liveShieldLink, ovpnLinks map[liveSeriesKey]liveShieldLink) ([]LiveTrafficPoint, error) {
	since := now.Add(-(liveSeriesMinutes + 1) * time.Minute)
	series := liveSeriesPoints(minutes, meta, links)
	ovpn, err := loadLiveSamples(ctx, db, liveOpenVPNSamplesSQL, since)
	if err != nil {
		return nil, err
	}
	series = addLiveExtraSeries(series, ovpn, ovpnLinks)
	ipsecLinks, err := loadLiveIPSecExitLinks(ctx, db)
	if err != nil {
		return nil, err
	}
	ipsec, err := loadLiveSamples(ctx, db, liveIPSecSamplesSQL, since)
	if err != nil {
		return nil, err
	}
	return addLiveExtraSeries(series, ipsec, ipsecLinks), nil
}

// liveIPSecClients reads connected IPSec connections. Only the latest counter
// is stored per connection, so the rate comes from the previous poll.
func (api *LiveFunnelAPI) liveIPSecClients(ctx context.Context, db *sql.DB) ([]LiveTrafficClient, error) {
	// The exit comes from the connection's routing rule (updated whenever the
	// gateway selects an exit for it), only on interfaces bound to a provider.
	rows, err := db.QueryContext(ctx, `SELECT c.id, i.agent_id, i.interface_name, COALESCE(c.connection_name,''),
		COALESCE(c.bytes_in,0) + COALESCE(c.bytes_out,0), c.updated_at,
		COALESCE(p.peer_name,''), COALESCE(NULLIF(p.provider_country_code,''), p.country_code, '')
		FROM ipsec_connections c JOIN ipsec_interfaces i ON i.id = c.interface_id
		LEFT JOIN peer_routing_rules r ON r.ipsec_connection_id = c.id AND r.client_protocol = 'ipsec'
		     AND r.enabled AND i.overlay_provider_interface_id IS NOT NULL
		LEFT JOIN wireguard_peers p ON p.id = r.routing_provider_peer_id
		WHERE c.is_connected AND c.updated_at IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LiveTrafficClient
	for rows.Next() {
		var id int64
		var c LiveTrafficClient
		var bytes int64
		var at time.Time
		if err := rows.Scan(&id, &c.Agent, &c.Interface, &c.Name, &bytes, &at, &c.Exit, &c.ExitCC); err != nil {
			return nil, err
		}
		c.ExitCC = strings.ToUpper(c.ExitCC)
		c.ExitLinked = c.Exit != ""
		c.Protocol = liveProtoIPSec
		c.Mbps = round3(api.ipsec.rate(id, bytes, at))
		out = append(out, c)
	}
	return out, rows.Err()
}

// liveCounterTracker remembers the previous counter per id to derive a rate.
type liveCounterTracker struct {
	mu   sync.Mutex
	prev map[int64]liveCounter
	last map[int64]float64
}

type liveCounter struct {
	bytes int64
	at    time.Time
}

func newLiveCounterTracker() *liveCounterTracker {
	return &liveCounterTracker{prev: map[int64]liveCounter{}, last: map[int64]float64{}}
}

// rate returns Mbit/s between the stored and the given reading. While the
// counter's timestamp is unchanged the last computed rate is kept.
func (t *liveCounterTracker) rate(id, bytes int64, at time.Time) float64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	p, ok := t.prev[id]
	if ok && at.Equal(p.at) {
		return t.last[id]
	}
	t.prev[id] = liveCounter{bytes: bytes, at: at}
	r := 0.0
	if dt := at.Sub(p.at).Seconds(); ok && dt > 0 && bytes >= p.bytes {
		r = float64(bytes-p.bytes) * 8 / dt / 1e6
	}
	t.last[id] = r
	return r
}

// HandleAttackFunnel returns alerts and bans newer than the cursor and the
// statistics of the last hour.
func (api *LiveFunnelAPI) HandleAttackFunnel(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), liveQueryTimeout)
	defer cancel()
	q := r.URL.Query()
	cur := LiveAttackCursor{Alert: liveCursorParam(q.Get("alert")), Ban: liveCursorParam(q.Get("ban")),
		Decision: liveCursorParam(q.Get("decision"))}
	resp, err := api.liveAttacks(ctx, cur, time.Now())
	if err != nil {
		logger.Warning("[LiveFunnel] attacks: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to load live attacks", nil)
		return
	}
	writeCatalogJSON(w, resp)
}

func liveCursorParam(v string) int64 {
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func (api *LiveFunnelAPI) liveAttacks(ctx context.Context, cur LiveAttackCursor, now time.Time) (LiveAttackResponse, error) {
	db := api.db()
	resp := LiveAttackResponse{GeneratedAt: now, Cursor: cur, Events: []LiveAttackEvent{}, Bans: []LiveAttackBan{}}
	maxIDs, err := loadLiveMaxIDs(ctx, db)
	if err != nil {
		return resp, err
	}
	if resp.Events, err = loadLiveAttackEvents(ctx, db, cur.Alert, now); err != nil {
		return resp, err
	}
	bans, err := loadLiveBans(ctx, db, liveBansAfterSQL, liveBansLatestSQL, "suricata", cur.Ban)
	if err != nil {
		return resp, err
	}
	decisions, err := loadLiveBans(ctx, db, liveDecisionsAfterSQL, liveDecisionsLatestSQL, "crowdsec", cur.Decision)
	if err != nil {
		return resp, err
	}
	if resp.Events == nil {
		resp.Events = []LiveAttackEvent{}
	}
	resp.Bans = append(append([]LiveAttackBan{}, bans...), decisions...)
	if resp.Stats, err = loadLiveAttackStats(ctx, db); err != nil {
		return resp, err
	}
	resp.Cursor = advanceLiveCursor(cur, maxIDs, resp.Events, bans, decisions)
	return resp, nil
}

// advanceLiveCursor moves each cursor to the newest id delivered. Alerts are
// held back until settled, so the alert cursor never jumps ahead of what was
// delivered (it only starts at the newest id when a first call found none).
// Ban cursors jump to the table's newest id unless a batch was cut at its
// limit, then they stop there so the rest follows on the next call.
func advanceLiveCursor(cur, maxIDs LiveAttackCursor, events []LiveAttackEvent, bans, decisions []LiveAttackBan) LiveAttackCursor {
	next := LiveAttackCursor{Alert: cur.Alert, Ban: maxIDs.Ban, Decision: maxIDs.Decision}
	if cur.Alert == 0 && len(events) == 0 {
		next.Alert = maxIDs.Alert
	}
	// rows inserted between reading the max ids and the batches
	if n := len(events); n > 0 && events[n-1].ID > next.Alert {
		next.Alert = events[n-1].ID
	}
	if n := len(bans); n > 0 && bans[n-1].ID > next.Ban {
		next.Ban = bans[n-1].ID
	}
	if n := len(decisions); n > 0 && decisions[n-1].ID > next.Decision {
		next.Decision = decisions[n-1].ID
	}
	if cur.Ban > 0 && len(bans) >= liveAttackMaxBans {
		next.Ban = bans[len(bans)-1].ID
	}
	if cur.Decision > 0 && len(decisions) >= liveAttackMaxBans {
		next.Decision = decisions[len(decisions)-1].ID
	}
	return next
}
