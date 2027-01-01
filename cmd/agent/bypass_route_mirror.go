package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// bypassMirrorProto marks the routes the agent copies from the main table into
// the bypass table. Others add routes there too (ensureBypassRouteIPv4/IPv6,
// the kernel), so only a marked route may be removed when its original is gone.
const bypassMirrorProto = "220"

// bypassRoute is a listed route: the destination, and the rest of the line
// without what differs between a route and its copy.
type bypassRoute struct {
	dest     string
	path     []string
	mirrored bool // made by this mirror
}

func (r bypassRoute) same(other bypassRoute) bool {
	return strings.Join(r.path, " ") == strings.Join(other.path, " ")
}

// metric is the priority of the route; a route with another one is not replaced
// by "ip route replace" but stands next to it.
func (r bypassRoute) metric() string {
	for i, field := range r.path {
		if field == "metric" && i+1 < len(r.path) {
			return r.path[i+1]
		}
	}
	return ""
}

func parseBypassRoute(line string) (bypassRoute, bool) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return bypassRoute{}, false
	}
	route := bypassRoute{dest: fields[0]}
	fields = withoutRouteLifetime(fields[1:])
	switch route.dest {
	case "unreachable", "blackhole", "prohibit": // "unreachable fd00::/8 dev lo"
		if len(fields) > 0 {
			route.dest += " " + fields[0]
			fields = fields[1:]
		}
	}
	for i := 0; i < len(fields); i++ {
		if fields[i] == "proto" && i+1 < len(fields) {
			i++
			route.mirrored = fields[i] == bypassMirrorProto
			continue
		}
		route.path = append(route.path, fields[i])
	}
	return route, true
}

// syncRoutingInterfaceRoutesFamily makes the bypass table follow the main table
// for one family ("4" or "6"): it copies every route but the default ones,
// corrects a copy whose way has changed and removes one whose original is gone.
//
// A bypass network reachable via any path (a site-to-site link, an overlay exit,
// OpenVPN, ...) must be in the bypass table, otherwise the rule "from <client> to
// <net> lookup 50" finds no route and the traffic dead-ends. A copy that stayed
// behind sent it into a tunnel that no longer leads there.
//
// Returns the number of routes written and a description of each that could not be.
func (w *WebSocketAgent) syncRoutingInterfaceRoutesFamily(family string) (int, []string) {
	table := strconv.Itoa(bypassRoutingTable)
	mainOutput, err := execCommand("ip", "-"+family, "route", "show", "table", "main").Output()
	if err != nil {
		logger.Warning("Failed to get main routing table (v%s) for sync: %v", family, err)
		return 0, []string{fmt.Sprintf("IPv%s: ip route show table main failed: %v", family, err)}
	}
	// An error means that the table does not exist yet.
	bypassOutput, _ := execCommand("ip", "-"+family, "route", "show", "table", table).Output()
	copies := map[string][]bypassRoute{}
	for _, line := range strings.Split(string(bypassOutput), "\n") {
		if route, ok := parseBypassRoute(line); ok {
			copies[route.dest] = append(copies[route.dest], route)
		}
	}

	change := func(verb string, route bypassRoute) error {
		args := append([]string{"-" + family, "route", verb}, strings.Fields(route.dest)...)
		args = append(args, route.path...)
		args = append(args, "proto", bypassMirrorProto, "table", table)
		if out, err := execCommand("ip", args...).CombinedOutput(); err != nil { // #nosec G204 -- fields of a listed route
			return fmt.Errorf("IPv%s %s: %w (%s)", family, route.dest, err, strings.TrimSpace(string(out)))
		}
		return nil
	}

	synced, removed := 0, 0
	failures := []string{}
	known := map[string]bool{}
	for _, line := range strings.Split(string(mainOutput), "\n") {
		route, ok := parseBypassRoute(line)
		// The bypass table must never carry a default route: a bypass client
		// reaches the known networks through it, nothing else.
		if !ok || route.dest == "default" || known[route.dest] {
			continue
		}
		// Of several routes to a network the first one listed is in use.
		known[route.dest] = true
		// Link-local noise. And a device that is down ("linkdown", e.g. an unused
		// docker0): nothing is reachable there, and ip refuses the flag on add.
		if strings.Contains(line, "169.254.") || strings.Contains(line, "linkdown") {
			continue
		}
		current := false
		for _, have := range copies[route.dest] {
			current = current || have.mirrored && have.same(route)
		}
		if !current {
			if err := change("replace", route); err != nil {
				failures = append(failures, err.Error())
				continue
			}
			synced++
			logger.Debug("Synced route to bypass table %s: %s", table, line)
		}
		for _, have := range copies[route.dest] {
			if have.mirrored && have.metric() != route.metric() {
				if err := change("del", have); err != nil {
					logger.Debug("Former route not removed from the bypass table: %v", err)
				}
			}
		}
	}

	// Without a single route in the main table the listing is not to be trusted.
	if len(known) > 0 {
		for dest, routes := range copies {
			if known[dest] {
				continue
			}
			for _, route := range routes {
				if !route.mirrored {
					continue
				}
				if err := change("del", route); err != nil {
					logger.Debug("Stale route not removed from the bypass table: %v", err)
					continue
				}
				removed++
			}
		}
	}
	if synced+removed > 0 {
		logger.Info("Bypass table %s (IPv%s): %d routes synced, %d stale routes removed", table, family, synced, removed)
	}
	return synced, failures
}
