package main

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// portForwardRecheckInterval is how often a site looks again at forwards that
// failed or need attention, for example because an interface was not up yet.
const portForwardRecheckInterval = time.Minute

// pfRuntime holds what the gateway last asked for and what became of it. The
// lock also keeps two syncs, or a sync and the recheck, from mixing their rules.
var pfRuntime struct {
	mu       sync.Mutex
	revision int64
	desired  []portForwardSpec
	returns  []portForwardReturn
	report   *portForwardApplyReport
	checking bool
}

// startPortForwardRecheck starts the recheck once. The caller holds pfRuntime.mu.
func (w *WebSocketAgent) startPortForwardRecheck() {
	if pfRuntime.checking || testing.Testing() {
		return
	}
	pfRuntime.checking = true
	go func() {
		for range time.Tick(portForwardRecheckInterval) {
			w.recheckPortForwards()
		}
	}()
}

// recheckPortForwards tries the failed forwards again and looks whether the
// notes still hold. The gateway hears of it only if something changed.
func (w *WebSocketAgent) recheckPortForwards() {
	pfRuntime.mu.Lock()
	defer pfRuntime.mu.Unlock()
	last := pfRuntime.report
	if last == nil || len(pfRuntime.desired)+len(pfRuntime.returns) == 0 {
		return
	}
	report := newPortForwardApplyReport()
	changed := false
	tunnels := w.applyPortForwardTunnels(pfRuntime.desired, pfRuntime.returns)
	for _, ret := range pfRuntime.returns {
		w.applyPortForwardReturn(ret, tunnels, report)
	}
	for _, fw := range pfRuntime.desired {
		fw.tunnelErrors = tunnels
		switch {
		case last.hasFailed(fw.ID):
			changed = w.applyPortForward(fw, report) || changed
		case last.hasApplied(fw.ID):
			report.markApplied(fw.ID)
		}
	}
	for _, skipped := range last.skipped {
		id, _ := skipped["id"].(int)
		reason, _ := skipped["reason"].(string)
		report.markSkipped(id, reason)
	}
	if changed {
		w.persistIPTablesRules()
	}
	w.addPortForwardNotes(pfRuntime.desired, report)
	if reflect.DeepEqual(last.failed, report.failed) && reflect.DeepEqual(last.notes, report.notes) {
		return
	}
	pfRuntime.report = report
	w.sendPortForwardSyncResponse(report)
}

// addPortForwardNotes adds what is likely to keep an applied forward from
// working, although every rule is in place.
func (w *WebSocketAgent) addPortForwardNotes(desired []portForwardSpec, report *portForwardApplyReport) {
	for _, fw := range desired {
		if !report.hasApplied(fw.ID) {
			continue
		}
		if note := w.portForwardNote(fw); note != "" {
			report.notes = append(report.notes, map[string]interface{}{"id": fw.ID, "reason": note})
		}
	}
}

func (w *WebSocketAgent) portForwardNote(fw portForwardSpec) string {
	if isLocalIP(fw.DestIP) {
		return ""
	}
	dev := pfRouteDevice(fw.DestIP)
	switch {
	case dev == "":
		return fmt.Sprintf("this site has no route to %s", fw.DestIP)
	case fw.PreserveSource:
		if _, ok := fw.tunnelFor(fw.DestIP); !ok && dev == fw.WGInterface {
			return fmt.Sprintf("%s is not at a connected site; its replies only come back if it sends all its traffic through this site", fw.DestIP)
		}
	case dev != fw.WGInterface:
		return fmt.Sprintf("%s is reached through %s, not through %s, so replies may not come back",
			fw.DestIP, dev, fw.WGInterface)
	}
	if name, _ := pfLocalListener(fw.Protocol, fw.ListenPort); name != "" {
		return fmt.Sprintf("%s on this host uses port %d too and is no longer reachable from outside", name, fw.ListenPort)
	}
	return ""
}

// pfRouteDevice returns the interface the host reaches an address through.
func pfRouteDevice(ip string) string {
	args := []string{"route", "get", ip}
	if isIPv6(ip) {
		args = append([]string{"-6"}, args...)
	}
	out, err := execCommand("ip", args...).Output() // #nosec G204 -- validated address
	if err != nil {
		return ""
	}
	return wordAfter(string(out), "dev")
}

// pfLocalListener returns which program of this host listens on a port for
// connections from outside ("" if none), and whether that is the SSH server.
// systemd counts as one: it holds the port of a socket-activated SSH server.
func pfLocalListener(protocol string, port int) (string, bool) {
	flags := "-Hlnpt"
	if protocol == "udp" {
		flags = "-Hlnpu"
	}
	out, err := execCommand("ss", flags).Output() // #nosec G204 -- fixed arguments
	if err != nil {
		return "", false
	}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		local := fields[3]
		colon := strings.LastIndex(local, ":")
		if colon < 0 || local[colon+1:] != strconv.Itoa(port) ||
			strings.HasPrefix(local, "127.") || strings.HasPrefix(local, "[::1]") {
			continue
		}
		name := "a service"
		if parts := strings.SplitN(line, `(("`, 2); len(parts) == 2 {
			name = strings.SplitN(parts[1], `"`, 2)[0]
		}
		return name, protocol == "tcp" && (name == "sshd" || name == "systemd")
	}
	return "", false
}

// pfSourcesFor returns the allowlist entries of one address family. An empty
// allowlist lets everybody in and yields one empty entry; false means that the
// allowlist is there but lets nobody of this family in.
func pfSourcesFor(allowlist string, v6 bool) ([]string, bool) {
	if strings.TrimSpace(allowlist) == "" {
		return []string{""}, true
	}
	var sources []string
	for _, source := range strings.Split(allowlist, ",") {
		if source = strings.TrimSpace(source); source != "" && isIPv6(source) == v6 {
			sources = append(sources, source)
		}
	}
	return sources, len(sources) > 0
}

// pfConnection is what a forward lets through, read from its DNAT rule.
type pfConnection struct {
	v6                             bool
	protocol, port, source, target string
}

// pfPublished reads what a forward currently lets through.
func (w *WebSocketAgent) pfPublished(id int) map[pfConnection]bool {
	found := map[pfConnection]bool{}
	for _, v6 := range []bool{false, true} {
		for _, line := range w.pfListChain(pfIptablesBin(v6), "nat", portForwardNatChain) {
			if lineID, ok := parsePortForwardTagID(line); !ok || lineID != id {
				continue
			}
			target := wordAfter(line, "--to-destination")
			if colon := strings.LastIndex(target, ":"); colon > 0 {
				target = strings.Trim(target[:colon], "[]")
			}
			if target == "" {
				continue
			}
			found[pfConnection{v6: v6, protocol: wordAfter(line, "-p"), port: wordAfter(line, "--dport"),
				source: wordAfter(line, "-s"), target: target}] = true
		}
	}
	return found
}

// pfEndConnections ends the open connections of everything that was published
// before and is not any more. Removing the rules alone leaves them running.
func (w *WebSocketAgent) pfEndConnections(before, after map[pfConnection]bool) {
	for c := range before {
		if after[c] {
			continue
		}
		args := []string{"-D", "-p", c.protocol, "--orig-port-dst", c.port, "--reply-src", c.target}
		if c.v6 {
			args = append(args, "-f", "ipv6")
		}
		// conntrack also fails when there was no such connection.
		if err := execCommand("conntrack", args...).Run(); err == nil { // #nosec G204 -- read from our own rule
			logger.Info("Ended the open connections of the removed port-forward %s/%s to %s", c.protocol, c.port, c.target)
		}
	}
}
