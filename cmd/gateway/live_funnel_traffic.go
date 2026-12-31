package main

import (
	"context"
	"database/sql"
	"sort"
	"strings"
	"time"
)

// Live traffic funnel: current throughput per client, ingress, agent and exit,
// computed from the WireGuard/AmneziaWG byte counters (peer_traffic_metrics,
// sampled every few seconds), OpenVPN counters and IPSec connection counters.
// Counters are cumulative, so every rate is (last - first) / (t_last - t_first)
// over a short window. Read only.

const (
	liveRateWindow      = 90 * time.Second // raw samples used for the current rate
	liveRateMinSpan     = 10 * time.Second // shortest span a rate is computed over
	liveOpenVPNWindow   = 3 * time.Minute  // OpenVPN reports about once a minute
	liveSeriesMinutes   = 15               // sparkline length
	liveMaxClients      = 40               // clients returned (by rate)
	liveMaxExitCountry  = 12               // exit countries returned
	liveIdleMbps        = 0.01             // below this an exit only carries keepalives
	liveProtoWireGuard  = "wireguard"
	liveProtoAmneziaWG  = "amneziawg"
	liveProtoOpenVPN    = "openvpn"
	liveProtoIPSec      = "ipsec"
	liveProtoSiteToSite = "site_to_site"
)

// liveSeriesKey identifies one counter series. A peer is only unique per
// agent + interface + key (twins share keys across agents).
type liveSeriesKey struct {
	Agent, Iface, Key string
}

// livePeerMeta classifies a counter series.
type livePeerMeta struct {
	Kind     string // client | s2s | exit
	Name     string
	Protocol string
	Country  string // exits: provider country
	Provider string // exits: the (virtual) provider interface carrying the exit
	PeerID   int64
}

// liveSample is one counter reading.
type liveSample struct {
	Key   liveSeriesKey
	At    time.Time
	Bytes int64
}

type liveShieldLink struct {
	ExitName, Country string
}

// LiveTrafficClient is one device (twins merged by public key).
type LiveTrafficClient struct {
	Name       string  `json:"name"`
	Agent      string  `json:"agent"`
	Interface  string  `json:"interface"`
	Protocol   string  `json:"protocol"`
	Mbps       float64 `json:"mbps"`
	Exit       string  `json:"exit"`
	ExitCC     string  `json:"exit_country"`
	ExitLinked bool    `json:"exit_linked"`
}

// LiveTrafficExit aggregates the exits of one country.
type LiveTrafficExit struct {
	Country string  `json:"country"`
	Mbps    float64 `json:"mbps"`
	Exits   int     `json:"exits"`
	Busy    int     `json:"busy"`
}

// LiveTrafficNamed is a named rate (site-to-site peers, agents, ingress).
type LiveTrafficNamed struct {
	Name  string  `json:"name"`
	Agent string  `json:"agent,omitempty"`
	Mbps  float64 `json:"mbps"`
	Count int     `json:"count,omitempty"`
}

// LiveTrafficPoint is one minute of the sparkline.
type LiveTrafficPoint struct {
	At         time.Time `json:"t"`
	ClientMbps float64   `json:"clients_mbps"`
	S2SMbps    float64   `json:"s2s_mbps"`
}

// LiveTrafficResponse is the payload of GET /api/v1/live/traffic-funnel.
type LiveTrafficResponse struct {
	GeneratedAt  time.Time             `json:"generated_at"`
	ClientMbps   float64               `json:"clients_mbps"`
	S2SMbps      float64               `json:"s2s_mbps"`
	ExitMbps     float64               `json:"exits_mbps"`
	ClientCount  int                   `json:"client_count"`
	ExitCount    int                   `json:"exit_count"`
	ExitBusy     int                   `json:"exit_busy"`
	Clients      []LiveTrafficClient   `json:"clients"`
	Ingress      []LiveTrafficNamed    `json:"ingress"`
	Agents       []LiveTrafficNamed    `json:"agents"`
	Exits        []LiveTrafficExit     `json:"exits"`
	SiteToSite   []LiveTrafficNamed    `json:"site_to_site"`
	Series       []LiveTrafficPoint    `json:"series"`
	SeriesPeakMb float64               `json:"series_peak_mbps"`
	Interfaces   []LiveTrafficIface    `json:"client_interfaces"`
	Providers    []LiveTrafficProvider `json:"provider_interfaces"`
	Flows        []LiveTrafficFlow     `json:"flows"`
	ClientFlows  []LiveClientFlow      `json:"client_flows"`
}

