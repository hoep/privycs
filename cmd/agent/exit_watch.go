package main

import (
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// The periodic report checks every exit and comes once a minute or less often,
// so a device sat on a dead exit for up to that long. Exits that devices use are
// therefore checked every few seconds. One lost connection says nothing, so an
// exit counts as failed only when the checks repeated right after it fail too.
const (
	exitWatchInterval = 10 * time.Second
	exitCheckAddress  = "1.1.1.1:443"
	exitCheckRepeats  = 2
)

// These checks run in a process of their own. The shared one works through its
// queue one by one, which takes a minute on a site with a hundred exits.
var exitWatchChecker = &NSCheckerClient{}

// Variables, so that tests need neither the wait nor a namespace.
var (
	exitCheckPause = time.Second
	exitProbe      = func(namespaces []string) map[string]float64 {
		return exitWatchChecker.BatchCheck(namespaces, exitCheckAddress, 3*time.Second)
	}
	siteOnline = func() bool {
		conn, err := net.DialTimeout("tcp", exitCheckAddress, 3*time.Second)
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	}
	defaultRoutes = func() (string, error) {
		out, err := execCommand("ip", "-4", "route", "show", "table", "all", "exact", "0.0.0.0/0").Output()
		return string(out), err
	}
	vethLinks = func() (string, error) {
		out, err := execCommand("ip", "-o", "link", "show", "type", "veth").Output()
		return string(out), err
	}
)

// unreachableNow returns the namespaces whose check fails. A namespace without
// an answer (the checking process ended) is not known to fail and is left out.
func unreachableNow(namespaces []string) []string {
	if len(namespaces) == 0 {
		return nil
	}
	results := exitProbe(namespaces)
	var failed []string
	for _, ns := range namespaces {
		if latency, known := results[ns]; known && latency <= 0 {
			failed = append(failed, ns)
		}
	}
	return failed
}

// stillUnreachable repeats the check of namespaces that have just failed and
// returns those that fail every time.
func stillUnreachable(failed []string) map[string]bool {
	for i := 0; i < exitCheckRepeats && len(failed) > 0; i++ {
		time.Sleep(exitCheckPause)
		failed = unreachableNow(failed)
	}
	result := make(map[string]bool, len(failed))
	for _, ns := range failed {
		result[ns] = true
	}
	return result
}

// vethsWithDefaultRoute returns the exit devices that a routing table sends its
// traffic to. Every device of a shield has such a table, so do domain rules.
func vethsWithDefaultRoute(routes string) map[string]bool {
	used := make(map[string]bool)
	for _, line := range strings.Split(routes, "\n") {
		fields := strings.Fields(line)
		for i := 0; i+1 < len(fields); i++ {
			if fields[i] == "dev" && strings.HasPrefix(fields[i+1], "v0-") {
				used[fields[i+1]] = true
			}
		}
	}
	return used
}

// exitsInUse returns the exits of this site that carry devices, by namespace.
// They are read from the system: the stored list gets a new exit only with the
// next sync, and until then nobody would notice that it has failed.
func exitsInUse() (map[string]PeerHealthEntry, error) {
	routes, err := defaultRoutes()
	if err != nil {
		return nil, err
	}
	links, err := vethLinks()
	if err != nil {
		return nil, err
	}
	used := vethsWithDefaultRoute(routes)
	exits := make(map[string]PeerHealthEntry)
	for _, line := range strings.Split(links, "\n") {
		veth, namespace := vethAndNamespace(line)
		if !used[veth] || !strings.HasPrefix(namespace, namespacePrefix) {
			continue
		}
		kind, number := "wireguard", strings.TrimPrefix(veth, "v0-")
		if strings.HasPrefix(number, "ovpn-") {
			kind, number = "openvpn", strings.TrimPrefix(number, "ovpn-")
		}
		id, err := strconv.Atoi(number)
		if err != nil {
			continue
		}
		exits[namespace] = PeerHealthEntry{
			PeerName: strings.TrimPrefix(namespace, namespacePrefix), PeerID: id,
			Namespace: namespace, ExitType: kind, HealthStatus: "offline", NamespaceUp: true,
		}
	}
	return exits, nil
}

// vethAndNamespace reads a line of "ip -o link show type veth": the device and
// the namespace its other end is in, "7: v0-12@if6: <...> ... link-netns ns-X".
func vethAndNamespace(line string) (veth, namespace string) {
	fields := strings.Fields(line)
	for i := range fields {
		if i == 1 {
			veth, _, _ = strings.Cut(fields[i], "@")
		}
		if fields[i] == "link-netns" && i+1 < len(fields) {
			namespace = fields[i+1]
		}
	}
	return veth, namespace
}

// watchLoop checks the exits in use until the reporter stops.
func (r *PeerHealthReporter) watchLoop() {
	ticker := time.NewTicker(exitWatchInterval)
	defer ticker.Stop()
	for {
		select {
		case <-r.stopCh:
			return
		case <-ticker.C:
			r.watchExitsInUse()
		}
	}
}

// watchExitsInUse reports exits in use that have stopped carrying traffic. Each
// failure is reported once; the periodic report says when the exit is back.
func (r *PeerHealthReporter) watchExitsInUse() {
	exits, err := exitsInUse()
	if err != nil {
		logger.Warning("[ExitWatch] Exits in use not known: %v", err)
		return
	}
	var namespaces []string
	for ns := range exits {
		if !r.isReportedDown(ns) {
			namespaces = append(namespaces, ns)
		}
	}
	down := stillUnreachable(unreachableNow(namespaces))
	if len(down) == 0 {
		return
	}
	if !siteOnline() {
		// No exit can work now, moving devices between them would not help.
		logger.Warning("[ExitWatch] %d exits do not answer, but the site itself is offline", len(down))
		return
	}
	var entries []PeerHealthEntry
	for ns := range down {
		logger.Warning("[ExitWatch] Exit %s carries no traffic, reporting it offline", exits[ns].PeerName)
		entries = append(entries, exits[ns])
		r.setReportedDown(ns, true)
	}
	r.send(entries)
}

func (r *PeerHealthReporter) isReportedDown(namespace string) bool {
	r.downMu.Lock()
	defer r.downMu.Unlock()
	return r.reportedDown[namespace]
}

func (r *PeerHealthReporter) setReportedDown(namespace string, down bool) {
	r.downMu.Lock()
	defer r.downMu.Unlock()
	if !down {
		delete(r.reportedDown, namespace)
		return
	}
	if r.reportedDown == nil {
		r.reportedDown = make(map[string]bool)
	}
	r.reportedDown[namespace] = true
}

// confirmFailures repeats the check of exits that failed in the periodic report
// and corrects those that answer after all.
func confirmFailures(entries []PeerHealthEntry) {
	var failed []string
	for _, e := range entries {
		if e.HealthStatus != "healthy" && e.NamespaceUp {
			failed = append(failed, e.Namespace)
		}
	}
	if len(failed) == 0 {
		return
	}
	time.Sleep(exitCheckPause)
	results := exitProbe(failed)
	for i := range entries {
		e := &entries[i]
		if latency := results[e.Namespace]; e.HealthStatus != "healthy" && e.NamespaceUp && latency > 0 {
			e.HealthStatus, e.IsConnected = classifyNamespaceHealth(true, e.LastHandshake)
			e.LatencyMs = latency
		}
	}
}
