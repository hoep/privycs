package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

var liveT0 = time.Date(2026, 12, 8, 16, 0, 0, 0, time.UTC)

func lk(agent, iface, key string) liveSeriesKey { return liveSeriesKey{agent, iface, key} }

func TestLiveRate(t *testing.T) {
	a, b, c := lk("gw1", "wgShield1", "A"), lk("gw1", "wgShield1", "B"), lk("us", "wg0", "C")
	got := liveRate([]liveSample{
		{a, liveT0, 1000}, {a, liveT0.Add(5 * time.Second), 1000 + 625000}, {a, liveT0.Add(10 * time.Second), 1000 + 1250000},
		{b, liveT0, 500},                                        // single sample: no rate
		{c, liveT0, 9000}, {c, liveT0.Add(4 * time.Second), 10}, // counter reset: no rate
	})
	if r := got[a]; r < 0.999 || r > 1.001 { // 1.25 MB in 10 s = 1 Mbit/s
		t.Fatalf("rate a = %v, want 1", r)
	}
	if _, ok := got[b]; ok {
		t.Fatal("single sample must not produce a rate")
	}
	if _, ok := got[c]; ok {
		t.Fatal("counter reset must not produce a rate")
	}
}

func TestLiveSeriesPoints(t *testing.T) {
	cl, s2 := lk("gw1", "wgShield1", "A"), lk("gw1", "wgRouter1", "R")
	unl := lk("gw1", "awgShield1", "U")
	meta := map[liveSeriesKey]livePeerMeta{cl: {Kind: "client", PeerID: 1}, unl: {Kind: "client", PeerID: 2}, s2: {Kind: "s2s"}}
	// Samples are what peer_traffic_metrics_1min holds: the bytes of each
	// minute (deltas from aggregate_peer_traffic_to_1min), not counters.
	m1, m2 := liveT0, liveT0.Add(time.Minute)
	pts := liveSeriesPoints([]liveSample{
		{cl, m1, 3750000}, {cl, m2, 7500000}, // 3.75 MB in a minute = 0.5 Mbit/s, then 1
		{s2, m1, 0}, {s2, m2, 15000000}, // 0, then 2 Mbit/s
		{unl, m1, 1}, {unl, m2, 99999999}, // client without exit link: not counted
		{lk("x", "y", "z"), m2, 999999999}, // unknown: ignored
	}, meta, map[int64]liveShieldLink{1: {ExitName: "AT-VIE-MV-001", Country: "AT"}})
	if len(pts) != 2 || !pts[0].At.Equal(m1) || !pts[1].At.Equal(m2) {
		t.Fatalf("points = %+v", pts)
	}
	if pts[0].ClientMbps != 0.5 || pts[0].S2SMbps != 0 || pts[1].ClientMbps != 1 || pts[1].S2SMbps != 2 {
		t.Fatalf("points = %+v", pts)
	}
}

