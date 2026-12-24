package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/assignedroutes"
	"github.com/hoep/privycs/pkg/logger"
)

// assignedRoutesState holds the routes the gateway assigned to this site. They
// are applied when the gateway sends them and checked again with every route
// discovery, because a route disappears with the interface it uses.
type assignedRoutesState struct {
	mu       sync.Mutex
	known    bool // the gateway has sent a set; before that nothing is touched
	revision int64
	routes   []assignedroutes.Route
	reported []assignedroutes.Result
}

// lateSetWindow is how far a set may lie before the current one to count as one
// that was overtaken on the way. The revision is the gateway's clock; a set much
// older than that means the clock was set back, and the set is the current one.
const lateSetWindow = 10 * time.Minute

// runIPCommand runs `ip` and returns its output. The error carries what the
// tool said, which is what the gateway shows.
func runIPCommand(args ...string) (string, error) {
	out, err := execCommand("ip", args...).CombinedOutput() // #nosec G204 -- arguments are built from parsed prefixes, addresses, numbers and a checked interface name
	if err != nil {
		reason := strings.TrimSpace(string(out))
		if reason == "" {
			reason = err.Error()
		}
		return "", fmt.Errorf("%s", strings.TrimPrefix(reason, "Error: "))
	}
	return string(out), nil
}

// applyAssignedRoutes takes over a new set from the gateway. A message without
// one comes from an older gateway and changes nothing. ok is false then.
func (w *WebSocketAgent) applyAssignedRoutes(data map[string]interface{}) (results []assignedroutes.Result, removed int, ok bool, err error) {
	raw, present := data["assigned_routes"]
	if !present {
		return nil, 0, false, nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, 0, true, err
	}
	var routes []assignedroutes.Route
	if err := json.Unmarshal(encoded, &routes); err != nil {
		return nil, 0, true, fmt.Errorf("assigned routes not readable: %w", err)
	}
	revision := int64(0)
	if v, isNumber := data["assigned_revision"].(float64); isNumber {
		revision = int64(v)
	}

	s := &w.assignedRoutes
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.known && revision < s.revision && s.revision-revision < lateSetWindow.Microseconds() {
		logger.Info("Assigned routes: older set ignored")
		return s.reported, 0, true, nil
	}
	s.known, s.revision, s.routes = true, revision, routes
	results, removed, err = assignedroutes.Reconcile(runIPCommand, assignedroutes.AgentProto, routes)
	s.reported = results
	return results, removed, true, err
}

// recheckAssignedRoutes puts back assigned routes that got lost, and tells the
// gateway if the state of any of them changed.
func (w *WebSocketAgent) recheckAssignedRoutes() {
	s := &w.assignedRoutes
	s.mu.Lock()
	if !s.known {
		s.mu.Unlock()
		return
	}
	results, removed, err := assignedroutes.Reconcile(runIPCommand, assignedroutes.AgentProto, s.routes)
	changed := err == nil && !reflect.DeepEqual(results, s.reported)
	if err == nil {
		s.reported = results
	}
	s.mu.Unlock()

	if err != nil {
		logger.Warning("Assigned routes could not be checked: %v", err)
		return
	}
	if changed {
		w.sendRoutingSyncResult(true, 0, removed, "", results)
	}
}
