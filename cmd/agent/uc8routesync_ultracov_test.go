package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Uc8RouteSyncNewAgent builds a minimal WebSocketAgent that is safe to use for
// the routing-sync handler methods without a live WebSocket connection. The
// prioritySendCh is buffered so sendMessage() enqueues instead of blocking.
func Uc8RouteSyncNewAgent() *WebSocketAgent {
	return &WebSocketAgent{
		config:         &GatewayClientConfig{AgentID: "uc8-agent"},
		prioritySendCh: make(chan []byte, 16),
	}
}

// Uc8RouteSyncStrPtr returns a pointer to the given string (test helper).
func Uc8RouteSyncStrPtr(s string) *string { return &s }

// ---------------------------------------------------------------------------
// Pure function: parseRouteLine
// ---------------------------------------------------------------------------

func TestUc8RouteSyncParseRouteLine(t *testing.T) {
	w := Uc8RouteSyncNewAgent()

	t.Run("default route", func(t *testing.T) {
		r, err := w.parseRouteLine("default via 192.168.1.1 dev eth0 metric 100", 254)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if r.DestinationCIDR != "0.0.0.0/0" {
			t.Errorf("destination = %q, want 0.0.0.0/0", r.DestinationCIDR)
		}
		if r.Gateway != "192.168.1.1" {
			t.Errorf("gateway = %q", r.Gateway)
		}
		if r.Interface != "eth0" {
			t.Errorf("interface = %q", r.Interface)
		}
		if r.Metric != 100 {
			t.Errorf("metric = %d, want 100", r.Metric)
		}
		if r.RoutingTableID != 254 {
			t.Errorf("tableID = %d, want 254", r.RoutingTableID)
		}
	})

	t.Run("host route gets /32", func(t *testing.T) {
		r, err := w.parseRouteLine("10.5.6.7 dev wg0", 100)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if r.DestinationCIDR != "10.5.6.7/32" {
			t.Errorf("destination = %q, want 10.5.6.7/32", r.DestinationCIDR)
		}
		if r.Interface != "wg0" {
			t.Errorf("interface = %q", r.Interface)
		}
		if r.Gateway != "" {
			t.Errorf("gateway = %q, want empty", r.Gateway)
		}
		if r.RoutingTableID != 100 {
			t.Errorf("tableID = %d, want 100", r.RoutingTableID)
		}
	})

	t.Run("cidr with proto scope src", func(t *testing.T) {
		r, err := w.parseRouteLine("192.168.1.0/24 dev eth0 proto kernel scope link src 192.168.1.2 metric 200", 254)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if r.DestinationCIDR != "192.168.1.0/24" {
			t.Errorf("destination = %q", r.DestinationCIDR)
		}
		if r.Metric != 200 {
			t.Errorf("metric = %d, want 200", r.Metric)
		}
	})

	t.Run("non-numeric metric ignored", func(t *testing.T) {
		r, err := w.parseRouteLine("10.0.0.0/8 via 10.0.0.1 metric notanumber", 254)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if r.Metric != 0 {
			t.Errorf("metric = %d, want 0 (default)", r.Metric)
		}
	})

	t.Run("trailing keyword without value", func(t *testing.T) {
		// "via" at the end with no following field must not panic/index-overflow.
		r, err := w.parseRouteLine("10.9.0.0/24 dev eth0 via", 254)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if r.Gateway != "" {
			t.Errorf("gateway = %q, want empty", r.Gateway)
		}
	})

	t.Run("invalid single field", func(t *testing.T) {
		if _, err := w.parseRouteLine("blackhole", 254); err == nil {
			t.Error("expected error for <2 field line")
		}
	})
}

// ---------------------------------------------------------------------------
// Pure function: parseIPRouteOutput
// ---------------------------------------------------------------------------

func TestUc8RouteSyncParseIPRouteOutput(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	output := "default via 192.168.1.1 dev eth0 metric 100\n" +
		"\n" +
		"   \n" +
		"10.8.0.0/24 dev wg0 scope link\n" +
		"blackhole\n" + // invalid line -> skipped, not fatal
		"172.16.0.0/12 via 10.0.0.1 dev eth1\n"

	routes, err := w.parseIPRouteOutput(output, 254)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// default, 10.8.0.0/24, 172.16.0.0/12 = 3 valid; empty + blackhole skipped.
	if len(routes) != 3 {
		t.Fatalf("got %d routes, want 3: %+v", len(routes), routes)
	}
	if routes[0].DestinationCIDR != "0.0.0.0/0" {
		t.Errorf("routes[0] = %q", routes[0].DestinationCIDR)
	}
	if routes[2].Gateway != "10.0.0.1" {
		t.Errorf("routes[2] gateway = %q", routes[2].Gateway)
	}
}

