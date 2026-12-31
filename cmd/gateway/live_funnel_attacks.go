package main

import (
	"context"
	"database/sql"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Live attack funnel: Suricata alerts and the bans that followed (Suricata
// auto-bans and CrowdSec's own decisions). The browser polls with cursors and
// receives only what is new since its last call, plus the hour's statistics.
// Read only.

const (
	liveAttackFirstWindow = time.Minute // events on the first call
	liveAttackStatsWindow = time.Hour
	liveAttackMaxEvents   = 400
	liveAttackMaxBans     = 50
	liveAttackFirstBans   = 10
	liveAttackTopN        = 8
	liveAttackSettleSQL   = "3 seconds" // see loadLiveAttackEvents
)

// LiveAttackEvent is one Suricata alert.
type LiveAttackEvent struct {
	ID          int64     `json:"id"`
	At          time.Time `json:"t"`
	Category    string    `json:"category"`
	Severity    string    `json:"severity"`
	Agent       string    `json:"agent"`
	Port        int       `json:"port"`
	Banned      bool      `json:"banned"`
	Whitelisted bool      `json:"whitelisted"`
	Signature   string    `json:"signature"`
	Source      string    `json:"source"`
}

// LiveAttackBan is one ban (Suricata auto-ban or CrowdSec decision).
type LiveAttackBan struct {
	ID       int64     `json:"id"`
	At       time.Time `json:"t"`
	IP       string    `json:"ip"`
	Agent    string    `json:"agent"`
	Reason   string    `json:"reason"`
	Duration string    `json:"duration"`
	Origin   string    `json:"origin"`
}

// LiveCount is a label with a count.
type LiveCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// LiveAttackPoint is one minute of the sparkline.
type LiveAttackPoint struct {
	At    time.Time `json:"t"`
	Count int       `json:"count"`
}

// LiveAttackStats covers the last hour.
type LiveAttackStats struct {
	Alerts      int               `json:"alerts"`
	Sources     int               `json:"sources"`
	Bans        int               `json:"bans"`
	Critical    int               `json:"critical"`
	Whitelisted int               `json:"whitelisted"`
	PerMinute   []LiveAttackPoint `json:"per_minute"`
	Categories  []LiveCount       `json:"categories"`
	Agents      []LiveCount       `json:"agents"`
	Signatures  []LiveCount       `json:"signatures"`
	Ports       []LiveCount       `json:"ports"`
	TopSources  []LiveCount       `json:"top_sources"`
}

// LiveAttackCursor marks what the browser has already received.
type LiveAttackCursor struct {
	Alert    int64 `json:"alert"`
	Ban      int64 `json:"ban"`
	Decision int64 `json:"decision"`
}

// LiveAttackResponse is the payload of GET /api/v1/live/attack-funnel.
type LiveAttackResponse struct {
	GeneratedAt time.Time         `json:"generated_at"`
	Cursor      LiveAttackCursor  `json:"cursor"`
	Events      []LiveAttackEvent `json:"events"`
	Bans        []LiveAttackBan   `json:"bans"`
	Stats       LiveAttackStats   `json:"stats"`
}

func shortAgentName(id string) string {
	for _, p := range []string{"agent-privycs-", "agent-wireguard-", "agent-"} {
		if strings.HasPrefix(id, p) {
			return strings.TrimPrefix(id, p)
		}
	}
	return id
}

const liveAlertCols = `id, "timestamp", COALESCE(threat_category_name, category, ''), COALESCE(threat_severity, severity, ''),
	agent_id, COALESCE(dest_port, 0), COALESCE(auto_ban_triggered, false), COALESCE(whitelisted_source, false),
	COALESCE(signature, ''), COALESCE(host(src_ip), '')`

// loadLiveAttackEvents returns alerts after the cursor (first call: the last
// minute). Ordered by id; at most liveAttackMaxEvents.
func loadLiveAttackEvents(ctx context.Context, db *sql.DB, after int64, now time.Time) ([]LiveAttackEvent, error) {
	since := now.Add(-liveAttackFirstWindow)
	if after > 0 {
		since = now.Add(-liveAttackStatsWindow)
	}
	// Only alerts stored at least liveAttackSettle ago: the auto-ban service
	// sets auto_ban_triggered shortly AFTER the insert, so a fresher row would
	// still look like a plain alert.
	rows, err := db.QueryContext(ctx, `SELECT `+liveAlertCols+` FROM suricata_alerts
		WHERE id > $1 AND "timestamp" > $2
		  AND id <= (SELECT COALESCE(MAX(id), 0) FROM suricata_alerts WHERE id > $1 AND created_at < now() - $4::interval)
		ORDER BY id LIMIT $3`, after, since, liveAttackMaxEvents, liveAttackSettleSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LiveAttackEvent
	for rows.Next() {
		var e LiveAttackEvent
		if err := rows.Scan(&e.ID, &e.At, &e.Category, &e.Severity, &e.Agent, &e.Port, &e.Banned,
			&e.Whitelisted, &e.Signature, &e.Source); err != nil {
			return nil, err
		}
		e.Agent = shortAgentName(e.Agent)
		out = append(out, e)
	}
	return out, rows.Err()
}

const (
	liveBansAfterSQL = `SELECT id, ban_timestamp, COALESCE(host(ip_address),''), agent_id, COALESCE(signature,''), COALESCE(ban_duration,'')
		FROM suricata_auto_bans WHERE id > $1 ORDER BY id LIMIT $2`
	liveBansLatestSQL = `SELECT id, ban_timestamp, COALESCE(host(ip_address),''), agent_id, COALESCE(signature,''), COALESCE(ban_duration,'')
		FROM suricata_auto_bans WHERE ban_timestamp > now() - interval '1 hour' ORDER BY id DESC LIMIT $1`
	liveDecisionsAfterSQL = `SELECT id, created_at, COALESCE(host(ip_address), value, ''), agent_id, COALESCE(scenario,''), COALESCE(duration::text,'')
		FROM crowdsec_decisions WHERE id > $1 AND COALESCE(origin,'') <> 'suricata' ORDER BY id LIMIT $2`
	liveDecisionsLatestSQL = `SELECT id, created_at, COALESCE(host(ip_address), value, ''), agent_id, COALESCE(scenario,''), COALESCE(duration::text,'')
		FROM crowdsec_decisions WHERE created_at > now() - interval '1 hour' AND COALESCE(origin,'') <> 'suricata'
		ORDER BY id DESC LIMIT $1`
)

// loadLiveBans returns bans after the cursor; on the first call (cursor 0)
// the latest few of the last hour, so the feed is not empty.
func loadLiveBans(ctx context.Context, db *sql.DB, afterSQL, latestSQL, origin string, after int64) ([]LiveAttackBan, error) {
	var rows *sql.Rows
	var err error
	if after > 0 {
		rows, err = db.QueryContext(ctx, afterSQL, after, liveAttackMaxBans)
	} else {
		rows, err = db.QueryContext(ctx, latestSQL, liveAttackFirstBans)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LiveAttackBan
	for rows.Next() {
		b := LiveAttackBan{Origin: origin}
		if err := rows.Scan(&b.ID, &b.At, &b.IP, &b.Agent, &b.Reason, &b.Duration); err != nil {
			return nil, err
		}
		b.Agent = shortAgentName(b.Agent)
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, rows.Err()
}

// loadLiveMaxIDs returns the current newest ids (cursor for a first call that
// found nothing, so the next call does not replay the whole hour).
func loadLiveMaxIDs(ctx context.Context, db *sql.DB) (LiveAttackCursor, error) {
	var c LiveAttackCursor
	err := db.QueryRowContext(ctx, `SELECT
		(SELECT COALESCE(MAX(id),0) FROM suricata_alerts),
		(SELECT COALESCE(MAX(id),0) FROM suricata_auto_bans),
		(SELECT COALESCE(MAX(id),0) FROM crowdsec_decisions)`).Scan(&c.Alert, &c.Ban, &c.Decision)
	return c, err
}

// liveAttackStatQueries: fixed group-by queries over the last hour.
var liveAttackStatQueries = map[string]string{
	"categories": `SELECT COALESCE(threat_category_name, category, ''), COUNT(*) FROM suricata_alerts
		WHERE "timestamp" > now() - interval '1 hour' GROUP BY 1 ORDER BY 2 DESC LIMIT 8`,
	"agents": `SELECT agent_id, COUNT(*) FROM suricata_alerts
		WHERE "timestamp" > now() - interval '1 hour' GROUP BY 1 ORDER BY 2 DESC LIMIT 12`,
	"signatures": `SELECT COALESCE(signature, ''), COUNT(*) FROM suricata_alerts
		WHERE "timestamp" > now() - interval '1 hour' GROUP BY 1 ORDER BY 2 DESC LIMIT 8`,
	"top_sources": `SELECT COALESCE(host(src_ip), ''), COUNT(*) FROM suricata_alerts
		WHERE "timestamp" > now() - interval '1 hour' GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT 8`,
	"ports": `SELECT COALESCE(dest_port, 0)::text, COUNT(*) FROM suricata_alerts
		WHERE "timestamp" > now() - interval '1 hour' GROUP BY 1`, // every port: folded into services below
}

func loadLiveCounts(ctx context.Context, db *sql.DB, query string) ([]LiveCount, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LiveCount
	for rows.Next() {
		var c LiveCount
		if err := rows.Scan(&c.Name, &c.Count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// loadLiveAttackStats collects the hour's totals, per-minute counts and the
// group counts.
func loadLiveAttackStats(ctx context.Context, db *sql.DB) (LiveAttackStats, error) {
	var s LiveAttackStats
	err := db.QueryRowContext(ctx, `SELECT COUNT(*), COUNT(DISTINCT src_ip),
		COUNT(*) FILTER (WHERE lower(COALESCE(threat_severity, severity, '')) IN ('critical','high')),
		COUNT(*) FILTER (WHERE COALESCE(whitelisted_source, false)),
		(SELECT COUNT(*) FROM suricata_auto_bans WHERE ban_timestamp > now() - interval '1 hour')
		 + (SELECT COUNT(*) FROM crowdsec_decisions WHERE created_at > now() - interval '1 hour' AND COALESCE(origin,'') <> 'suricata')
		FROM suricata_alerts WHERE "timestamp" > now() - interval '1 hour'`).
		Scan(&s.Alerts, &s.Sources, &s.Critical, &s.Whitelisted, &s.Bans)
	if err != nil {
		return s, err
	}
	if s.PerMinute, err = loadLiveAttackMinutes(ctx, db); err != nil {
		return s, err
	}
	targets := map[string]*[]LiveCount{"categories": &s.Categories, "agents": &s.Agents, "signatures": &s.Signatures, "ports": &s.Ports,
		"top_sources": &s.TopSources}
	for name, q := range liveAttackStatQueries {
		if *targets[name], err = loadLiveCounts(ctx, db, q); err != nil {
			return s, err
		}
	}
	for i := range s.Agents {
		s.Agents[i].Name = shortAgentName(s.Agents[i].Name)
	}
	s.Ports = groupLivePorts(s.Ports)
	return s, nil
}

func loadLiveAttackMinutes(ctx context.Context, db *sql.DB) ([]LiveAttackPoint, error) {
	rows, err := db.QueryContext(ctx, `SELECT date_trunc('minute', "timestamp"), COUNT(*) FROM suricata_alerts
		WHERE "timestamp" > date_trunc('minute', now()) - interval '15 minutes' GROUP BY 1 ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LiveAttackPoint
	for rows.Next() {
		var p LiveAttackPoint
		if err := rows.Scan(&p.At, &p.Count); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// liveServicePorts names the ports worth naming; everything else above 1023
// is a scan of random high ports.
var liveServicePorts = map[string]string{
	"21": "FTP", "22": "SSH", "23": "Telnet", "25": "SMTP", "53": "DNS", "80": "HTTP", "110": "POP3",
	"111": "RPC", "123": "NTP", "143": "IMAP", "161": "SNMP", "443": "HTTPS", "445": "SMB", "500": "IKE",
	"502": "Modbus", "1433": "MSSQL", "1723": "PPTP", "3306": "MySQL", "3389": "RDP", "4500": "IPSec NAT-T",
	"5060": "SIP", "5432": "PostgreSQL", "5900": "VNC", "6379": "Redis", "8080": "HTTP alt", "8443": "HTTPS alt",
	"9200": "Elasticsearch", "27017": "MongoDB", "51820": "WireGuard",
}

// groupLivePorts maps ports to service names and folds unnamed high ports.
func groupLivePorts(in []LiveCount) []LiveCount {
	agg := map[string]int{}
	for _, c := range in {
		name, ok := liveServicePorts[c.Name]
		if !ok {
			if p, err := strconv.Atoi(c.Name); err == nil && p < 1024 {
				name = "Port " + c.Name
			} else {
				name = "High ports (scan)"
			}
		}
		agg[name] += c.Count
	}
	out := make([]LiveCount, 0, len(agg))
	for n, c := range agg {
		out = append(out, LiveCount{Name: n, Count: c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	if len(out) > liveAttackTopN {
		out = out[:liveAttackTopN]
	}
	return out
}
