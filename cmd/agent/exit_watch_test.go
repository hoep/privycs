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
	pause, probe, online, routes, links := exitCheckPause, exitProbe, siteOnline, defaultRoutes, vethLinks
	t.Cleanup(func() {
		exitCheckPause, exitProbe, siteOnline, defaultRoutes, vethLinks = pause, probe, online, routes, links
	})
	vethLinks = func() (string, error) { return watchedLinks, nil }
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
	return NewPeerHealthReporter(&WebSocketAgent{config: &GatewayClientConfig{AgentID: "a"}}, time.Hour)
}

// The devices of the exits; v0-8 carries no device, v0-9 leads nowhere known.
const watchedLinks = `6: v0-7@if5: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1280 state UP qlen 1000\    link/ether 02:00:00:00:00:01 brd ff:ff:ff:ff:ff:ff link-netns ns-VIENNA
8: v0-8@if7: <UP> mtu 1280\    link/ether 02:00:00:00:00:02 brd ff:ff:ff:ff:ff:ff link-netns ns-UNUSED
10: v0-9@if9: <UP> mtu 1280\    link/ether 02:00:00:00:00:03 brd ff:ff:ff:ff:ff:ff link-netnsid 4
12: v0-ovpn-7@if11: <UP> mtu 1280\    link/ether 02:00:00:00:00:04 brd ff:ff:ff:ff:ff:ff link-netns ns-PARIS`

const watchedRoutes = `default via 10.200.1.2 dev v0-7 table overlay_client_100
default via 10.200.1.2 dev v0-7 table overlay_client_101
default via 10.200.2.2 dev v0-ovpn-7 table xproto_client_5
default via 10.200.3.2 dev v0-9 table overlay_client_102
unreachable default table domain_route_20 metric 4294967295
default via 192.0.2.1 dev eth0`

func TestExitsInUse(t *testing.T) {
	fakeExits(t, nil)
	defaultRoutes = func() (string, error) { return watchedRoutes, nil }
	exits, err := exitsInUse()
	if err != nil {
		t.Fatal(err)
	}
	if len(exits) != 2 || exits["ns-VIENNA"].ExitType != "wireguard" || exits["ns-VIENNA"].PeerID != 7 || exits["ns-PARIS"].PeerID != 7 || exits["ns-PARIS"].ExitType != "openvpn" {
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
	defaultRoutes = func() (string, error) { return watchedRoutes, nil }
	vethLinks = func() (string, error) { return "", errors.New("no ip command") }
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