// LiveTrafficIface is one client-side interface (WireGuard, AmneziaWG,
// OpenVPN, IPSec or site-to-site) on one agent.
type LiveTrafficIface struct {
	Name     string  `json:"name"`
	Agent    string  `json:"agent"`
	Protocol string  `json:"protocol"`
	Mbps     float64 `json:"mbps"`
	Active   int     `json:"active_peers"`
}

// LiveTrafficProvider is one (virtual) provider interface carrying exits.
type LiveTrafficProvider struct {
	Name  string  `json:"name"`
	Agent string  `json:"agent"`
	Mbps  float64 `json:"mbps"`
	Exits int     `json:"exits"`
	Busy  int     `json:"busy"`
}

// LiveTrafficFlow is the traffic from a client interface through an agent to
// a provider interface and exit country. Provider is "direct" for traffic not
// routed through an exit and "site_to_site" for site-to-site peers; the split
// of an interface across providers follows its clients' exit links.
type LiveTrafficFlow struct {
	Interface string  `json:"interface"`
	Agent     string  `json:"agent"`
	Provider  string  `json:"provider"`
	Country   string  `json:"country"`
	Mbps      float64 `json:"mbps"`
}

// LiveClientFlow is the traffic of one device through one client interface to
// its exit country (Country empty: direct, without an exit). Device is the
// same for the twins of a device on several agents.
type LiveClientFlow struct {
	Device    string  `json:"device"`
	Name      string  `json:"name"`
	Protocol  string  `json:"protocol"`
	Agent     string  `json:"agent"`
	Interface string  `json:"interface"`
	Country   string  `json:"country"`
	Direct    bool    `json:"direct"`
	Mbps      float64 `json:"mbps"`
}

const (
	liveFlowDirect = "direct"
	liveFlowS2S    = "site_to_site"
	liveFlowOther  = "other"
	liveMaxFlows   = 80
)

// liveRate turns cumulative counter samples into Mbit/s per series. Samples
// must be ordered by series and time. A counter reset (negative delta) or a
// single sample yields no rate.
func liveRate(samples []liveSample) map[liveSeriesKey]float64 {
	out := map[liveSeriesKey]float64{}
	for i := 0; i < len(samples); {
		j := i
		for j+1 < len(samples) && samples[j+1].Key == samples[i].Key {
			j++
		}
		// newest sample against the newest one at least liveRateMinSpan older
		// (agents report every ~4-15 s); fall back to the oldest available
		last, first := samples[j], samples[i]
		for k := j - 1; k >= i; k-- {
			if last.At.Sub(samples[k].At) >= liveRateMinSpan {
				first = samples[k]
				break
			}
		}
		dt := last.At.Sub(first.At).Seconds()
		if d := last.Bytes - first.Bytes; dt > 0 && d >= 0 {
			out[first.Key] = float64(d) * 8 / dt / 1e6
		}
		i = j + 1
	}
	return out
}

