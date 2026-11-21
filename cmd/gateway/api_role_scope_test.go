package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The api role is read-only observation: an integration collects state, it does not
// change anything and it must never see key material. That intent lives in
// RequireAPIAccess, but the decision is made once per route across many files, so
// nothing recorded the resulting scope in one place. These tests are that record.
//
// Two directions matter. An endpoint the role is meant to reach must actually be
// gated with RequireAPIAccess, and an endpoint that carries a private key,
// preshared key or a complete client configuration must not be -- the second is the
// one that turns a read-only role into a privilege escalation.

// apiAccessibleRoutes are the routes the api role is intended to reach.
//
// Each entry was checked against its handler's response before being added:
//   - /peers and /peers/{id} emit BuildPeerBaseResponse, 28 fields including the
//     peer's PUBLIC key; the preshared key is scanned from the row and not
//     serialised.
//   - /site-to-site/links builds its own fourteen-field topology response.
//   - the alert endpoints report state and counts, and enforce GET themselves.
//   - the latency and health endpoints are measurements and a derived ranking.
var apiAccessibleRoutes = []string{
	// Agent and VPN metrics (the role's original scope)
	"/api/v1/agents/summary",
	"/api/v1/agents/vpn/aggregated",
	"/api/v1/agents/status",
	"/api/v1/metrics/server/history",
	"/api/v1/metrics/vpn/history",
	"/api/v1/dashboard/server/history",
	"/api/v1/dashboard/vpn/history",
	"/api/v1/agents/bandwidth/current",
	"/api/v1/agents/bandwidth/history",
	"/api/v1/agents/{agentId}/system/history",
	"/api/v1/agents/{agentId}/network/history",
	"/api/v1/agents/{agentId}/clients/breakdown",
	"/api/v1/agents/{agentId}/clients/history",
	"/api/v1/agents/{agentId}/peers/bandwidth",
	// Site latency and health
	"/api/v1/sites/latency/latest",
	"/api/v1/sites/latency/history",
	"/api/v1/sites/latency/summary",
	"/api/v1/sites/health/ranking",
	"/api/v1/sites/health/ranking/all",
	// Inventory and topology, read-only
	"/api/v1/peers",
	"/api/v1/site-to-site/links",
	// Alerting, read-only
	"/api/v1/alerts/active",
	"/api/v1/alerts/statistics",
	"/api/v1/alerts/history",
	// Dashboard aggregate
	"/api/v1/dashboard/updates",
	// Single-object reads, same responses as their list siblings
	"/api/v1/peers/{id:[0-9]+}",
	"/api/v1/site-to-site/links/{id}",
	"/api/v1/wireguard/interfaces/{interface_id}/status",
	// Server and site metrics
	"/api/v1/server/metrics/latest",
	"/api/v1/server/metrics/history",
	"/api/v1/server/metrics/timeseries/{metricName}",
	"/api/v1/site/metrics/latest",
	"/api/v1/site/metrics/history",
	"/api/v1/site/metrics/timeseries/{metricName}",
	// Compliance posture
	"/api/v1/posture/reports",
	"/api/v1/posture/reports/{agent_id}",
	"/api/v1/posture/compliance/summary",
	// Infrastructure state
	"/api/v1/firewall/status",
	"/api/v1/exit-pools/{id}/stats",
	// Certificate monitoring.
	//
	// Three of these five answer 500 today, and not because of anything here: the
	// SSL subsystem's code reads six database objects and only ssl_configurations
	// exists. ssl_dashboard, ssl_health_metrics, ssl_service_deployments, ssl_events
	// and ssl_deployment_logs were never created by any migration. The permission is
	// still correct -- certificate monitoring is read-only observation and belongs to
	// this role -- so the entries stay; they start returning data when that schema
	// does. /ssl/certificate/{domain}/status and /ssl/auto-renewal/{domain}/status
	// read ssl_configurations and work.
	"/api/v1/ssl/health/dashboard",
	"/api/v1/ssl/health/{domain}/metrics",
	"/api/v1/ssl/certificate/{domain}/status",
	"/api/v1/ssl/auto-renewal/{domain}/status",
	"/api/v1/ssl/services/{domain}/status",
	// Traffic flow analytics.
	//
	// These carry source and destination addresses of individual connections, so
	// they are personal data in a way the rest of this list is not. Included on an
	// explicit decision by the operator, recorded here because a later reader
	// should see it was a decision and not an oversight.
	"/api/v1/traffic-flows",
	"/api/v1/traffic-flows/summary",
	"/api/v1/traffic-flows/top-sources",
	"/api/v1/traffic-flows/top-destinations",
	"/api/v1/traffic-flows/by-agent/{agent_id}",
}