func TestUc8RouteSyncParseIPRouteOutputEmpty(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	routes, err := w.parseIPRouteOutput("", 254)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(routes) != 0 {
		t.Errorf("got %d routes, want 0", len(routes))
	}
}

// ---------------------------------------------------------------------------
// Pure functions: getRouteKey / routeNeedsUpdate / isManageableRoute / stringOrDefault
// ---------------------------------------------------------------------------

func TestUc8RouteSyncGetRouteKey(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	if got := w.getRouteKey("10.0.0.0/24", 100); got != "10.0.0.0/24@table100" {
		t.Errorf("getRouteKey = %q", got)
	}
	if w.getRouteKey("10.0.0.0/24", 100) == w.getRouteKey("10.0.0.0/24", 254) {
		t.Error("keys with different tableIDs must differ")
	}
}

func TestUc8RouteSyncRouteNeedsUpdate(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	current := RouteEntry{Gateway: "10.0.0.1", Interface: "eth0", Metric: 100}

	tests := []struct {
		name    string
		desired AgentRouteExpanded
		want    bool
	}{
		{"no change", AgentRouteExpanded{Gateway: Uc8RouteSyncStrPtr("10.0.0.1"), InterfaceName: Uc8RouteSyncStrPtr("eth0"), Metric: 100}, false},
		{"gateway differs", AgentRouteExpanded{Gateway: Uc8RouteSyncStrPtr("10.0.0.2"), Metric: 100}, true},
		{"interface differs", AgentRouteExpanded{InterfaceName: Uc8RouteSyncStrPtr("eth1"), Metric: 100}, true},
		{"metric differs", AgentRouteExpanded{Metric: 200}, true},
		{"nil pointers metric matches", AgentRouteExpanded{Metric: 100}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := w.routeNeedsUpdate(tc.desired, current); got != tc.want {
				t.Errorf("routeNeedsUpdate = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUc8RouteSyncIsManageableRoute(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	tests := []struct {
		name  string
		route RouteEntry
		want  bool
	}{
		{"default not manageable", RouteEntry{DestinationCIDR: "0.0.0.0/0", Gateway: "10.0.0.1"}, false},
		{"link-local not manageable", RouteEntry{DestinationCIDR: "169.254.0.0/16", Gateway: "10.0.0.1"}, false},
		{"localhost not manageable", RouteEntry{DestinationCIDR: "127.0.0.0/8", Gateway: "10.0.0.1"}, false},
		{"no gateway not manageable", RouteEntry{DestinationCIDR: "10.8.0.0/24", Gateway: ""}, false},
		{"normal manageable", RouteEntry{DestinationCIDR: "10.8.0.0/24", Gateway: "10.0.0.1"}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := w.isManageableRoute(tc.route); got != tc.want {
				t.Errorf("isManageableRoute = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUc8RouteSyncStringOrDefault(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	if got := w.stringOrDefault(nil, "fallback"); got != "fallback" {
		t.Errorf("stringOrDefault(nil) = %q, want fallback", got)
	}
	if got := w.stringOrDefault(Uc8RouteSyncStrPtr("value"), "fallback"); got != "value" {
		t.Errorf("stringOrDefault(ptr) = %q, want value", got)
	}
}

// ---------------------------------------------------------------------------
// Pure function: calculateRouteDelta
// ---------------------------------------------------------------------------

func TestUc8RouteSyncCalculateRouteDelta(t *testing.T) {
	w := Uc8RouteSyncNewAgent()

	current := []RouteEntry{
		{DestinationCIDR: "10.1.0.0/24", RoutingTableID: 254, Gateway: "10.0.0.1", Metric: 100},
		{DestinationCIDR: "10.2.0.0/24", RoutingTableID: 254, Gateway: "10.0.0.1", Metric: 100},
	}
	desired := []AgentRouteExpanded{
		// exists, unchanged -> neither add nor update
		{DestinationCIDR: "10.1.0.0/24", RoutingTableID: 254, Gateway: Uc8RouteSyncStrPtr("10.0.0.1"), Metric: 100},
		// exists, different metric -> update
		{DestinationCIDR: "10.2.0.0/24", RoutingTableID: 254, Gateway: Uc8RouteSyncStrPtr("10.0.0.1"), Metric: 300},
		// new -> add
		{DestinationCIDR: "10.3.0.0/24", RoutingTableID: 254, Gateway: Uc8RouteSyncStrPtr("10.0.0.1"), Metric: 100},
	}

	delta := w.calculateRouteDelta(desired, current)

	if len(delta.RoutesToAdd) != 1 || delta.RoutesToAdd[0].DestinationCIDR != "10.3.0.0/24" {
		t.Errorf("RoutesToAdd = %+v, want single 10.3.0.0/24", delta.RoutesToAdd)
	}
	if len(delta.RoutesToUpdate) != 1 || delta.RoutesToUpdate[0].DestinationCIDR != "10.2.0.0/24" {
		t.Errorf("RoutesToUpdate = %+v, want single 10.2.0.0/24", delta.RoutesToUpdate)
	}
	// No automatic removals per design.
	if len(delta.RoutesToRemove) != 0 {
		t.Errorf("RoutesToRemove = %+v, want empty", delta.RoutesToRemove)
	}
}

// ---------------------------------------------------------------------------
// filterOverlayVethRoutes (uses isOverlayVethSubnet with nil overlayState -> global)
// ---------------------------------------------------------------------------

func TestUc8RouteSyncFilterOverlayVethRoutes(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	routes := []RouteEntry{
		{DestinationCIDR: "8.8.8.0/24", Interface: "eth0"},    // kept
		{DestinationCIDR: "8.9.0.0/24", Interface: "veth123"}, // dropped: veth prefix
		{DestinationCIDR: "8.10.0.0/24", Interface: "v0-abc"}, // dropped: v0- prefix
		{DestinationCIDR: "8.11.0.0/24", Interface: "v1-xyz"}, // dropped: v1- prefix
		{DestinationCIDR: "8.12.0.0/24", Interface: "wg0"},    // kept
	}
	filtered := w.filterOverlayVethRoutes(routes)
	if len(filtered) != 2 {
		t.Fatalf("filtered = %d, want 2: %+v", len(filtered), filtered)
	}
	for _, r := range filtered {
		if strings.HasPrefix(r.Interface, "veth") || strings.HasPrefix(r.Interface, "v0-") || strings.HasPrefix(r.Interface, "v1-") {
			t.Errorf("veth route leaked through filter: %+v", r)
		}
	}
}

// ---------------------------------------------------------------------------
// exec-backed: getRoutesFromTable / getCurrentKernelRoutes
// ---------------------------------------------------------------------------

func TestUc8RouteSyncGetRoutesFromTableMain(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "default via 10.0.0.1 dev eth0\n10.8.0.0/24 dev wg0\n")
	}

	w := Uc8RouteSyncNewAgent()
	routes, err := w.getRoutesFromTable(254)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(routes) != 2 {
		t.Fatalf("got %d routes, want 2", len(routes))
	}
	if routes[0].RoutingTableID != 254 {
		t.Errorf("tableID = %d, want 254", routes[0].RoutingTableID)
	}
}

func TestUc8RouteSyncGetRoutesFromTableCustom(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "10.99.0.0/24 via 10.0.0.9 dev eth0\n")
	}

	w := Uc8RouteSyncNewAgent()
	routes, err := w.getRoutesFromTable(100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(routes) != 1 || routes[0].RoutingTableID != 100 {
		t.Fatalf("routes = %+v, want single tableID 100", routes)
	}
}

func TestUc8RouteSyncGetRoutesFromTableError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	w := Uc8RouteSyncNewAgent()
	if _, err := w.getRoutesFromTable(254); err == nil {
		t.Error("expected error when ip route command fails")
	}
}

// getCurrentKernelRoutes must query BOTH families: `ip route show` silently
// defaults to inet, which is why no IPv6 network was ever auto-discovered.
func TestUc8RouteSyncGetCurrentKernelRoutes(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	var families []string
	execCommand = func(name string, args ...string) *exec.Cmd {
		if len(args) > 0 {
			families = append(families, args[0])
		}
		if len(args) > 0 && args[0] == "-6" {
			return exec.Command("printf", "%s", "2001:db8:f604:8b00::/56 dev eth0 proto kernel metric 256 pref medium\n")
		}
		return exec.Command("printf", "%s", "default via 10.0.0.1 dev eth0\n")
	}

	w := Uc8RouteSyncNewAgent()
	routes, err := w.getCurrentKernelRoutes()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(routes) != 2 {
		t.Fatalf("got %d routes, want 2 (one per family)", len(routes))
	}
	if len(families) != 2 || families[0] != "-4" || families[1] != "-6" {
		t.Fatalf("expected an -4 and an -6 query, got %v", families)
	}
	if routes[0].DestinationCIDR != "0.0.0.0/0" {
		t.Errorf("IPv4 route: got %q", routes[0].DestinationCIDR)
	}
	if routes[1].DestinationCIDR != "2001:db8:f604:8b00::/56" {
		t.Errorf("IPv6 route: got %q", routes[1].DestinationCIDR)
	}
}

// A host without IPv6 must still discover its IPv4 routes: a failing -6 query is
// logged and skipped, never propagated.
func TestUc8RouteSyncGetCurrentKernelRoutesIPv6Unavailable(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		if len(args) > 0 && args[0] == "-6" {
			return exec.Command("false")
		}
		return exec.Command("printf", "%s", "10.0.0.0/8 dev eth0\n")
	}

	w := Uc8RouteSyncNewAgent()
	routes, err := w.getCurrentKernelRoutes()
	if err != nil {
		t.Fatalf("an IPv6-less host must not break IPv4 discovery: %v", err)
	}
	if len(routes) != 1 || routes[0].DestinationCIDR != "10.0.0.0/8" {
		t.Fatalf("expected the IPv4 route to survive, got %+v", routes)
	}
}

func TestUc8RouteSyncGetCurrentKernelRoutesError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	w := Uc8RouteSyncNewAgent()
	if _, err := w.getCurrentKernelRoutes(); err == nil {
		t.Error("expected error when kernel route query fails")
	}
}

