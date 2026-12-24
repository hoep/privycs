// Package assignedroutes keeps the kernel routes that come from route
// assignments in step with what is configured. The gateway uses it for its own
// host, the agent for its site.
//
// Every route it installs carries an owner protocol, so a route that is no
// longer assigned can be told apart from every other route and removed. Routes
// without that mark belong to the site: they are never changed or replaced. If
// the site already has a route for a destination, that route stays and the
// result says so.
package assignedroutes

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

// Owner protocols (`ip route ... proto N`). Neither number is assigned in
// iproute2's rt_protos. The gateway has its own, because an agent usually runs
// on the same host.
const (
	AgentProto   = "202"
	GatewayProto = "203"
)

const mainTable = 254

// States a route can be in after Reconcile.
const (
	StateActive  = "active"  // installed by us
	StatePresent = "present" // the site already has this very route
	StateKept    = "kept"    // the site has another route for it, which stays
	StateFailed  = "failed"
)

// Route is one route as it is assigned.
type Route struct {
	AssignmentID string `json:"assignment_id"`
	Destination  string `json:"destination_cidr"`
	Gateway      string `json:"gateway"`
	Interface    string `json:"interface_name"`
	Metric       int    `json:"metric"`
	Table        int    `json:"routing_table_id"`
}

// Result says what became of one assigned route.
type Result struct {
	AssignmentID string `json:"assignment_id"`
	Destination  string `json:"destination_cidr"`
	State        string `json:"state"`
	Detail       string `json:"detail,omitempty"`
}

// Run executes `ip` with the given arguments and returns its output.
type Run func(args ...string) (string, error)

type kernelRoute struct {
	Route
	owned bool
	v6    bool
}

func (r kernelRoute) describe() string {
	s := ""
	if r.Gateway != "" {
		s += " via " + r.Gateway
	}
	if r.Interface != "" {
		s += " on " + r.Interface
	}
	return s
}

// IsOwnerProto reports whether a route protocol marks an assigned route.
func IsOwnerProto(proto string) bool {
	return proto == AgentProto || proto == GatewayProto
}

// Reconcile brings the kernel to the assigned set and returns one result per
// assigned route, plus the number of routes it removed.
func Reconcile(run Run, proto string, assigned []Route) ([]Result, int, error) {
	owned, err := listOwned(run, proto)
	if err != nil {
		return nil, 0, err
	}

	results := make([]Result, 0, len(assigned))
	wanted := map[string]kernelRoute{} // by destination and table
	for _, a := range assigned {
		res := Result{AssignmentID: a.AssignmentID, Destination: a.Destination}
		want, err := normalise(a)
		if err != nil {
			res.State, res.Detail = StateFailed, err.Error()
			results = append(results, res)
			continue
		}
		key := want.key()
		if first, taken := wanted[key]; taken {
			// Two assignments for one destination: the first one counts.
			if first.sameAs(want) {
				res.State = StateActive
			} else {
				res.State = StateFailed
				res.Detail = "another assignment already routes this destination" + first.describe()
			}
			results = append(results, res)
			continue
		}
		res.State, res.Detail = apply(run, proto, want)
		if res.State == StateActive || res.State == StateFailed {
			// A failed route stays wanted: an older version of it that still
			// works is better than none.
			wanted[key] = want
		}
		results = append(results, res)
	}

	removed := 0
	for _, o := range owned {
		w, still := wanted[o.key()]
		if still && w.sameAs(o) {
			continue
		}
		if still && failed(results, w) {
			continue
		}
		if _, err := run(o.args("del", proto)...); err != nil {
			return results, removed, fmt.Errorf("remove route to %s: %w", o.Destination, err)
		}
		removed++
	}
	return results, removed, nil
}

func failed(results []Result, r kernelRoute) bool {
	for _, res := range results {
		if res.AssignmentID == r.AssignmentID && res.State == StateFailed {
			if d, err := parsePrefix(res.Destination); err == nil && d.String() == r.Destination {
				return true
			}
		}
	}
	return false
}

func apply(run Run, proto string, want kernelRoute) (state, detail string) {
	existing, err := listExact(run, proto, want)
	if err != nil {
		return StateFailed, err.Error()
	}
	for _, e := range existing {
		if e.owned {
			continue
		}
		if want.satisfiedBy(e) {
			return StatePresent, "the site already has this route"
		}
		return StateKept, "the site keeps its own route" + e.describe()
	}
	for _, e := range existing {
		if want.sameAs(e) {
			return StateActive, ""
		}
	}
	if _, err := run(want.args("replace", proto)...); err != nil {
		return StateFailed, err.Error()
	}
	// `ip route` returning 0 is not proof: read it back.
	existing, err = listExact(run, proto, want)
	if err != nil {
		return StateFailed, err.Error()
	}
	for _, e := range existing {
		if e.owned && want.sameAs(e) {
			return StateActive, ""
		}
	}
	return StateFailed, "the route was accepted but is not in the routing table"
}

func (r kernelRoute) key() string { return r.Destination + "@" + strconv.Itoa(r.Table) }