// liveSeriesPoints turns the WireGuard minute rollups into Mbit/s per minute
// and classifies them as client (only clients with an exit link, like the live
// view) or site-to-site traffic. peer_traffic_metrics_1min holds the bytes of
// each minute (a delta computed by aggregate_peer_traffic_to_1min), not a
// counter, so every sample is one minute of traffic on its own. OpenVPN and
// IPSec clients are added by addLiveExtraSeries.
func liveSeriesPoints(samples []liveSample, meta map[liveSeriesKey]livePeerMeta, links map[int64]liveShieldLink) []LiveTrafficPoint {
	type acc struct{ c, s float64 }
	byMin := map[time.Time]*acc{}
	for _, cur := range samples {
		m, ok := meta[cur.Key]
		if !ok || cur.Bytes < 0 {
			continue
		}
		a := byMin[cur.At.Truncate(time.Minute)]
		if a == nil {
			a = &acc{}
			byMin[cur.At.Truncate(time.Minute)] = a
		}
		rate := float64(cur.Bytes) * 8 / 60 / 1e6
		switch m.Kind {
		case "client":
			if _, linked := links[m.PeerID]; linked {
				a.c += rate
			}
		case "s2s":
			a.s += rate
		}
	}
	out := make([]LiveTrafficPoint, 0, len(byMin))
	for t, a := range byMin {
		out = append(out, LiveTrafficPoint{At: t, ClientMbps: round3(a.c), S2SMbps: round3(a.s)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}

// addLiveExtraSeries adds the per-minute traffic of OpenVPN or IPSec clients
// routed through an exit to the clients line of the history. Bytes are summed
// per minute and divided by the minute, so it holds for samples once a minute
// (OpenVPN) as well as for a faster, irregular cadence (IPSec).
func addLiveExtraSeries(points []LiveTrafficPoint, samples []liveSample, links map[liveSeriesKey]liveShieldLink) []LiveTrafficPoint {
	bytes := map[time.Time]int64{}
	for i := 1; i < len(samples); i++ {
		prev, cur := samples[i-1], samples[i]
		if prev.Key != cur.Key {
			continue
		}
		if _, linked := links[cur.Key]; !linked {
			continue
		}
		if d := cur.Bytes - prev.Bytes; d >= 0 && cur.At.After(prev.At) {
			bytes[cur.At.Truncate(time.Minute)] += d
		}
	}
	if len(bytes) == 0 {
		return points
	}
	idx := make(map[time.Time]int, len(points))
	for i, p := range points {
		idx[p.At] = i
	}
	for t, b := range bytes {
		mbps := float64(b) * 8 / 60 / 1e6
		if i, ok := idx[t]; ok {
			points[i].ClientMbps = round3(points[i].ClientMbps + mbps)
			continue
		}
		idx[t] = len(points)
		points = append(points, LiveTrafficPoint{At: t, ClientMbps: round3(mbps)})
	}
	sort.Slice(points, func(i, j int) bool { return points[i].At.Before(points[j].At) })
	return points
}

func round3(v float64) float64 { return float64(int64(v*1000+0.5)) / 1000 }

// liveTrafficInput bundles everything buildLiveTraffic needs (no DB access).
type liveTrafficInput struct {
	Meta     map[liveSeriesKey]livePeerMeta
	Rates    map[liveSeriesKey]float64
	Links    map[int64]liveShieldLink
	Extra    []LiveTrafficClient // OpenVPN / IPSec clients with rates
	Series   []LiveTrafficPoint
	Generate time.Time
}

// buildLiveTraffic aggregates the classified rates into the response.
func buildLiveTraffic(in liveTrafficInput) LiveTrafficResponse {
	resp := LiveTrafficResponse{GeneratedAt: in.Generate, Series: in.Series}
	clients := map[string]*LiveTrafficClient{} // by public key: twins are one device
	clientAgentRate := map[string]float64{}
	exits := map[string]*LiveTrafficExit{}
	s2s := map[string]*LiveTrafficNamed{}
	ingress := map[string]*LiveTrafficNamed{}
	agents := map[string]float64{}
	for k, m := range in.Meta {
		rate, seen := in.Rates[k]
		if !seen {
			continue // no recent counter sample: interface down or peer unused
		}
		switch m.Kind {
		case "exit":
			addLiveExit(exits, m.Country, rate)
			resp.ExitMbps += rate
		case "s2s":
			addLiveNamed(s2s, m.Name, k.Agent, rate)
			addLiveNamed(ingress, liveProtoSiteToSite, "", rate)
			agents[k.Agent] += rate
			resp.S2SMbps += rate
		case "client":
			addLiveClient(clients, clientAgentRate, in.Links, k, m, rate)
			agents[k.Agent] += rate
		}
	}
	for _, c := range in.Extra {
		cc := c
		clients[c.Protocol+"/"+c.Agent+"/"+c.Name] = &cc
		agents[c.Agent] += c.Mbps
	}
	for k, c := range clients {
		if !c.ExitLinked {
			// only clients routed through an exit are shown (owner decision:
			// twins carrying only keepalives and direct clients add noise)
			delete(clients, k)
			continue
		}
		addLiveNamed(ingress, c.Protocol, "", c.Mbps)
		resp.ClientMbps += c.Mbps
	}
	finishLiveTraffic(&resp, clients, exits, s2s, ingress, agents)
	resp.Interfaces, resp.Providers, resp.Flows = buildLiveInterfaces(in)
	resp.ClientFlows = buildLiveClientFlows(in)
	return resp
}

// buildLiveClientFlows lists every device with traffic, largest first. A
// device without an exit is listed only above the idle rate: the unused twin
// of a device carries nothing but keepalives.
func buildLiveClientFlows(in liveTrafficInput) []LiveClientFlow {
	out := []LiveClientFlow{}
	add := func(f LiveClientFlow, rate float64) {
		f.Agent, f.Mbps = shortAgentName(f.Agent), round3(rate)
		if f.Mbps <= 0 || (f.Direct && rate < liveIdleMbps) {
			return
		}
		out = append(out, f)
	}
	for k, m := range in.Meta {
		rate, seen := in.Rates[k]
		if !seen || m.Kind != "client" {
			continue
		}
		l, linked := in.Links[m.PeerID]
		add(LiveClientFlow{Device: k.Key, Name: m.Name, Protocol: m.Protocol, Agent: k.Agent, Interface: k.Iface,
			Country: l.Country, Direct: !linked}, rate)
	}
	for _, c := range in.Extra {
		add(LiveClientFlow{Device: c.Protocol + "/" + c.Agent + "/" + c.Name, Name: c.Name, Protocol: c.Protocol, Agent: c.Agent,
			Interface: c.Interface, Country: c.ExitCC, Direct: !c.ExitLinked}, c.Mbps)
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Mbps != out[b].Mbps {
			return out[a].Mbps > out[b].Mbps
		}
		return out[a].Name+out[a].Agent+out[a].Interface < out[b].Name+out[b].Agent+out[b].Interface
	})
	if len(out) > liveMaxFlows {
		out = out[:liveMaxFlows]
	}
	return out
}

type liveExitRef struct{ agent, name string }

// buildLiveInterfaces aggregates the counter series per client interface and
// per provider interface and derives the flows between them.
func buildLiveInterfaces(in liveTrafficInput) ([]LiveTrafficIface, []LiveTrafficProvider, []LiveTrafficFlow) {
	ifaces := map[string]*LiveTrafficIface{}
	providers := map[string]*LiveTrafficProvider{}
	flows := map[LiveTrafficFlow]float64{} // key with Mbps zero
	exitIdx := map[liveExitRef]livePeerMeta{}
	for k, m := range in.Meta {
		if m.Kind == "exit" {
			exitIdx[liveExitRef{k.Agent, m.Name}] = m
		}
	}
	for k, m := range in.Meta {
		rate, seen := in.Rates[k]
		if !seen {
			continue
		}
		switch m.Kind {
		case "exit":
			addLiveProvider(providers, shortAgentName(k.Agent), m.Provider, rate)
		case "s2s", "client":
			addLiveIface(ifaces, shortAgentName(k.Agent), k.Iface, m.Protocol, rate)
			f := LiveTrafficFlow{Interface: k.Iface, Agent: shortAgentName(k.Agent), Provider: liveFlowDirect}
			if m.Kind == "s2s" {
				f.Provider = liveFlowS2S
			} else if l, ok := in.Links[m.PeerID]; ok {
				f.Provider, f.Country = liveFlowOther, l.Country
				if e, ok := exitIdx[liveExitRef{k.Agent, l.ExitName}]; ok {
					f.Provider, f.Country = e.Provider, e.Country
				}
			}
			flows[f] += rate
		}
	}
	for _, c := range in.Extra {
		addLiveIface(ifaces, shortAgentName(c.Agent), c.Interface, c.Protocol, c.Mbps)
		f := LiveTrafficFlow{Interface: c.Interface, Agent: shortAgentName(c.Agent), Provider: liveFlowDirect}
		if c.ExitLinked {
			f.Provider, f.Country = liveFlowOther, c.ExitCC
			if e, ok := exitIdx[liveExitRef{c.Agent, c.Exit}]; ok {
				f.Provider, f.Country = e.Provider, e.Country
			}
		}
		flows[f] += c.Mbps
	}
	return sortedLiveIfaces(ifaces), sortedLiveProviders(providers), sortedLiveFlows(flows)
}

func addLiveIface(m map[string]*LiveTrafficIface, agent, name, proto string, rate float64) {
	i := m[agent+"/"+name]
	if i == nil {
		i = &LiveTrafficIface{Name: name, Agent: agent, Protocol: proto}
		m[agent+"/"+name] = i
	}
	i.Mbps += rate
	if rate >= liveIdleMbps {
		i.Active++
	}
}

func addLiveProvider(m map[string]*LiveTrafficProvider, agent, name string, rate float64) {
	p := m[agent+"/"+name]
	if p == nil {
		p = &LiveTrafficProvider{Name: name, Agent: agent}
		m[agent+"/"+name] = p
	}
	p.Mbps += rate
	p.Exits++
	if rate >= liveIdleMbps {
		p.Busy++
	}
}

func sortedLiveIfaces(m map[string]*LiveTrafficIface) []LiveTrafficIface {
	out := make([]LiveTrafficIface, 0, len(m))
	for _, i := range m {
		i.Mbps = round3(i.Mbps)
		out = append(out, *i)
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Mbps != out[b].Mbps {
			return out[a].Mbps > out[b].Mbps
		}
		return out[a].Agent+out[a].Name < out[b].Agent+out[b].Name
	})
	return out
}

func sortedLiveProviders(m map[string]*LiveTrafficProvider) []LiveTrafficProvider {
	out := make([]LiveTrafficProvider, 0, len(m))
	for _, p := range m {
		p.Mbps = round3(p.Mbps)
		out = append(out, *p)
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Mbps != out[b].Mbps {
			return out[a].Mbps > out[b].Mbps
		}
		return out[a].Agent+out[a].Name < out[b].Agent+out[b].Name
	})
	return out
}

