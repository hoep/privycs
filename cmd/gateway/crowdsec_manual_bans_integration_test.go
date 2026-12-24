//go:build integration

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

// fakeBanSite is a connected site that keeps the bans it is told to.
type fakeBanSite struct {
	mu   sync.Mutex
	bans map[string]string // target -> duration
	log  []string
	fail bool
}

func (s *fakeBanSite) reported() map[string]bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]bool{}
	for target := range s.bans {
		out[strings.Split(target, "/")[0]] = true
	}
	return out
}

func (s *fakeBanSite) apply(data map[string]interface{}) map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	command, _ := data["command"].(string)
	target, _ := data["ip_address"].(string)
	if s.fail {
		return map[string]interface{}{"success": false, "error": "cscli command failed"}
	}
	switch command {
	case "crowdsec_block_ip":
		s.bans[target], _ = data["duration"].(string)
	case "crowdsec_unblock_ip":
		delete(s.bans, target)
	}
	s.log = append(s.log, command+" "+target)
	return map[string]interface{}{"success": true}
}

func connectBanSite(t *testing.T, g *Gateway, db *sql.DB, agentID string) *fakeBanSite {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO agent_configurations (agent_id, agent_hostname, status) VALUES ($1, $1, 'online') ON CONFLICT DO NOTHING`, agentID); err != nil {
		t.Fatalf("seed site: %v", err)
	}
	site := &fakeBanSite{bans: map[string]string{}}
	conns := make(chan *websocket.Conn, 1)
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, err := upgrader.Upgrade(w, r, nil); err == nil {
			conns <- c
		}
	}))
	t.Cleanup(srv.Close)
	client, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("connect site: %v", err)
	}
	_ = resp.Body.Close()
	t.Cleanup(func() { _ = client.Close() })
	go func() {
		for {
			var msg GatewayMessage
			if err := client.ReadJSON(&msg); err != nil {
				return
			}
			answer := &GatewayMessage{RequestID: msg.RequestID, Data: site.apply(msg.Data)}
			g.pendingCommandsMutex.RLock()
			ch := g.pendingCommands[msg.RequestID]
			g.pendingCommandsMutex.RUnlock()
			if ch != nil {
				ch <- answer
			}
		}
	}()
	g.agentsMutex.Lock()
	if g.agents == nil {
		g.agents = map[string]*AgentConnection{}
	}
	g.agents[agentID] = &AgentConnection{ID: agentID, Conn: <-conns, Authenticated: true}
	g.agentsMutex.Unlock()
	return site
}

func banRequest(t *testing.T, handler http.HandlerFunc, agentID string, body map[string]interface{}) (int, map[string]interface{}) {
	t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(raw)))
	req.RemoteAddr = "203.0.113.50:4711"
	req = mux.SetURLVars(req, map[string]string{"agent_id": agentID})
	rec := httptest.NewRecorder()
	handler(rec, req)
	out := map[string]interface{}{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestManualBans(t *testing.T) {
	g, db := newIntegrationGateway(t)
	one := connectBanSite(t, g, db, "ban-one")
	two := connectBanSite(t, g, db, "ban-two")
	exec := func(query string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	row := func(agentID, ip string) (active bool, cidr, origin, reason string) {
		t.Helper()
		err := db.QueryRow(`SELECT is_active, COALESCE(cidr_range,''), origin, COALESCE(reason,'') FROM crowdsec_decisions
			WHERE agent_id = $1 AND ip_address = $2`, agentID, ip).Scan(&active, &cidr, &origin, &reason)
		if err != nil && err != sql.ErrNoRows {
			t.Fatalf("read ban: %v", err)
		}
		return
	}
	ban := func(target, duration string) (int, map[string]interface{}) {
		return banRequest(t, g.handleBlockIP, "ban-one", map[string]interface{}{"ip_address": target, "duration": duration, "reason": "test " + duration})
	}
	unban := func(target string) (int, map[string]interface{}) {
		return banRequest(t, g.handleUnblockIP, "ban-one", map[string]interface{}{"ip_address": target})
	}

	exec(`UPDATE agent_configurations SET public_ipv4 = '198.51.100.7' WHERE agent_id = 'ban-two'`)
	exec(`INSERT INTO agent_configurations (agent_id, agent_hostname, status) VALUES ('ban-off', 'ban-off', 'offline')`)
	exec(`INSERT INTO crowdsec_whitelist (agent_id, ip_address, cidr_notation, whitelist_type, reason) VALUES ('ban-two', '192.0.2.128/25', '192.0.2.128/25', 'cidr', 'office')`)

	for target, want := range map[string]string{
		"0.0.0.0/0":       "too many addresses",
		"203.0.0.0/7":     "too many addresses",
		"203.0.113.0/24":  "you are connected from",
		"198.51.100.0/24": "address of the site ban-two",
		"192.0.2.0/24":    "office",
		"127.0.0.1":       "not an address of a remote host",
		"not-an-address":  "Invalid IP address",
	} {
		if code, b := ban(target, "1h"); code < 400 || code >= 500 || !strings.Contains(b["message"].(string)+" "+toText(b["error"]), want) {
			t.Errorf("ban %s: %d %v", target, code, b)
		}
	}
	if len(one.log)+len(two.log) != 0 {
		t.Fatalf("a refused ban reached a site: %v %v", one.log, two.log)
	}

	// A ban goes to all sites, and names the one that is offline.
	code, b := ban("192.0.2.9", "4h")
	if code != 200 || b["success"] != true || one.bans["192.0.2.9"] != "4h" || two.bans["192.0.2.9"] != "4h" {
		t.Fatalf("ban: %d %v %v %v", code, b, one.bans, two.bans)
	}
	if off, _ := b["offline_agents"].([]interface{}); len(off) != 1 || off[0] != "ban-off" {
		t.Errorf("offline sites: %v", b["offline_agents"])
	}
	if code, b = ban("192.0.2.9", "1h"); code != 200 || b["already_banned"] != true || !strings.Contains(b["message"].(string), "already banned until") {
		t.Errorf("shorter ban: %d %v", code, b)
	}
	if code, b = ban("192.0.2.9", "0"); code != 200 || b["success"] != true || two.bans["192.0.2.9"] != "0" {
		t.Errorf("made permanent: %d %v", code, b)
	}
	if _, _, _, reason := row("ban-two", "192.0.2.9"); reason != "test 0" {
		t.Errorf("the new ban keeps the old reason %q", reason)
	}

	// Networks are banned and unbanned as such.
	if code, b = ban("192.0.2.77/26", "1h"); code != 200 || b["is_cidr"] != true || one.bans["192.0.2.64/26"] == "" {
		t.Fatalf("network: %d %v %v", code, b, one.bans)
	}
	if code, b = unban("192.0.2.70"); code != 409 || !strings.Contains(b["message"].(string), "192.0.2.64/26") {
		t.Errorf("address inside a banned network: %d %v", code, b)
	}
	if code, b = unban("192.0.2.64"); code != 200 || len(one.reported()) != 1 || len(two.reported()) != 1 {
		t.Errorf("unban of a network by its row: %d %v %v", code, b, one.bans)
	}

	// The full sync takes networks, skips countries, and keeps the manual ban.
	sync := func(agentID string, decisions ...map[string]interface{}) {
		list := []interface{}{}
		for _, d := range decisions {
			list = append(list, d)
		}
		g.handleCrowdSecDecisionsFullSync(&AgentConnection{ID: agentID}, GatewayMessage{Data: map[string]interface{}{"decisions": list}})
	}
	dec := func(target, origin, scenario string) map[string]interface{} {
		return map[string]interface{}{"decision_id": "7", "ip_address": target, "decision_type": "ban", "origin": origin, "scenario": scenario,
			"expires_at": time.Now().Add(time.Hour).Format(time.RFC3339)}
	}
	sync("ban-one", dec("192.0.2.9", "cscli", ""), dec("100.64.0.0/10", "crowdsec", "x/y"), dec("RU", "crowdsec", "x/y"), dec("192.0.2.10", "cscli", "Suricata IDS Alert: x"))
	if active, _, origin, reason := row("ban-one", "192.0.2.9"); !active || origin != "manual" || reason != "test 0" {
		t.Errorf("manual ban after a sync: %v %s %s", active, origin, reason)
	}
	if active, cidr, _, _ := row("ban-one", "100.64.0.0"); !active || cidr != "100.64.0.0/10" {
		t.Errorf("network ban of the site: %v %q", active, cidr)
	}
	if active, _, origin, _ := row("ban-one", "192.0.2.10"); !active || origin != "suricata" {
		t.Errorf("suricata ban: %v %s", active, origin)
	}

	// A Suricata ban that is gone on the site ends, but not at once.
	sync("ban-one", dec("192.0.2.9", "cscli", ""))
	if active, _, _, _ := row("ban-one", "192.0.2.10"); !active {
		t.Error("one sync without the ban must not end it")
	}
	vanishedDecisions.mu.Lock()
	vanishedDecisions.since["ban-one|192.0.2.10"] = time.Now().Add(-vanishedAfter)
	vanishedDecisions.mu.Unlock()
	sync("ban-one", dec("192.0.2.9", "cscli", ""))
	if active, _, _, _ := row("ban-one", "192.0.2.10"); active {
		t.Error("the ban is gone on the site but still shown")
	}

	// A manual ban that was removed does not mark the next automatic one.
	if code, b = unban("192.0.2.9"); code != 200 {
		t.Fatalf("unban: %d %v", code, b)
	}
	sync("ban-one", dec("192.0.2.9", "crowdsec", "crowdsecurity/ssh-bf"))
	if active, _, origin, reason := row("ban-one", "192.0.2.9"); !active || origin != "crowdsec" || reason != "" {
		t.Errorf("automatic ban after a manual one: %v %s %q", active, origin, reason)
	}

	// The site that was offline catches up with a ban and an unban.
	if code, b = ban("192.0.2.20", "2h"); code != 200 {
		t.Fatalf("ban: %d %v", code, b)
	}
	off := connectBanSite(t, g, db, "ban-off")
	g.catchUpManualBans("ban-off", map[string]bool{"192.0.2.99": true})
	if d, err := time.ParseDuration(off.bans["192.0.2.20"]); err != nil || d < 110*time.Minute || d > 2*time.Hour {
		t.Errorf("made up ban: %v", off.bans)
	}
	if active, _, origin, reason := row("ban-off", "192.0.2.20"); !active || origin != "manual" || reason != "test 2h" {
		t.Errorf("made up row: %v %s %q", active, origin, reason)
	}
	g.agentsMutex.Lock()
	conn := g.agents["ban-off"]
	delete(g.agents, "ban-off")
	g.agentsMutex.Unlock()
	if code, b = unban("192.0.2.20"); code != 200 {
		t.Fatalf("unban: %d %v", code, b)
	}
	if active, _, _, _ := row("ban-off", "192.0.2.20"); !active {
		t.Error("the offline site still bans it and must be shown so")
	}
	g.agentsMutex.Lock()
	g.agents["ban-off"] = conn
	g.agentsMutex.Unlock()
	manualBanRetries.Range(func(k, _ interface{}) bool { manualBanRetries.Delete(k); return true })
	g.catchUpManualBans("ban-off", off.reported())
	if active, _, _, _ := row("ban-off", "192.0.2.20"); active || len(off.bans) != 0 {
		t.Errorf("made up unban: active=%v %v", active, off.bans)
	}

	// A failing site is named and gets no row.
	two.mu.Lock()
	two.fail = true
	two.mu.Unlock()
	code, b = ban("192.0.2.30", "1h")
	if failed, _ := b["failed_agents"].(map[string]interface{}); code != 200 || len(failed) != 1 {
		t.Errorf("failing site: %d %v", code, b)
	}
	if active, _, _, _ := row("ban-two", "192.0.2.30"); active {
		t.Error("a ban the site refused must not be recorded")
	}
	if _, err := NewCrowdSecRepository(g.dbManager.GetDB).GetUnsynchronizedSuricataBans("ban-one"); err != nil {
		t.Error(err)
	}
	_ = context.Background()
}

func toText(v interface{}) string {
	s, _ := v.(string)
	return s
}