func TestBuildLiveTrafficMergesTwinsAndAggregates(t *testing.T) {
	twinDev, twinUS := lk("gw1", "wgShield1", "KEY1"), lk("us", "wgShieldUS", "KEY1")
	awg := lk("gw1", "awgShield1", "KEY2")
	ex1, ex2, exIdle := lk("gw1", "AT-VIE-MV-001", "E"), lk("gw1", "AT-VIE-MV-002", "E"), lk("us", "US-NYC-WG-001", "F")
	s2s, unseen := lk("gw1", "wgRouter1", "R"), lk("gw1", "wgShield1", "GONE")
	in := liveTrafficInput{
		Meta: map[liveSeriesKey]livePeerMeta{
			twinDev: {Kind: "client", Name: "Phone", Protocol: liveProtoWireGuard, PeerID: 10},
			twinUS:  {Kind: "client", Name: "Phone", Protocol: liveProtoWireGuard, PeerID: 11},
			awg:     {Kind: "client", Name: "Tablet", Protocol: liveProtoAmneziaWG, PeerID: 12},
			ex1:     {Kind: "exit", Country: "AT"}, ex2: {Kind: "exit", Country: "AT"}, exIdle: {Kind: "exit", Country: "US"},
			s2s:    {Kind: "s2s", Name: "Home"},
			unseen: {Kind: "client", Name: "Gone", Protocol: liveProtoWireGuard},
		},
		Rates:  map[liveSeriesKey]float64{twinDev: 3, twinUS: 0.5, awg: 1, ex1: 2.5, ex2: 1, exIdle: 0.002, s2s: 4},
		Links:  map[int64]liveShieldLink{10: {ExitName: "AT-VIE-MV-001", Country: "AT"}},
		Extra:  []LiveTrafficClient{{Name: "ovpn-user", Agent: "gw1", Protocol: liveProtoOpenVPN, Mbps: 0.25}},
		Series: []LiveTrafficPoint{{At: liveT0, ClientMbps: 2}, {At: liveT0.Add(time.Minute), ClientMbps: 6}},
	}
	r := buildLiveTraffic(in)
	// only the linked Phone counts: Tablet (no link) and the OpenVPN client are hidden
	if r.ClientCount != 1 || r.ClientMbps != 3.5 || r.S2SMbps != 4 || r.ExitMbps != 3.502 || len(r.Clients) != 1 {
		t.Fatalf("totals = %d %v %v %v", r.ClientCount, r.ClientMbps, r.S2SMbps, r.ExitMbps)
	}
	phone := r.Clients[0]
	if phone.Name != "Phone" || phone.Mbps != 3.5 || phone.Agent != "gw1" || !phone.ExitLinked || phone.ExitCC != "AT" {
		t.Fatalf("twin merge = %+v", phone)
	}
	if r.ExitCount != 3 || r.ExitBusy != 2 || r.Exits[0].Country != "AT" || r.Exits[0].Exits != 2 {
		t.Fatalf("exits = %+v count=%d busy=%d", r.Exits, r.ExitCount, r.ExitBusy)
	}
	want := []string{liveProtoWireGuard, liveProtoAmneziaWG, liveProtoIPSec, liveProtoOpenVPN, liveProtoSiteToSite}
	for i, n := range r.Ingress {
		if n.Name != want[i] {
			t.Fatalf("ingress order = %+v", r.Ingress)
		}
	}
	if r.Ingress[0].Mbps != 3.5 || r.Ingress[1].Mbps != 0 || r.Ingress[2].Mbps != 0 || r.Ingress[3].Mbps != 0 || r.Ingress[4].Mbps != 4 {
		t.Fatalf("ingress = %+v", r.Ingress)
	}
	if r.SeriesPeakMb != 6 || len(r.SiteToSite) != 1 || r.SiteToSite[0].Name != "Home" {
		t.Fatalf("peak=%v s2s=%+v", r.SeriesPeakMb, r.SiteToSite)
	}
}

func TestLiveCounterTracker(t *testing.T) {
	tr := newLiveCounterTracker()
	if r := tr.rate(1, 1000, liveT0); r != 0 {
		t.Fatalf("first reading = %v", r)
	}
	if r := tr.rate(1, 1000+1250000, liveT0.Add(10*time.Second)); r < 0.999 || r > 1.001 {
		t.Fatalf("second reading = %v", r)
	}
	if r := tr.rate(1, 1000+1250000, liveT0.Add(10*time.Second)); r < 0.999 {
		t.Fatalf("unchanged timestamp must keep the last rate, got %v", r)
	}
	if r := tr.rate(1, 5, liveT0.Add(20*time.Second)); r != 0 {
		t.Fatalf("counter reset = %v", r)
	}
}

