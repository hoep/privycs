package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/hoep/privycs/pkg/logger"
)

// Traffic selectors of clients on an interface that hands out addresses.
//
// The remote selector of a client is the address it gets from the pool, which
// strongSwan calls "dynamic". With 0.0.0.0/0 instead the site routes ALL its own
// traffic into the tunnel of the first client that connects and is cut off from
// the network, itself and the gateway connection included. So a catch-all is
// never written for such an interface, no matter who asks for it.

// clientRemoteTS returns the remote selectors for a client's child SA.
// requested may be empty; interfaceTS is what the interface's own child uses.
func clientRemoteTS(requested, interfaceTS []string, handsOutAddresses bool) []string {
	ts := requested
	if len(ts) == 0 {
		ts = interfaceTS
	}
	if len(ts) == 0 {
		return []string{"dynamic"}
	}
	if !handsOutAddresses {
		return ts
	}
	out := make([]string, 0, len(ts))
	seen := map[string]bool{}
	for _, s := range ts {
		s = strings.TrimSpace(s)
		if s == "0.0.0.0/0" || s == "::/0" {
			s = "dynamic"
		}
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// swanctlValue returns the value of a "key = value" line in lines, or "".
func swanctlValue(lines []string, key string) string {
	for _, line := range lines {
		k, v, found := strings.Cut(strings.TrimSpace(line), "=")
		if found && strings.TrimSpace(k) == key {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// interfaceSelectors returns the selectors of the interface's own child and
// whether the interface hands out addresses.
func interfaceSelectors(content, connName string) (localTS, remoteTS []string, handsOutAddresses bool) {
	lines := strings.Split(content, "\n")
	list := func(v string) (out []string) {
		for _, s := range strings.Split(v, ",") {
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	if open, end, ok := findSwanctlBlockLines(lines, "connections", connName, "children", connName+"-child"); ok {
		localTS = list(swanctlValue(lines[open+1:end], "local_ts"))
		remoteTS = list(swanctlValue(lines[open+1:end], "remote_ts"))
	}
	if open, end, ok := findSwanctlBlockLines(lines, "connections", connName); ok {
		handsOutAddresses = swanctlValue(lines[open+1:end], "pools") != ""
	}
	for _, s := range remoteTS {
		handsOutAddresses = handsOutAddresses || s == "dynamic"
	}
	return localTS, remoteTS, handsOutAddresses
}

// replaceCatchAllSelectors rewrites the catch-all remote selectors in every
// connection that hands out addresses and reports how many it changed.
func replaceCatchAllSelectors(content string) (string, int) {
	lines := strings.Split(content, "\n")
	open, end, ok := findSwanctlBlockLines(lines, "connections")
	if !ok {
		return content, 0
	}
	changed := 0
	for i := open + 1; i < end; i++ {
		name, isBlock := strings.CutSuffix(strings.TrimSpace(lines[i]), "{")
		if !isBlock {
			continue
		}
		_, connEnd, ok := findSwanctlBlockInRange(lines, i, end, strings.TrimSpace(name))
		if !ok {
			break
		}
		if swanctlValue(lines[i+1:connEnd], "pools") != "" {
			for j := i + 1; j < connEnd; j++ {
				key, value, found := strings.Cut(lines[j], "=")
				if !found || strings.TrimSpace(key) != "remote_ts" {
					continue
				}
				fixed := strings.Join(clientRemoteTS(strings.Split(value, ","), nil, true), ", ")
				if fixed != strings.TrimSpace(value) {
					lines[j] = key + "= " + fixed
					changed++
				}
			}
		}
		i = connEnd
	}
	if changed == 0 {
		return content, 0
	}
	return strings.Join(lines, "\n"), changed
}

// repairIPSecClientSelectors replaces catch-all selectors that an earlier agent
// wrote for clients. Runs at start; does nothing on a site without them.
func repairIPSecClientSelectors() {
	if testing.Testing() || !fileExists("/etc/swanctl") {
		return
	}
	reload := false
	for _, suffix := range []string{ipsecConfSuffix, ipsecOffSuffix} {
		paths, _ := filepath.Glob(filepath.Join(SwanctlConfigDir, "*"+suffix))
		for _, path := range paths {
			raw, err := readFileWithSudo(path)
			if err != nil || !strings.Contains(string(raw), "managed by Privycs") {
				continue
			}
			fixed, n := replaceCatchAllSelectors(string(raw))
			if n == 0 {
				continue
			}
			if err := writeFileWithSudo(path, []byte(fixed), 0600); err != nil {
				logger.Error("IPSec: %s still sends all traffic of this site to the first client that connects, not corrected: %v", path, err)
				continue
			}
			logger.Warning("IPSec: corrected %d client selector(s) in %s that would have sent all traffic of this site into a client's tunnel", n, path)
			reload = reload || suffix == ipsecConfSuffix
		}
	}
	if reload {
		if err := loadSwanctlConfig(); err != nil {
			logger.Error("IPSec: corrected client selectors not loaded: %v", err)
		}
	}
}