// ---------------------------------------------------------------------------
// exec-backed: addRoute
// ---------------------------------------------------------------------------

func TestUc8RouteSyncAddRouteSuccess(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	w := Uc8RouteSyncNewAgent()
	route := AgentRouteExpanded{
		DestinationCIDR: "10.50.0.0/24",
		Gateway:         Uc8RouteSyncStrPtr("192.168.1.1"),
		InterfaceName:   Uc8RouteSyncStrPtr("eth0"),
		Metric:          100,
		RoutingTableID:  100, // non-main -> exercises table arg branch
	}
	if err := w.addRoute(route); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc8RouteSyncAddRouteInvalidCIDR(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	if err := w.addRoute(AgentRouteExpanded{DestinationCIDR: "not-a-cidr"}); err == nil {
		t.Error("expected error for invalid destination CIDR")
	}
}

func TestUc8RouteSyncAddRouteInvalidGateway(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	route := AgentRouteExpanded{
		DestinationCIDR: "10.50.0.0/24",
		Gateway:         Uc8RouteSyncStrPtr("999.999.999.999"),
	}
	if err := w.addRoute(route); err == nil {
		t.Error("expected error for invalid gateway IP")
	}
}

func TestUc8RouteSyncAddRouteInvalidInterface(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	route := AgentRouteExpanded{
		DestinationCIDR: "10.50.0.0/24",
		InterfaceName:   Uc8RouteSyncStrPtr("bad;name"),
	}
	if err := w.addRoute(route); err == nil {
		t.Error("expected error for invalid interface name")
	}
}

func TestUc8RouteSyncAddRouteExecFailure(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	w := Uc8RouteSyncNewAgent()
	route := AgentRouteExpanded{DestinationCIDR: "10.50.0.0/24"}
	if err := w.addRoute(route); err == nil {
		t.Error("expected error when ip route add fails")
	}
}

// ---------------------------------------------------------------------------
// exec-backed: removeRoute
// ---------------------------------------------------------------------------

func TestUc8RouteSyncRemoveRouteSuccess(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	w := Uc8RouteSyncNewAgent()
	if err := w.removeRoute(RouteEntry{DestinationCIDR: "10.50.0.0/24", RoutingTableID: 100}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc8RouteSyncRemoveRouteInvalidCIDR(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	if err := w.removeRoute(RouteEntry{DestinationCIDR: "garbage"}); err == nil {
		t.Error("expected error for invalid destination CIDR")
	}
}

func TestUc8RouteSyncRemoveRouteNoSuchProcess(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// Emit "No such process" to stdout then exit non-zero -> treated as success.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "printf 'RTNETLINK answers: No such process'; exit 2")
	}

	w := Uc8RouteSyncNewAgent()
	if err := w.removeRoute(RouteEntry{DestinationCIDR: "10.50.0.0/24"}); err != nil {
		t.Errorf("expected nil error for 'No such process', got: %v", err)
	}
}

func TestUc8RouteSyncRemoveRouteExecFailure(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "printf 'some other error'; exit 2")
	}

	w := Uc8RouteSyncNewAgent()
	if err := w.removeRoute(RouteEntry{DestinationCIDR: "10.50.0.0/24"}); err == nil {
		t.Error("expected error for non-'No such process' failure")
	}
}