// secretBearingRoutes must never be reachable by the api role. Each returns key
// material or a complete client configuration.
var secretBearingRoutes = []string{
	"/api/v1/site-to-site/links/{id}/config/{side}",
	"/api/v1/site-to-site/quick-link",
}

// mutatingNeighbours are routes that sit beside a widened one and must stay
// admin-only. Each shares a path or a file with something the api role can now
// read, which is exactly where a careless edit lands: /peers/{id} and
// /site-to-site/links/{id} are each registered three times, once per method, and
// only the GET was widened.
var mutatingNeighbours = map[string]string{
	"g.HandleUpdatePeer":             "gateway_core_routes_admin.go",
	"g.HandleDeletePeer":             "gateway_core_routes_admin.go",
	"h.handleUpdateLink":             "site_to_site_wizard_api.go",
	"h.handleDeleteLink":             "site_to_site_wizard_api.go",
	"h.RunHealthCheck":               "ssl_api_handlers.go",
	"h.handleTriggerPostureCheck":    "posture_policy_api.go",
	"h.handleSetTrafficFlowInterval": "traffic_flow_api.go",
	"h.HandleServerMetricsCleanup":   "server_metrics_api.go",
	"h.ClearDeploymentLogs":          "ssl_api_handlers.go",
}

// gatewaySources returns every non-test Go file in this package.
func gatewaySources(t *testing.T) map[string]string {
	t.Helper()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	out := map[string]string{}
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		body, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		out[p] = string(body)
	}
	if len(out) == 0 {
		t.Fatal("no gateway sources found")
	}
	return out
}

// roleGateRegistration finds the registration block for a route and returns it.
//
// Not the existing routeRegistration in public_endpoint_ratelimit_test.go: that one
// needs the file named up front and terminates the block at .Methods(, which the
// alert routes do not have -- it would return the remainder of the file for them.
// This one searches the package and terminates at the blank line ending the
// statement, so it works for a registration with or without a method restriction.
//
// A registration can span several lines because of the middleware chain
// (CORS -> SecurityHeaders -> Logging -> role gate), so the whole statement is
// returned rather than one line.
func roleGateRegistration(sources map[string]string, route string) (string, bool) {
	needle := `"` + route + `"`
	for _, body := range sources {
		lines := strings.Split(body, "\n")
		for i, line := range lines {
			if !strings.Contains(line, needle) {
				continue
			}
			// Walk back to the line that opens the statement.
			start := i
			for start > 0 && !strings.Contains(lines[start], "router.") {
				start--
			}
			// Walk forward until the parentheses opened by this statement close
			// again. Stopping at a blank line instead would swallow the following
			// registrations, which sit on consecutive lines with no blank between
			// them -- and then a neighbour's role gate would be read as this
			// route's. A first version of this test did exactly that and reported
			// /site-to-site/quick-link as api-readable because the NEXT line was.
			depth := 0
			var block []string
			for j := start; j < len(lines); j++ {
				block = append(block, lines[j])
				depth += strings.Count(lines[j], "(") - strings.Count(lines[j], ")")
				if depth <= 0 && j >= i {
					break
				}
			}
			return strings.Join(block, "\n"), true
		}
	}
	return "", false
}

// TestApiRoleReachesItsIntendedRoutes fails when a route in the list is not gated
// with RequireAPIAccess -- either because it was never widened or because a later
// change narrowed it back without updating this list.
func TestApiRoleReachesItsIntendedRoutes(t *testing.T) {
	sources := gatewaySources(t)

	var missing, wrongGate []string
	for _, route := range apiAccessibleRoutes {
		block, found := roleGateRegistration(sources, route)
		if !found {
			missing = append(missing, route)
			continue
		}
		if !strings.Contains(block, "RequireAPIAccess") {
			wrongGate = append(wrongGate, route)
		}
	}
	sort.Strings(missing)
	sort.Strings(wrongGate)

	if len(missing) > 0 {
		t.Errorf("%d route(s) in apiAccessibleRoutes are not registered anywhere: %s\n"+
			"Either the path changed or the endpoint is gone; update this list.",
			len(missing), strings.Join(missing, ", "))
	}
	if len(wrongGate) > 0 {
		t.Errorf("%d route(s) are meant to be readable by the api role but are not "+
			"gated with RequireAPIAccess: %s", len(wrongGate), strings.Join(wrongGate, ", "))
	}
}