// sortedLiveFlows drops idle flows and returns the largest first. A flow
// that rounds to 0 Mbit/s is idle too: the funnel draws nothing for it.
func sortedLiveFlows(m map[LiveTrafficFlow]float64) []LiveTrafficFlow {
	out := make([]LiveTrafficFlow, 0, len(m))
	for f, v := range m {
		f.Mbps = round3(v)
		if f.Mbps <= 0 {
			continue
		}
		out = append(out, f)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Mbps > out[b].Mbps })
	if len(out) > liveMaxFlows {
		out = out[:liveMaxFlows]
	}
	return out
}

func addLiveExit(exits map[string]*LiveTrafficExit, cc string, rate float64) {
	if cc == "" {
		cc = "??"
	}
	e := exits[cc]
	if e == nil {
		e = &LiveTrafficExit{Country: cc}
		exits[cc] = e
	}
	e.Mbps += rate
	e.Exits++
	if rate >= liveIdleMbps {
		e.Busy++
	}
}

func addLiveNamed(m map[string]*LiveTrafficNamed, name, agent string, rate float64) {
	n := m[name]
	if n == nil {
		n = &LiveTrafficNamed{Name: name, Agent: agent}
		m[name] = n
	}
	n.Mbps += rate
	n.Count++
}

// addLiveClient merges twin series (same key on several agents) into one
// device; the agent carrying most of its traffic names it.
func addLiveClient(clients map[string]*LiveTrafficClient, agentRate map[string]float64,
	links map[int64]liveShieldLink, k liveSeriesKey, m livePeerMeta, rate float64) {
	c := clients[k.Key]
	if c == nil {
		c = &LiveTrafficClient{Name: m.Name, Protocol: m.Protocol, Agent: k.Agent, Interface: k.Iface}
		clients[k.Key] = c
		agentRate[k.Key] = -1
	}
	c.Mbps += rate
	if rate > agentRate[k.Key] {
		agentRate[k.Key] = rate
		c.Agent, c.Interface = k.Agent, k.Iface
	}
	if l, ok := links[m.PeerID]; ok && (!c.ExitLinked || rate > 0) {
		c.Exit, c.ExitCC, c.ExitLinked = l.ExitName, l.Country, true
	}
}