// satisfiedBy ignores the metric: with a single route to the destination it
// decides nothing.
func (r kernelRoute) satisfiedBy(e kernelRoute) bool {
	return (r.Gateway == e.Gateway) && (r.Interface == "" || r.Interface == e.Interface)
}

func (r kernelRoute) sameAs(e kernelRoute) bool {
	return r.satisfiedBy(e) && r.Metric == e.Metric
}

func (r kernelRoute) args(verb, proto string) []string {
	args := []string{r.family(), "route", verb, r.Destination}
	if r.Gateway != "" {
		args = append(args, "via", r.Gateway)
	}
	if r.Interface != "" {
		args = append(args, "dev", r.Interface)
	}
	if r.Metric > 0 {
		args = append(args, "metric", strconv.Itoa(r.Metric))
	}
	if r.Table != mainTable {
		args = append(args, "table", strconv.Itoa(r.Table))
	}
	return append(args, "proto", proto)
}

func (r kernelRoute) family() string {
	if r.v6 {
		return "-6"
	}
	return "-4"
}

func normalise(a Route) (kernelRoute, error) {
	r := kernelRoute{Route: a}
	dest, err := parsePrefix(a.Destination)
	if err != nil {
		return r, fmt.Errorf("invalid destination %q", a.Destination)
	}
	r.Destination, r.v6 = dest.String(), dest.Addr().Is6()
	r.Gateway = strings.TrimSpace(a.Gateway)
	r.Interface = strings.TrimSpace(a.Interface)
	if r.Gateway != "" {
		p, err := parsePrefix(r.Gateway)
		if err != nil || p.Bits() != p.Addr().BitLen() {
			return r, fmt.Errorf("invalid next hop %q", a.Gateway)
		}
		if p.Addr().Is6() != r.v6 {
			return r, fmt.Errorf("next hop %s and destination %s are not the same IP version", p.Addr(), r.Destination)
		}
		r.Gateway = p.Addr().String()
	}
	if r.Gateway == "" && r.Interface == "" {
		return r, fmt.Errorf("neither a next hop nor an interface is set")
	}
	if strings.HasPrefix(r.Interface, "-") || strings.ContainsAny(r.Interface, " \t\n/") || len(r.Interface) > 15 {
		return r, fmt.Errorf("invalid interface name %q", a.Interface)
	}
	if r.Table <= 0 {
		r.Table = mainTable
	}
	if r.v6 && r.Metric == 0 {
		r.Metric = 1024 // what the kernel stores for an IPv6 route without one
	}
	return r, nil
}

func parsePrefix(s string) (netip.Prefix, error) {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "/") {
		a, err := netip.ParseAddr(s)
		if err != nil {
			return netip.Prefix{}, err
		}
		return netip.PrefixFrom(a, a.BitLen()), nil
	}
	p, err := netip.ParsePrefix(s)
	if err != nil {
		return netip.Prefix{}, err
	}
	return p.Masked(), nil
}

func listOwned(run Run, proto string) ([]kernelRoute, error) {
	out, err := run("-4", "route", "show", "table", "all", "proto", proto)
	if err != nil {
		return nil, fmt.Errorf("read routes: %w", err)
	}
	routes := parse(out, false, mainTable)
	// A host without IPv6 still gets its IPv4 routes.
	if out, err = run("-6", "route", "show", "table", "all", "proto", proto); err == nil {
		routes = append(routes, parse(out, true, mainTable)...)
	}
	for i := range routes {
		routes[i].owned = true
	}
	return routes, nil
}

func listExact(run Run, proto string, r kernelRoute) ([]kernelRoute, error) {
	out, err := run(r.family(), "route", "show", "table", strconv.Itoa(r.Table), "exact", r.Destination)
	if err != nil {
		if strings.Contains(err.Error(), "does not exist") {
			return nil, nil // a table without routes
		}
		return nil, fmt.Errorf("read routes: %w", err)
	}
	routes := parse(out, r.v6, r.Table)
	for i, line := range routeLines(out) {
		routes[i].owned = field(line, "proto") == proto
	}
	return routes, nil
}

// routeLines drops blank lines and the "nexthop" lines of multipath routes.
func routeLines(out string) []string {
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "nexthop ") {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

func parse(out string, v6 bool, table int) []kernelRoute {
	var routes []kernelRoute
	for _, line := range routeLines(out) {
		r := kernelRoute{v6: v6}
		fields := strings.Fields(line)
		r.Destination = fields[0]
		if r.Destination == "default" {
			r.Destination = "0.0.0.0/0"
			if v6 {
				r.Destination = "::/0"
			}
		} else if p, err := parsePrefix(r.Destination); err == nil {
			r.Destination = p.String()
		}
		r.Gateway, r.Interface = field(line, "via"), field(line, "dev")
		r.Metric, _ = strconv.Atoi(field(line, "metric"))
		r.Table = table
		if t, err := strconv.Atoi(field(line, "table")); err == nil {
			r.Table = t
		}
		routes = append(routes, r)
	}
	return routes
}

func field(line, name string) string {
	fields := strings.Fields(line)
	for i := 1; i+1 < len(fields); i++ {
		if fields[i] == name {
			return fields[i+1]
		}
	}
	return ""
}