// ---------------------------------------------------------------------------
// applyRoutingChanges
// ---------------------------------------------------------------------------

func TestUc8RouteSyncApplyRoutingChanges(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	w := Uc8RouteSyncNewAgent()
	delta := RouteDelta{
		RoutesToAdd: []AgentRouteExpanded{
			{DestinationCIDR: "10.60.0.0/24", Gateway: Uc8RouteSyncStrPtr("192.168.1.1")},
		},
		RoutesToUpdate: []AgentRouteExpanded{
			{DestinationCIDR: "10.61.0.0/24", Gateway: Uc8RouteSyncStrPtr("192.168.1.2"), Metric: 50},
		},
	}
	applied, removed, err := w.applyRoutingChanges(delta)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 1 add + 1 update = 2 applied; removals never happen automatically.
	if applied != 2 {
		t.Errorf("applied = %d, want 2", applied)
	}
	if removed != 0 {
		t.Errorf("removed = %d, want 0", removed)
	}
}

func TestUc8RouteSyncApplyRoutingChangesAddFailure(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// All ip commands fail; addRoute logs a warning and applied stays 0.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	w := Uc8RouteSyncNewAgent()
	delta := RouteDelta{
		RoutesToAdd: []AgentRouteExpanded{
			{DestinationCIDR: "10.62.0.0/24", Gateway: Uc8RouteSyncStrPtr("192.168.1.1")},
		},
	}
	applied, removed, err := w.applyRoutingChanges(delta)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if applied != 0 {
		t.Errorf("applied = %d, want 0 (add failed)", applied)
	}
	if removed != 0 {
		t.Errorf("removed = %d, want 0", removed)
	}
}