func finishLiveTraffic(resp *LiveTrafficResponse, clients map[string]*LiveTrafficClient,
	exits map[string]*LiveTrafficExit, s2s, ingress map[string]*LiveTrafficNamed, agents map[string]float64) {
	resp.Clients, resp.Exits, resp.Agents = []LiveTrafficClient{}, []LiveTrafficExit{}, []LiveTrafficNamed{}
	if resp.Series == nil {
		resp.Series = []LiveTrafficPoint{}
	}
	for _, c := range clients {
		c.Mbps = round3(c.Mbps)
		c.Agent = shortAgentName(c.Agent)
		if c.Mbps > 0 {
			resp.ClientCount++
			resp.Clients = append(resp.Clients, *c)
		}
	}
	sort.Slice(resp.Clients, func(i, j int) bool { return resp.Clients[i].Mbps > resp.Clients[j].Mbps })
	if len(resp.Clients) > liveMaxClients {
		resp.Clients = resp.Clients[:liveMaxClients]
	}
	for _, e := range exits {
		e.Mbps = round3(e.Mbps)
		resp.ExitCount += e.Exits
		resp.ExitBusy += e.Busy
		resp.Exits = append(resp.Exits, *e)
	}
	sort.Slice(resp.Exits, func(i, j int) bool { return resp.Exits[i].Mbps > resp.Exits[j].Mbps })
	if len(resp.Exits) > liveMaxExitCountry {
		resp.Exits = resp.Exits[:liveMaxExitCountry]
	}
	resp.SiteToSite = sortedNamed(s2s)
	for _, p := range []string{liveProtoWireGuard, liveProtoAmneziaWG, liveProtoIPSec, liveProtoOpenVPN, liveProtoSiteToSite} {
		n := LiveTrafficNamed{Name: p}
		if v := ingress[p]; v != nil {
			n.Mbps, n.Count = round3(v.Mbps), v.Count
		}
		resp.Ingress = append(resp.Ingress, n)
	}
	for a, v := range agents {
		resp.Agents = append(resp.Agents, LiveTrafficNamed{Name: shortAgentName(a), Mbps: round3(v)})
	}
	sort.Slice(resp.Agents, func(i, j int) bool { return resp.Agents[i].Mbps > resp.Agents[j].Mbps })
	resp.ClientMbps, resp.S2SMbps, resp.ExitMbps = round3(resp.ClientMbps), round3(resp.S2SMbps), round3(resp.ExitMbps)
	for _, p := range resp.Series {
		if p.ClientMbps > resp.SeriesPeakMb {
			resp.SeriesPeakMb = p.ClientMbps
		}
	}
}

