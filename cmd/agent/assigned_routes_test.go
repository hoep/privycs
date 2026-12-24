package main

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/assignedroutes"
)

// kernelStub answers `ip route` like a kernel that holds the lines in routes.
// Changes are recorded, and a replace adds its route.
func kernelStub(t *testing.T, routes *[]string, changes *[]string) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(_ string, args ...string) *exec.Cmd {
		line := strings.Join(args, " ")
		switch {
		case strings.Contains(line, "route replace"):
			*changes = append(*changes, line)
			*routes = append(*routes, strings.TrimPrefix(line, "-4 route replace "))
			return exec.Command("true")
		case strings.Contains(line, "route del"):
			*changes = append(*changes, line)
			return exec.Command("true")
		case strings.HasPrefix(line, "-6"):
			return exec.Command("true")
		}
		var out []string
		for _, r := range *routes {
			owned := strings.Contains(r, "proto 202")
			if strings.Contains(line, "table all proto 202") && !owned {
				continue
			}
			if i := strings.Index(line, "exact "); i >= 0 && !strings.HasPrefix(r, line[i+6:]+" ") {
				continue
			}
			out = append(out, r)
		}
		return exec.Command("printf", "%s", strings.Join(out, "\n"))
	}
}

func lastSync(t *testing.T, w *WebSocketAgent) map[string]interface{} {
	t.Helper()
	select {
	case raw := <-w.prioritySendCh:
		var msg struct {
			Data map[string]interface{} `json:"data"`
		}
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatal(err)
		}
		return msg.Data
	default:
		return nil
	}
}

func TestRoutingSyncAppliesAssignedRoutes(t *testing.T) {
	routes := []string{"default via 10.0.0.1 dev eth0", "10.70.0.0/24 via 10.0.0.9 dev eth0", "10.80.0.0/24 via 10.0.0.1 proto 202"}
	var changes []string
	kernelStub(t, &routes, &changes)
	w := Uc8RouteSyncNewAgent()

	sync := func(revision int, assigned ...map[string]interface{}) map[string]interface{} {
		t.Helper()
		list := []interface{}{}
		for _, a := range assigned {
			list = append(list, a)
		}
		w.handleRoutingSync(GatewayMessage{Type: "routing_sync", Data: map[string]interface{}{
			"routes":            []interface{}{map[string]interface{}{"destination_cidr": "0.0.0.0/0", "gateway": "10.0.0.254", "routing_table_id": 254}},
			"assigned_routes":   list,
			"assigned_revision": float64(revision),
		}})
		return lastSync(t, w)
	}
	route := func(id, dest string) map[string]interface{} {
		return map[string]interface{}{"assignment_id": id, "destination_cidr": dest, "gateway": "10.0.0.1", "routing_table_id": 254}
	}

	data := sync(2, route("a", "10.71.0.0/24"), route("b", "10.70.0.0/24"))
	raw, _ := json.Marshal(data["assigned_routes"])
	var results []assignedroutes.Result
	if err := json.Unmarshal(raw, &results); err != nil || len(results) != 2 {
		t.Fatalf("results %s: %v", raw, err)
	}
	if results[0].State != assignedroutes.StateActive || results[1].State != assignedroutes.StateKept {
		t.Errorf("results = %+v", results)
	}
	if got := strings.Join(changes, "; "); got != "-4 route replace 10.71.0.0/24 via 10.0.0.1 proto 202; -4 route del 10.80.0.0/24 via 10.0.0.1 proto 202" {
		t.Errorf("changes: %s", got)
	}

	// An older set that arrives late changes nothing.
	changes = nil
	if sync(1); len(changes) != 0 {
		t.Errorf("older set applied: %v", changes)
	}

	// Far older: the gateway's clock was set back, so it is the current set.
	base := int(lateSetWindow.Microseconds())
	sync(base + 10)
	changes = nil
	sync(3, route("a", "10.71.0.0/24"), route("b", "10.70.0.0/24"))
	if len(changes) == 0 {
		t.Error("set ignored after the gateway's clock was set back")
	}

	changes = nil
	// A route that got lost comes back without the gateway, and is not reported again.
	routes = routes[:2]
	w.recheckAssignedRoutes()
	if len(changes) != 1 || lastSync(t, w) != nil {
		t.Errorf("recheck: %v", changes)
	}
	// The site's own route is gone: now the assigned one takes its place, and the gateway hears of it.
	routes = append(routes[:1], routes[2:]...)
	w.recheckAssignedRoutes()
	if data := lastSync(t, w); data == nil {
		t.Error("changed state not reported")
	}
}

// A gateway that does not send assigned routes must not make the agent remove any.
func TestRoutingSyncFromOlderGateway(t *testing.T) {
	routes := []string{"10.80.0.0/24 via 10.0.0.1 proto 202"}
	var changes []string
	kernelStub(t, &routes, &changes)
	w := Uc8RouteSyncNewAgent()
	w.handleRoutingSync(GatewayMessage{Data: map[string]interface{}{"routes": []interface{}{}}})
	w.recheckAssignedRoutes()
	if len(changes) != 0 {
		t.Errorf("changes: %v", changes)
	}
	if data := lastSync(t, w); data["success"] != true || data["assigned_routes"] != nil {
		t.Errorf("answer: %v", data)
	}
}

func TestRoutingSyncReportsAssignedRouteErrors(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(_ string, args ...string) *exec.Cmd {
		if strings.Contains(strings.Join(args, " "), "table all") {
			return exec.Command("sh", "-c", "echo 'Error: no permission'; exit 2")
		}
		return exec.Command("true")
	}
	w := Uc8RouteSyncNewAgent()
	w.handleRoutingSync(GatewayMessage{Data: map[string]interface{}{"routes": []interface{}{}, "assigned_routes": []interface{}{}}})
	data := lastSync(t, w)
	if data["success"] != false || !strings.Contains(data["error"].(string), "no permission") {
		t.Errorf("answer: %v", data)
	}
	w.recheckAssignedRoutes()
	if lastSync(t, w) != nil {
		t.Error("a failed check must not report a state")
	}
	w.handleRoutingSync(GatewayMessage{Data: map[string]interface{}{"routes": []interface{}{}, "assigned_routes": "nonsense"}})
	if data := lastSync(t, w); data["success"] != false {
		t.Errorf("unreadable set: %v", data)
	}
	execCommand = func(string, ...string) *exec.Cmd { return exec.Command("false") }
	if _, err := runIPCommand("route"); err == nil || err.Error() == "" {
		t.Errorf("silent failure: %v", err)
	}
}

func TestDiscoveredRouteKnowsAssigned(t *testing.T) {
	w := &WebSocketAgent{}
	for line, want := range map[string]bool{
		"10.1.0.0/24 via 10.0.0.1 dev eth0 proto 202 metric 5": true,
		"10.1.0.0/24 via 10.0.0.1 dev eth0 proto static":       false,
	} {
		r, err := w.parseRouteLine(line, 254)
		if err != nil || r.Assigned != want {
			t.Errorf("%s: %+v, %v", line, r, err)
		}
	}
}