// ---------------------------------------------------------------------------
// sendMessage-backed: sendRoutingSyncResponse / sendRoutesToGateway / discoverAndReportRoutes
// ---------------------------------------------------------------------------

func TestUc8RouteSyncSendRoutingSyncResponse(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	w.sendRoutingSyncResponse(true, 3, 1, "")
	select {
	case data := <-w.prioritySendCh:
		if !strings.Contains(string(data), "routing_sync") {
			t.Errorf("enqueued message missing type: %s", string(data))
		}
	default:
		t.Error("expected a message enqueued on prioritySendCh")
	}
}

func TestUc8RouteSyncSendRoutesToGateway(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	routes := []RouteEntry{
		{DestinationCIDR: "8.8.8.0/24", Interface: "eth0"},
		{DestinationCIDR: "8.9.0.0/24", Interface: "veth9"}, // filtered out
	}
	if err := w.sendRoutesToGateway(routes); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	select {
	case data := <-w.prioritySendCh:
		if !strings.Contains(string(data), "route_discovery") {
			t.Errorf("enqueued message missing type: %s", string(data))
		}
	default:
		t.Error("expected a route_discovery message enqueued")
	}
}

func TestUc8RouteSyncDiscoverAndReportRoutes(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "default via 10.0.0.1 dev eth0\n")
	}

	w := Uc8RouteSyncNewAgent()
	if err := w.discoverAndReportRoutes(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	select {
	case <-w.prioritySendCh:
		// message enqueued
	default:
		t.Error("expected a discovery message enqueued")
	}
}

