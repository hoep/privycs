package main

import (
	"errors"
	"reflect"
	"sort"
	"testing"
	"time"
)

// fakeExits answers checks from a list of rounds; the last one repeats.
func fakeExits(t *testing.T, rounds ...map[string]float64) *[][]string {
	t.Helper()
	pause, probe, online, routes := exitCheckPause, exitProbe, siteOnline, defaultRoutes
	t.Cleanup(func() { exitCheckPause, exitProbe, siteOnline, defaultRoutes = pause, probe, online, routes })
	exitCheckPause = time.Millisecond
	siteOnline = func() bool { return true }
	var asked [][]string
	exitProbe = func(namespaces []string) map[string]float64 {
		sorted := append([]string(nil), namespaces...)
		sort.Strings(sorted)
		asked = append(asked, sorted)
		return rounds[min(len(asked), len(rounds))-1]
	}
	return &asked
}

func watchedReporter() *PeerHealthReporter {
	w := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "a"}, overlayState: NewOverlayState("a"), ovpnOverlayState: NewOvpnOverlayState("a")}
	w.overlayState.SetNamespace(&OverlayNamespaceEntry{PeerName: "VIENNA", PeerID: 7, InterfaceID: 3, Autostart: true})
	w.overlayState.SetNamespace(&OverlayNamespaceEntry{PeerName: "UNUSED", PeerID: 8, Autostart: true})
	w.overlayState.SetNamespace(&OverlayNamespaceEntry{PeerName: "STOPPED", PeerID: 9, Autostart: false})
	w.ovpnOverlayState.SetExit(&OvpnOverlayExitEntry{ExitName: "PARIS", ExitID: 7, Autostart: true})
	w.peerHealthReporter = NewPeerHealthReporter(w, time.Hour)
	return w.peerHealthReporter
}

const watchedRoutes = `default via 10.200.1.2 dev v0-7 table overlay_client_100
default via 10.200.1.2 dev v0-7 table overlay_client_101
default via 10.200.2.2 dev v0-ovpn-7 table xproto_client_5
default via 10.200.3.2 dev v0-9 table overlay_client_102
unreachable default table domain_route_20 metric 4294967295
default via 192.0.2.1 dev eth0`

func TestExitsInUse(t *testing.T) {
	fakeExits(t, nil)
	defaultRoutes = func() (string, error) { return watchedRoutes, nil }
	exits, err := watchedReporter().exitsInUse()
	if err != nil {
		t.Fatal(err)
	}
	if len(exits) != 2 || exits["ns-VIENNA"].ExitType != "wireguard" || exits["ns-VIENNA"].InterfaceID != 3 || exits["ns-PARIS"].ExitType != "openvpn" {
		t.Errorf("exits in use: %+v", exits)
	}
}

func TestWatchExitsInUse(t *testing.T) {
	both := []string{"ns-PARIS", "ns-VIENNA"}
	for name, tc := range map[string]struct {
		rounds  []map[string]float64
		offline bool
		asked   [][]string
		down    bool
	}{
		"all work":            {rounds: []map[string]float64{{"ns-VIENNA": 9, "ns-PARIS": 20}}, asked: [][]string{both}},
		"one lost connection": {rounds: []map[string]float64{{"ns-VIENNA": 0, "ns-PARIS": 20}, {"ns-VIENNA": 9}}, asked: [][]string{both, {"ns-VIENNA"}}},
		"checker gone":        {rounds: []map[string]float64{{}}, asked: [][]string{both}},
		"dead":                {rounds: []map[string]float64{{"ns-VIENNA": 0, "ns-PARIS": 20}, {"ns-VIENNA": 0}}, asked: [][]string{both, {"ns-VIENNA"}, {"ns-VIENNA"}}, down: true},
		"site offline":        {rounds: []map[string]float64{{"ns-VIENNA": 0, "ns-PARIS": 0}}, offline: true, asked: [][]string{both, both, both}},
	} {
		t.Run(name, func(t *testing.T) {
			asked := fakeExits(t, tc.rounds...)
			defaultRoutes = func() (string, error) { return watchedRoutes, nil }
			siteOnline = func() bool { return !tc.offline }
			r := watchedReporter()
			r.watchExitsInUse()
			if !reflect.DeepEqual(*asked, tc.asked) {
				t.Errorf("checked %v, want %v", *asked, tc.asked)
			}
			if r.isReportedDown("ns-VIENNA") != tc.down || r.isReportedDown("ns-PARIS") {
				t.Errorf("reported down: %v", r.reportedDown)
			}
			if tc.down { // reported once, checked again after it is back
				r.watchExitsInUse()
				if last := (*asked)[len(*asked)-1]; !reflect.DeepEqual(last, []string{"ns-PARIS"}) {
					t.Errorf("checked %v after the report", last)
				}
				r.setReportedDown("ns-VIENNA", false)
				if r.isReportedDown("ns-VIENNA") {
					t.Error("still down")
				}
			}
		})
	}

	asked := fakeExits(t, map[string]float64{})
	defaultRoutes = func() (string, error) { return "", errors.New("no ip command") }
	watchedReporter().watchExitsInUse()
	if len(*asked) != 0 {
		t.Error("checked without knowing the exits in use")
	}
}

func TestConfirmFailures(t *testing.T) {
	asked := fakeExits(t, map[string]float64{"ns-A": 12, "ns-B": 0})
	entries := []PeerHealthEntry{
		{Namespace: "ns-A", HealthStatus: "offline", NamespaceUp: true},
		{Namespace: "ns-B", HealthStatus: "offline", NamespaceUp: true, IsConnected: true},
		{Namespace: "ns-C", HealthStatus: "offline"},
		{Namespace: "ns-D", HealthStatus: "healthy", NamespaceUp: true, LatencyMs: 5},
	}
	confirmFailures(entries)
	if !reflect.DeepEqual(*asked, [][]string{{"ns-A", "ns-B"}}) {
		t.Errorf("checked %v", *asked)
	}
	if e := entries[0]; e.HealthStatus != "healthy" || !e.IsConnected || e.LatencyMs != 12 {
		t.Errorf("answers after all: %+v", e)
	}
	if entries[1].HealthStatus != "offline" || entries[2].HealthStatus != "offline" || entries[3].LatencyMs != 5 {
		t.Errorf("changed: %+v", entries)
	}
	confirmFailures(entries[3:])
	if len(*asked) != 1 {
		t.Error("checked although nothing failed")
	}
}