func sortedNamed(m map[string]*LiveTrafficNamed) []LiveTrafficNamed {
	out := make([]LiveTrafficNamed, 0, len(m))
	for _, n := range m {
		n.Mbps = round3(n.Mbps)
		n.Agent = shortAgentName(n.Agent)
		out = append(out, *n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Mbps > out[j].Mbps })
	return out
}

// ---- DB loaders ----

// loadLivePeerMeta classifies every WireGuard/AmneziaWG counter series.
// Client and site-to-site series are keyed by their interface; exits are
// namespaced interfaces named after the exit peer.
func loadLivePeerMeta(ctx context.Context, db *sql.DB) (map[liveSeriesKey]livePeerMeta, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT i.agent_id, i.interface_name, COALESCE(i.interface_role,''), COALESCE(i.obfuscation_enabled,false),
		       p.public_key, COALESCE(p.peer_name,''), p.id,
		       COALESCE(NULLIF(p.provider_country_code,''), p.country_code, '')
		FROM wireguard_peers p JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE i.interface_role IN ('overlay_clients','server','routing','overlay_providers')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	meta := map[liveSeriesKey]livePeerMeta{}
	for rows.Next() {
		var agent, iface, role, key, name, cc string
		var obf bool
		var id int64
		if err := rows.Scan(&agent, &iface, &role, &obf, &key, &name, &id, &cc); err != nil {
			return nil, err
		}
		switch role {
		case "overlay_providers":
			meta[liveSeriesKey{agent, name, key}] = livePeerMeta{Kind: "exit", Name: name, Country: strings.ToUpper(cc), Provider: iface, PeerID: id}
		case "routing":
			meta[liveSeriesKey{agent, iface, key}] = livePeerMeta{Kind: "s2s", Name: name, Protocol: liveProtoSiteToSite, PeerID: id}
		default:
			proto := liveProtoWireGuard
			if obf {
				proto = liveProtoAmneziaWG
			}
			meta[liveSeriesKey{agent, iface, key}] = livePeerMeta{Kind: "client", Name: name, Protocol: proto, PeerID: id}
		}
	}
	return meta, rows.Err()
}