func TestUc8RouteSyncDiscoverAndReportRoutesQueryError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	w := Uc8RouteSyncNewAgent()
	if err := w.discoverAndReportRoutes(); err == nil {
		t.Error("expected error when kernel route query fails")
	}
}

// ---------------------------------------------------------------------------
// handleRoutingSync (top-level handler)
// ---------------------------------------------------------------------------

func TestUc8RouteSyncHandleRoutingSyncInvalidData(t *testing.T) {
	w := Uc8RouteSyncNewAgent()
	// "routes" field missing -> error path, still sends a response.
	msg := GatewayMessage{Type: "routing_sync", Data: map[string]interface{}{}}
	w.handleRoutingSync(msg)
	select {
	case data := <-w.prioritySendCh:
		if !strings.Contains(string(data), "Invalid routes data format") {
			t.Errorf("expected invalid-data error response, got: %s", string(data))
		}
	default:
		t.Error("expected an error response enqueued")
	}
}

func TestUc8RouteSyncHandleRoutingSyncSuccess(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		// Both the kernel query and the ip route add succeed. printf prints the
		// route table for the query; for add the output is harmless.
		return exec.Command("printf", "%s", "default via 10.0.0.1 dev eth0\n")
	}

	w := Uc8RouteSyncNewAgent()
	msg := GatewayMessage{
		Type: "routing_sync",
		Data: map[string]interface{}{
			"routes": []interface{}{
				map[string]interface{}{
					"destination_cidr": "10.70.0.0/24",
					"gateway":          "192.168.1.1",
					"metric":           float64(100),
					"routing_table_id": float64(254),
				},
			},
		},
	}
	w.handleRoutingSync(msg)
	select {
	case data := <-w.prioritySendCh:
		if !strings.Contains(string(data), "routing_sync") {
			t.Errorf("expected routing_sync response, got: %s", string(data))
		}
	default:
		t.Error("expected a response enqueued")
	}
}

// IPv6 route parsing. `ip route show` has a silent default family of inet, so the
// agent used to discover IPv4 routes only -- every auto-discovered network was v4,
// the sites' v6 prefixes had to be entered by hand, and consequently no access grant
// covered them and v6 traffic to the sites hit the PRIVYCS-ACCESS default-deny.
func TestUc8RouteSyncParseRouteLineIPv6(t *testing.T) {
	w := &WebSocketAgent{}

	t.Run("prefix route keeps its mask", func(t *testing.T) {
		r, err := w.parseRouteLineFamily("2001:db8:f604:8b00::/56 dev eth0 proto kernel metric 256 pref medium", 254, true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if r.DestinationCIDR != "2001:db8:f604:8b00::/56" {
			t.Errorf("got %q", r.DestinationCIDR)
		}
		if r.Interface != "eth0" {
			t.Errorf("interface: got %q", r.Interface)
		}
	})

	t.Run("bare address is a /128 host route, not /32", func(t *testing.T) {
		// The IPv4 default would have produced "2001:db8:a:1c61::2/32", which
		// isRelevantNetwork does NOT skip -- a phantom network would be registered.
		r, err := w.parseRouteLineFamily("2001:db8:a:1c61::2 dev eth0 metric 1024 pref medium", 254, true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if r.DestinationCIDR != "2001:db8:a:1c61::2/128" {
			t.Errorf("got %q, want /128", r.DestinationCIDR)
		}
		if !w.isRelevantNetwork(r.DestinationCIDR) {
			return // correctly skipped as a host route
		}
		t.Errorf("a /128 host route must not be treated as a network")
	})

	t.Run("default route is ::/0", func(t *testing.T) {
		r, err := w.parseRouteLineFamily("default via fe80::1 dev eth0 metric 1024 pref medium", 254, true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if r.DestinationCIDR != "::/0" {
			t.Errorf("got %q, want ::/0", r.DestinationCIDR)
		}
	})

	t.Run("IPv4 parsing is unchanged", func(t *testing.T) {
		r, err := w.parseRouteLine("10.5.6.7 dev wg0", 100)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if r.DestinationCIDR != "10.5.6.7/32" {
			t.Errorf("IPv4 host route regressed: got %q", r.DestinationCIDR)
		}
	})
}