func TestGroupLivePorts(t *testing.T) {
	got := groupLivePorts([]LiveCount{{"22", 5}, {"43374", 20}, {"55152", 3}, {"137", 2}, {"5432", 4}})
	want := map[string]int{"High ports (scan)": 23, "SSH": 5, "PostgreSQL": 4, "Port 137": 2}
	if len(got) != len(want) || got[0].Name != "High ports (scan)" {
		t.Fatalf("ports = %+v", got)
	}
	for _, c := range got {
		if want[c.Name] != c.Count {
			t.Fatalf("ports = %+v", got)
		}
	}
}

func TestAdvanceLiveCursor(t *testing.T) {
	maxIDs := LiveAttackCursor{Alert: 100, Ban: 50, Decision: 70}
	if c := advanceLiveCursor(LiveAttackCursor{}, maxIDs, nil, nil, nil); c != maxIDs {
		t.Fatalf("empty first batch = %+v", c)
	}
	// later call without settled alerts: the alert cursor must not jump ahead
	if c := advanceLiveCursor(LiveAttackCursor{Alert: 90, Ban: 40, Decision: 60}, maxIDs, nil, nil, nil); c.Alert != 90 || c.Ban != 50 {
		t.Fatalf("unsettled alerts skipped: %+v", c)
	}
	late := []LiveAttackEvent{{ID: 105}}
	if c := advanceLiveCursor(LiveAttackCursor{Alert: 90}, maxIDs, late, nil, nil); c.Alert != 105 {
		t.Fatalf("row newer than max = %+v", c)
	}
	full := make([]LiveAttackEvent, liveAttackMaxEvents)
	for i := range full {
		full[i].ID = int64(i + 1)
	}
	if c := advanceLiveCursor(LiveAttackCursor{Alert: 0}, LiveAttackCursor{Alert: 5000}, full, nil, nil); c.Alert != int64(liveAttackMaxEvents) {
		t.Fatalf("cut batch must stop at its last id, got %+v", c)
	}
}

func TestLiveHelpers(t *testing.T) {
	if liveCursorParam("42") != 42 || liveCursorParam("-1") != 0 || liveCursorParam("x") != 0 {
		t.Fatal("cursor param")
	}
	if shortAgentName("agent-privycs-gw1") != "gw1" || shortAgentName("agent-wireguard-branch") != "branch" || shortAgentName("x") != "x" {
		t.Fatal("short agent name")
	}
}

func newLiveMock(t *testing.T) (*LiveFunnelAPI, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return NewLiveFunnelAPI(func() *sql.DB { return db }), mock
}