// loadLiveSamples reads ordered counter samples of a table since a cutoff.
func loadLiveSamples(ctx context.Context, db *sql.DB, query string, since time.Time) ([]liveSample, error) {
	rows, err := db.QueryContext(ctx, query, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []liveSample
	for rows.Next() {
		var s liveSample
		if err := rows.Scan(&s.Key.Agent, &s.Key.Iface, &s.Key.Key, &s.At, &s.Bytes); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

const (
	liveRawSamplesSQL = `SELECT agent_id, interface_name, peer_public_key, "timestamp", rx_bytes + tx_bytes
		FROM peer_traffic_metrics WHERE "timestamp" > $1
		ORDER BY agent_id, interface_name, peer_public_key, "timestamp"`
	liveMinuteSamplesSQL = `SELECT agent_id, interface_name, peer_public_key, "time", rx_bytes + tx_bytes
		FROM peer_traffic_metrics_1min WHERE "time" > $1
		ORDER BY agent_id, interface_name, peer_public_key, "time"`
	liveOpenVPNSamplesSQL = `SELECT agent_id, interface_name, common_name, "time", bytes_received + bytes_sent
		FROM openvpn_traffic_timeseries WHERE "time" > $1 AND is_connected
		ORDER BY agent_id, interface_name, common_name, "time"`
	liveIPSecSamplesSQL = `SELECT agent_id, interface_name, remote_id, "time", COALESCE(bytes_in,0) + COALESCE(bytes_out,0)
		FROM ipsec_traffic_timeseries WHERE "time" > $1 AND is_connected AND remote_id IS NOT NULL
		ORDER BY agent_id, interface_name, remote_id, "time"`
)

// loadLiveShieldLinks returns the active client -> exit links by client peer id.
// It does not use v_active_shields: that view is for the map and leaves out
// devices without a known location.
func loadLiveShieldLinks(ctx context.Context, db *sql.DB) (map[int64]liveShieldLink, error) {
	rows, err := db.QueryContext(ctx, `SELECT s.peer_id, COALESCE(s.exit_peer_name,''),
			COALESCE(NULLIF(TRIM(s.exit_country_code),''), p.provider_country_code, '')
		FROM overlay_shield_connections s LEFT JOIN wireguard_peers p ON p.id = s.exit_peer_id
		WHERE s.connection_status = 'active' AND s.updated_at > NOW() - INTERVAL '5 minutes'
		ORDER BY s.updated_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]liveShieldLink{}
	for rows.Next() {
		var id int64
		var l liveShieldLink
		if err := rows.Scan(&id, &l.ExitName, &l.Country); err != nil {
			return nil, err
		}
		l.Country = strings.ToUpper(l.Country)
		out[id] = l
	}
	return out, rows.Err()
}

// liveOpenVPNClients turns OpenVPN counter samples into client rates.
func liveOpenVPNClients(samples []liveSample, links map[liveSeriesKey]liveShieldLink) []LiveTrafficClient {
	var out []LiveTrafficClient
	for k, r := range liveRate(samples) {
		c := LiveTrafficClient{Name: k.Key, Agent: k.Agent, Interface: k.Iface, Protocol: liveProtoOpenVPN, Mbps: round3(r)}
		if l, ok := links[k]; ok {
			c.Exit, c.ExitCC, c.ExitLinked = l.ExitName, l.Country, true
		}
		out = append(out, c)
	}
	return out
}

// loadLiveIPSecExitLinks returns the WireGuard exit of every IPSec connection
// on a shielded interface, keyed like its counter series (agent, interface,
// remote id), for the history; the live view joins the rule directly.
func loadLiveIPSecExitLinks(ctx context.Context, db *sql.DB) (map[liveSeriesKey]liveShieldLink, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT i.agent_id, i.interface_name, c.remote_id,
		       COALESCE(p.peer_name,''), COALESCE(NULLIF(p.provider_country_code,''), p.country_code, '')
		FROM peer_routing_rules r
		JOIN ipsec_connections c ON c.id = r.ipsec_connection_id
		JOIN ipsec_interfaces i ON i.id = c.interface_id
		JOIN wireguard_peers p ON p.id = r.routing_provider_peer_id
		WHERE r.client_protocol = 'ipsec' AND r.enabled AND c.remote_id IS NOT NULL
		  AND i.overlay_provider_interface_id IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[liveSeriesKey]liveShieldLink{}
	for rows.Next() {
		var k liveSeriesKey
		var l liveShieldLink
		if err := rows.Scan(&k.Agent, &k.Iface, &k.Key, &l.ExitName, &l.Country); err != nil {
			return nil, err
		}
		l.Country = strings.ToUpper(l.Country)
		out[k] = l
	}
	return out, rows.Err()
}

// loadLiveOpenVPNExitLinks returns the WireGuard exit of every OpenVPN client
// on a shielded interface, keyed like its counter series (agent, interface,
// common name). The exit comes from the client's routing rule, which the
// gateway updates whenever it selects an exit for that client. A client is
// matched by its name and by its certificate CN, since the counters carry the
// OpenVPN common name.
func loadLiveOpenVPNExitLinks(ctx context.Context, db *sql.DB) (map[liveSeriesKey]liveShieldLink, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT i.agent_id, i.interface_name, COALESCE(c.client_name,''), COALESCE(c.certificate_cn,''),
		       COALESCE(p.peer_name,''), COALESCE(NULLIF(p.provider_country_code,''), p.country_code, '')
		FROM peer_routing_rules r
		JOIN openvpn_clients c ON c.id = r.openvpn_client_id
		JOIN openvpn_interfaces i ON i.id = c.interface_id
		JOIN wireguard_peers p ON p.id = r.routing_provider_peer_id
		WHERE r.client_protocol = 'openvpn' AND r.enabled
		  AND i.overlay_provider_interface_id IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[liveSeriesKey]liveShieldLink{}
	for rows.Next() {
		var agent, iface, name, cn string
		var l liveShieldLink
		if err := rows.Scan(&agent, &iface, &name, &cn, &l.ExitName, &l.Country); err != nil {
			return nil, err
		}
		l.Country = strings.ToUpper(l.Country)
		for _, k := range []string{name, cn} {
			if k != "" {
				out[liveSeriesKey{agent, iface, k}] = l
			}
		}
	}
	return out, rows.Err()
}