// TestSecretBearingRoutesStayClosedToTheApiRole is the direction that matters most.
// A read-only role that can fetch a private key is not read-only.
func TestSecretBearingRoutesStayClosedToTheApiRole(t *testing.T) {
	sources := gatewaySources(t)

	for _, route := range secretBearingRoutes {
		block, found := roleGateRegistration(sources, route)
		if !found {
			t.Errorf("%s is not registered; if it was removed, drop it from "+
				"secretBearingRoutes", route)
			continue
		}
		if strings.Contains(block, "RequireAPIAccess") || strings.Contains(block, "RequireAnyRole") {
			t.Errorf("%s returns key material and must stay admin-only, but its "+
				"registration allows the api role:\n%s", route, block)
		}
	}
}

// TestAlertMutationsStayAdminOnly: widening active and statistics must not have
// carried the state-changing alert endpoints with them.
func TestAlertMutationsStayAdminOnly(t *testing.T) {
	body, err := os.ReadFile("alerts_handler.go")
	if err != nil {
		t.Fatalf("read alerts_handler.go: %v", err)
	}
	text := string(body)

	for _, route := range []string{
		"/api/v1/alerts/create",
		"/api/v1/alerts/acknowledge",
		"/api/v1/alerts/resolve",
		"/api/v1/alerts/auto-resolve",
	} {
		line := regexp.MustCompile(`(?m)^.*"` + regexp.QuoteMeta(route) + `".*$`).FindString(text)
		if line == "" {
			t.Errorf("%s is no longer registered", route)
			continue
		}
		if !strings.Contains(line, "RequireAdmin") {
			t.Errorf("%s changes alert state and must stay admin-only: %s",
				route, strings.TrimSpace(line))
		}
	}
}

// TestReadOnlyAlertHandlersEnforceTheirMethod guards the reason widening the alert
// routes was safe at all: they carry no .Methods() restriction, so the handler is
// the only thing stopping the api role from POSTing to a route it may only read.
func TestReadOnlyAlertHandlersEnforceTheirMethod(t *testing.T) {
	body, err := os.ReadFile("alerts_handler.go")
	if err != nil {
		t.Fatalf("read alerts_handler.go: %v", err)
	}
	text := string(body)

	for _, fn := range []string{"GetActiveAlerts", "GetAlertStatistics"} {
		idx := strings.Index(text, "func (h *AlertsHandler) "+fn+"(")
		if idx < 0 {
			t.Errorf("%s not found", fn)
			continue
		}
		head := text[idx:]
		if len(head) > 500 {
			head = head[:500]
		}
		if !strings.Contains(head, "r.Method != http.MethodGet") {
			t.Errorf("%s is reachable by the api role on a route with no .Methods() "+
				"restriction and does not check r.Method; it would accept POST", fn)
		}
	}
}

// TestMutatingNeighboursStayAdminOnly covers the mistake this change could most
// easily have made.
//
// /api/v1/peers/{id} and /api/v1/site-to-site/links/{id} are each registered three
// times, once per HTTP method, with identical-looking middleware chains. Only the
// GET registration was widened. A path-based edit would have caught all three, and
// the api role would be able to delete a peer. The same shape applies to the
// cleanup, trigger and interval endpoints sitting in the files that were touched.
func TestMutatingNeighboursStayAdminOnly(t *testing.T) {
	for handler, file := range mutatingNeighbours {
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		text := string(body)

		idx := strings.Index(text, handler+")")
		if idx < 0 {
			t.Errorf("%s is no longer registered in %s", handler, file)
			continue
		}
		// Look back only to the start of THIS registration. A fixed-size window
		// spills into the preceding one, which may legitimately be api-readable --
		// a first version of this test reported handleUpdateLink as open because
		// handleGetLink sits on the line above it.
		from := strings.LastIndex(text[:idx], "router.")
		if from < 0 {
			from = 0
		}
		window := text[from : idx+len(handler)+1]
		if strings.Contains(window, "RequireAPIAccess") {
			t.Errorf("%s changes state and must stay admin-only, but its registration "+
				"in %s allows the api role:\n%s", handler, file, window)
		}
	}
}