func TestHandleTrafficFunnel(t *testing.T) {
	api, mock := newLiveMock(t)
	now := time.Now()
	mock.ExpectQuery(regexp.QuoteMeta("FROM wireguard_peers p JOIN wireguard_interfaces i")).WillReturnRows(
		sqlmock.NewRows([]string{"agent", "iface", "role", "obf", "key", "name", "id", "cc"}).
			AddRow("agent-privycs-gw1", "wgShield1", "overlay_clients", false, "K1", "Phone", 10, "").
			AddRow("agent-privycs-gw1", "wgVPNProviders1", "overlay_providers", false, "E1", "AT-VIE-MV-001", 20, "at"))
	mock.ExpectQuery(regexp.QuoteMeta("FROM peer_traffic_metrics WHERE")).WillReturnRows(
		sqlmock.NewRows([]string{"a", "i", "k", "t", "b"}).
			AddRow("agent-privycs-gw1", "AT-VIE-MV-001", "E1", now.Add(-10*time.Second), 0).
			AddRow("agent-privycs-gw1", "AT-VIE-MV-001", "E1", now, 2500000).
			AddRow("agent-privycs-gw1", "wgShield1", "K1", now.Add(-10*time.Second), 0).
			AddRow("agent-privycs-gw1", "wgShield1", "K1", now, 2500000))
	mock.ExpectQuery(regexp.QuoteMeta("FROM overlay_shield_connections")).WillReturnRows(
		sqlmock.NewRows([]string{"id", "exit", "cc"}).AddRow(10, "AT-VIE-MV-001", "at"))
	mock.ExpectQuery(regexp.QuoteMeta("FROM openvpn_traffic_timeseries")).WillReturnRows(sqlmock.NewRows([]string{"a", "i", "k", "t", "b"}))
	mock.ExpectQuery(regexp.QuoteMeta("FROM peer_routing_rules r")).WillReturnRows(
		sqlmock.NewRows([]string{"agent", "iface", "name", "cn", "exit", "cc"}).
			AddRow("agent-privycs-gw1", "ovnShield1", "alice", "alice@example.com", "AT-VIE-MV-001", "at"))
	mock.ExpectQuery(regexp.QuoteMeta("FROM ipsec_connections c")).WillReturnRows(
		sqlmock.NewRows([]string{"id", "agent", "iface", "name", "bytes", "at", "exit", "cc"}).AddRow(1, "agent-privycs-gw1", "ipsec0", "laptop", 100, now, "", ""))
	mock.ExpectQuery(regexp.QuoteMeta("FROM peer_traffic_metrics_1min")).WillReturnRows(sqlmock.NewRows([]string{"a", "i", "k", "t", "b"}))
	mock.ExpectQuery(regexp.QuoteMeta("FROM openvpn_traffic_timeseries")).WillReturnRows(sqlmock.NewRows([]string{"a", "i", "k", "t", "b"}))
	mock.ExpectQuery(regexp.QuoteMeta("JOIN ipsec_connections c ON c.id = r.ipsec_connection_id")).WillReturnRows(
		sqlmock.NewRows([]string{"agent", "iface", "remote", "exit", "cc"}))
	mock.ExpectQuery(regexp.QuoteMeta("FROM ipsec_traffic_timeseries")).WillReturnRows(sqlmock.NewRows([]string{"a", "i", "k", "t", "b"}))

	rec := httptest.NewRecorder()
	api.HandleTrafficFunnel(rec, httptest.NewRequest(http.MethodGet, "/api/v1/live/traffic-funnel", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var resp LiveTrafficResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.ClientCount != 1 || resp.ClientMbps != 2 || resp.ExitMbps != 2 || resp.Clients[0].ExitCC != "AT" || resp.Exits[0].Country != "AT" {
		t.Fatalf("resp = %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestHandleTrafficFunnelDBError(t *testing.T) {
	api, mock := newLiveMock(t)
	mock.ExpectQuery("wireguard_peers").WillReturnError(sql.ErrConnDone)
	rec := httptest.NewRecorder()
	api.HandleTrafficFunnel(rec, httptest.NewRequest(http.MethodGet, "/api/v1/live/traffic-funnel", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestHandleAttackFunnel(t *testing.T) {
	api, mock := newLiveMock(t)
	mock.MatchExpectationsInOrder(false)
	now := time.Now()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COALESCE(MAX(id),0) FROM suricata_alerts")).WillReturnRows(
		sqlmock.NewRows([]string{"a", "b", "d"}).AddRow(200, 30, 40))
	mock.ExpectQuery(regexp.QuoteMeta("FROM suricata_alerts\n\t\tWHERE id > $1")).WithArgs(int64(150), sqlmock.AnyArg(), liveAttackMaxEvents, liveAttackSettleSQL).
		WillReturnRows(sqlmock.NewRows([]string{"id", "t", "cat", "sev", "agent", "port", "ban", "wl", "sig", "src"}).
			AddRow(151, now, "Vulnerability Scanning", "medium", "agent-privycs-gw1", 5432, true, false, "ET SCAN PostgreSQL", "198.51.100.7"))
	mock.ExpectQuery(regexp.QuoteMeta("FROM suricata_auto_bans WHERE id > $1")).WillReturnRows(
		sqlmock.NewRows([]string{"id", "t", "ip", "agent", "sig", "dur"}).AddRow(31, now, "198.51.100.7", "agent-privycs-gw1", "ET SCAN PostgreSQL", "720h"))
	mock.ExpectQuery(regexp.QuoteMeta("FROM crowdsec_decisions WHERE id > $1")).WillReturnRows(sqlmock.NewRows([]string{"id", "t", "ip", "agent", "sig", "dur"}))
	mock.ExpectQuery(regexp.QuoteMeta("COUNT(DISTINCT src_ip)")).WillReturnRows(
		sqlmock.NewRows([]string{"a", "s", "c", "w", "b"}).AddRow(1760, 929, 14, 0, 53))
	mock.ExpectQuery(regexp.QuoteMeta("date_trunc('minute', \"timestamp\"), COUNT(*)")).WillReturnRows(
		sqlmock.NewRows([]string{"t", "c"}).AddRow(now.Truncate(time.Minute), 31))
	for _, q := range liveAttackStatQueries {
		rows := sqlmock.NewRows([]string{"n", "c"}).AddRow("agent-privycs-gw1", 5)
		mock.ExpectQuery(regexp.QuoteMeta(q)).WillReturnRows(rows)
	}
	rec := httptest.NewRecorder()
	api.HandleAttackFunnel(rec, httptest.NewRequest(http.MethodGet, "/api/v1/live/attack-funnel?alert=150&ban=30&decision=40", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var resp LiveAttackResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Events) != 1 || resp.Events[0].Agent != "gw1" || len(resp.Bans) != 1 || resp.Bans[0].Origin != "suricata" {
		t.Fatalf("resp = %+v", resp)
	}
	if resp.Cursor != (LiveAttackCursor{Alert: 151, Ban: 31, Decision: 40}) || resp.Stats.Alerts != 1760 || resp.Stats.Bans != 53 {
		t.Fatalf("cursor/stats = %+v %+v", resp.Cursor, resp.Stats)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestBuildLiveInterfacesFlows(t *testing.T) {
	phone := lk("agent-privycs-gw1", "wgShield1", "K1")
	idle := lk("agent-privycs-gw1", "awgShield1", "K1")
	mobile := lk("agent-privycs-gw1", "wgMobile1", "M")
	home := lk("agent-privycs-gw1", "wgRouter1", "R")
	ex := lk("agent-privycs-gw1", "AT-VIE-MV-001", "E")
	exIdle := lk("agent-privycs-gw1", "JP-OSA-MV-001", "F")
	in := liveTrafficInput{
		Meta: map[liveSeriesKey]livePeerMeta{
			phone:  {Kind: "client", Name: "Phone", Protocol: liveProtoWireGuard, PeerID: 1},
			idle:   {Kind: "client", Name: "Phone", Protocol: liveProtoAmneziaWG, PeerID: 2},
			mobile: {Kind: "client", Name: "Laptop", Protocol: liveProtoWireGuard, PeerID: 3},
			home:   {Kind: "s2s", Name: "Home", Protocol: liveProtoSiteToSite},
			ex:     {Kind: "exit", Name: "AT-VIE-MV-001", Country: "AT", Provider: "wgVPNProviders1"},
			exIdle: {Kind: "exit", Name: "JP-OSA-MV-001", Country: "JP", Provider: "wgVPNProviders2"},
		},
		Rates: map[liveSeriesKey]float64{phone: 3, idle: 0.004, mobile: 1, home: 2, ex: 3.1, exIdle: 0.002},
		Links: map[int64]liveShieldLink{1: {ExitName: "AT-VIE-MV-001", Country: "AT"}},
		Extra: []LiveTrafficClient{{Name: "alice", Agent: "agent-privycs-us", Interface: "ovpn0", Protocol: liveProtoOpenVPN, Mbps: 0.5}},
	}
	ifaces, providers, flows := buildLiveInterfaces(in)
	if len(ifaces) != 5 || ifaces[0].Name != "wgShield1" || ifaces[0].Agent != "gw1" || ifaces[0].Active != 1 {
		t.Fatalf("ifaces = %+v", ifaces)
	}
	for _, i := range ifaces {
		if i.Name == "awgShield1" && i.Active != 0 {
			t.Fatalf("keepalive-only interface counted active: %+v", i)
		}
	}
	if len(providers) != 2 || providers[0].Name != "wgVPNProviders1" || providers[0].Busy != 1 || providers[1].Busy != 0 {
		t.Fatalf("providers = %+v", providers)
	}
	want := map[string]LiveTrafficFlow{
		"wgShield1":  {Provider: "wgVPNProviders1", Country: "AT", Mbps: 3},
		"wgRouter1":  {Provider: liveFlowS2S, Mbps: 2},
		"wgMobile1":  {Provider: liveFlowDirect, Mbps: 1},
		"ovpn0":      {Provider: liveFlowDirect, Mbps: 0.5},
		"awgShield1": {Provider: liveFlowDirect, Mbps: 0.004},
	}
	if len(flows) != len(want) || flows[0].Interface != "wgShield1" {
		t.Fatalf("flows = %+v", flows)
	}
	for _, f := range flows {
		w := want[f.Interface]
		if f.Provider != w.Provider || f.Country != w.Country || f.Mbps != w.Mbps {
			t.Fatalf("flow %s = %+v, want %+v", f.Interface, f, w)
		}
	}
}

func TestSortedLiveFlowsDropsRoundedZero(t *testing.T) {
	flows := sortedLiveFlows(map[LiveTrafficFlow]float64{
		{Interface: "wgShield1", Agent: "gw1", Provider: "wgVPNProviders1", Country: "JP"}: 1.3204,
		{Interface: "wgShield2", Agent: "gw1", Provider: "direct"}:                         0.0004,
		{Interface: "wg0", Agent: "s2s", Provider: "site_to_site"}:                         0,
	})
	if len(flows) != 1 || flows[0].Interface != "wgShield1" || flows[0].Mbps != 1.32 {
		t.Fatalf("flows = %+v, want only wgShield1 at 1.32", flows)
	}
}

// OpenVPN and IPSec clients on a shielded interface leave through a WireGuard
// exit. They used to be drawn as direct traffic and left out of the client
// list, the "clients -> exits" total and the ingress ring.
func TestLiveExtraClientsFollowTheirExit(t *testing.T) {
	ex := lk("agent-privycs-gw1", "AT-VIE-MV-001", "E")
	in := liveTrafficInput{
		Meta:  map[liveSeriesKey]livePeerMeta{ex: {Kind: "exit", Name: "AT-VIE-MV-001", Country: "AT", Provider: "wgVPNProviders1"}},
		Rates: map[liveSeriesKey]float64{ex: 2},
		Extra: []LiveTrafficClient{
			{Name: "alice", Agent: "agent-privycs-gw1", Interface: "ovnShield1", Protocol: liveProtoOpenVPN, Mbps: 1.5,
				Exit: "AT-VIE-MV-001", ExitCC: "AT", ExitLinked: true},
			{Name: "bob", Agent: "agent-privycs-gw1", Interface: "ipsShield1", Protocol: liveProtoIPSec, Mbps: 0.5,
				Exit: "CH-ZRH-MV-002", ExitCC: "CH", ExitLinked: true}, // exit without counters
			{Name: "carol", Agent: "agent-privycs-gw1", Interface: "ovnMobile1", Protocol: liveProtoOpenVPN, Mbps: 0.25},
		},
	}
	_, _, flows := buildLiveInterfaces(in)
	want := map[string]LiveTrafficFlow{
		"ovnShield1": {Provider: "wgVPNProviders1", Country: "AT", Mbps: 1.5},
		"ipsShield1": {Provider: liveFlowOther, Country: "CH", Mbps: 0.5},
		"ovnMobile1": {Provider: liveFlowDirect, Mbps: 0.25},
	}
	if len(flows) != len(want) {
		t.Fatalf("flows = %+v", flows)
	}
	for _, f := range flows {
		w := want[f.Interface]
		if f.Provider != w.Provider || f.Country != w.Country || f.Mbps != w.Mbps {
			t.Fatalf("flow %s = %+v, want %+v", f.Interface, f, w)
		}
	}

	resp := buildLiveTraffic(in)
	if len(resp.Clients) != 2 || resp.ClientMbps != 2 {
		t.Fatalf("clients = %+v, total %v; want alice and bob, 2 Mbit/s", resp.Clients, resp.ClientMbps)
	}
	for _, c := range resp.Clients {
		if c.Name == "carol" {
			t.Fatalf("direct client listed: %+v", c)
		}
	}
}

func TestLiveOpenVPNClientsCarryTheirExitLink(t *testing.T) {
	t0 := time.Now()
	samples := []liveSample{
		{Key: lk("agent-privycs-gw1", "ovnShield1", "alice"), At: t0, Bytes: 0},
		{Key: lk("agent-privycs-gw1", "ovnShield1", "alice"), At: t0.Add(time.Second), Bytes: 125000},
		{Key: lk("agent-privycs-gw1", "ovnMobile1", "carol"), At: t0, Bytes: 0},
		{Key: lk("agent-privycs-gw1", "ovnMobile1", "carol"), At: t0.Add(time.Second), Bytes: 125000},
	}
	links := map[liveSeriesKey]liveShieldLink{
		lk("agent-privycs-gw1", "ovnShield1", "alice"): {ExitName: "AT-VIE-MV-001", Country: "AT"},
	}
	got := map[string]LiveTrafficClient{}
	for _, c := range liveOpenVPNClients(samples, links) {
		got[c.Name] = c
	}
	if a := got["alice"]; !a.ExitLinked || a.Exit != "AT-VIE-MV-001" || a.ExitCC != "AT" {
		t.Fatalf("alice = %+v", a)
	}
	if c := got["carol"]; c.ExitLinked || c.Exit != "" {
		t.Fatalf("carol = %+v", c)
	}
}

// The history counts OpenVPN and IPSec clients routed through an exit: bytes
// per minute over the minute, merged into the WireGuard points.
func TestAddLiveExtraSeries(t *testing.T) {
	m0 := liveT0.Truncate(time.Minute)
	alice := lk("agent-privycs-gw1", "ovnShield1", "alice")
	carol := lk("agent-privycs-gw1", "ovnMobile1", "carol")
	vpn := lk("agent-privycs-gw1", "ipsShield1", "bob@example.com")
	links := map[liveSeriesKey]liveShieldLink{alice: {ExitName: "AT-VIE-MV-001", Country: "AT"}, vpn: {ExitName: "AT-VIE-MV-001", Country: "AT"}}
	points := []LiveTrafficPoint{{At: m0.Add(time.Minute), ClientMbps: 1, S2SMbps: 2}}
	samples := []liveSample{
		// OpenVPN, one sample a minute: 7.5 MB in the minute = 1 Mbit/s
		{Key: alice, At: m0, Bytes: 0},
		{Key: alice, At: m0.Add(time.Minute), Bytes: 7500000},
		{Key: alice, At: m0.Add(2 * time.Minute), Bytes: 15000000},
		// counter reset: no rate
		{Key: alice, At: m0.Add(3 * time.Minute), Bytes: 10},
		// not routed through an exit
		{Key: carol, At: m0, Bytes: 0},
		{Key: carol, At: m0.Add(time.Minute), Bytes: 7500000},
	}
	ipsec := []liveSample{
		// IPSec, several samples within one minute: summed, not added as rates
		{Key: vpn, At: m0.Add(2 * time.Minute), Bytes: 0},
		{Key: vpn, At: m0.Add(2*time.Minute + 15*time.Second), Bytes: 3750000},
		{Key: vpn, At: m0.Add(2*time.Minute + 30*time.Second), Bytes: 7500000},
	}
	got := addLiveExtraSeries(addLiveExtraSeries(points, samples, links), ipsec, links)
	want := []LiveTrafficPoint{
		{At: m0.Add(time.Minute), ClientMbps: 2, S2SMbps: 2},
		{At: m0.Add(2 * time.Minute), ClientMbps: 2},
	}
	if len(got) != len(want) {
		t.Fatalf("points = %+v", got)
	}
	for i := range want {
		if !got[i].At.Equal(want[i].At) || got[i].ClientMbps != want[i].ClientMbps || got[i].S2SMbps != want[i].S2SMbps {
			t.Fatalf("point %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	if out := addLiveExtraSeries(nil, samples, nil); len(out) != 0 {
		t.Fatalf("no links must add nothing, got %+v", out)
	}
}

// The funnel shows every device once per interface it uses. The twin of a
// device keeps the device id, a device without an exit appears only with real
// traffic, and names are never merged across devices.
func TestBuildLiveClientFlows(t *testing.T) {
	phoneDev, phoneUS := lk("agent-privycs-gw1", "wgShield1", "K1"), lk("agent-privycs-us", "wgShieldUS", "K1")
	other, idle := lk("agent-privycs-gw1", "wgMobile1", "K2"), lk("agent-privycs-gw1", "wgMobile1", "K3")
	home := lk("agent-privycs-gw1", "wgRouter1", "R")
	got := buildLiveClientFlows(liveTrafficInput{
		Meta: map[liveSeriesKey]livePeerMeta{
			phoneDev: {Kind: "client", Name: "Phone", Protocol: liveProtoWireGuard, PeerID: 1},
			phoneUS:  {Kind: "client", Name: "Phone", Protocol: liveProtoWireGuard, PeerID: 2},
			other:    {Kind: "client", Name: "Phone", Protocol: liveProtoWireGuard, PeerID: 3},
			idle:     {Kind: "client", Name: "Tablet", Protocol: liveProtoWireGuard, PeerID: 4},
			home:     {Kind: "s2s", Name: "Home", Protocol: liveProtoSiteToSite, PeerID: 5},
		},
		Rates: map[liveSeriesKey]float64{phoneDev: 3, phoneUS: 0.002, other: 1, idle: 0.004, home: 9},
		Links: map[int64]liveShieldLink{1: {ExitName: "AT-VIE-MV-001", Country: "AT"}, 2: {ExitName: "US-NYC-MV-001", Country: "US"}},
		Extra: []LiveTrafficClient{{Name: "alice", Agent: "agent-privycs-gw1", Interface: "ovnShield1", Protocol: liveProtoOpenVPN,
			Mbps: 0.5, Exit: "DE-FRA-MV-101", ExitCC: "DE", ExitLinked: true}},
	})
	want := []LiveClientFlow{
		{Device: "K1", Name: "Phone", Protocol: liveProtoWireGuard, Agent: "gw1", Interface: "wgShield1", Country: "AT", Mbps: 3},
		{Device: "K2", Name: "Phone", Protocol: liveProtoWireGuard, Agent: "gw1", Interface: "wgMobile1", Direct: true, Mbps: 1},
		{Device: "openvpn/agent-privycs-gw1/alice", Name: "alice", Protocol: liveProtoOpenVPN, Agent: "gw1", Interface: "ovnShield1", Country: "DE", Mbps: 0.5},
		{Device: "K1", Name: "Phone", Protocol: liveProtoWireGuard, Agent: "us", Interface: "wgShieldUS", Country: "US", Mbps: 0.002},
	}
	if len(got) != len(want) {
		t.Fatalf("flows = %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("flow %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	if none := buildLiveClientFlows(liveTrafficInput{}); none == nil || len(none) != 0 {
		t.Fatalf("no traffic must give an empty list, not null: %+v", none)
	}
}
