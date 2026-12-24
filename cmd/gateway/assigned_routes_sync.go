package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/assignedroutes"
	"github.com/hoep/privycs/pkg/logger"
)

// gatewayHostTarget is the target of an assignment for the gateway's own host.
const gatewayHostTarget = "gateway"

// routeStatePending is the state of an assigned route whose site has not
// answered yet or is offline.
const routeStatePending = "pending"

// assignedRouteStates holds what each site made of its assigned routes, and
// what the gateway found out about the WireGuard peers behind them. It is kept
// in memory: every site reports again when it connects.
type assignedRouteStates struct {
	mu     sync.Mutex
	sites  map[string]map[string]assignedroutes.Result
	peers  map[string]map[string]string
	syncMu sync.Mutex // one resync at a time
	peerMu sync.Mutex // one change of the peers behind the routes at a time
}

func assignedRouteKey(assignmentID, destination string) string {
	return assignmentID + "|" + wgEntryKey(destination)
}

func (s *assignedRouteStates) setSite(agentID string, results []assignedroutes.Result) {
	byKey := make(map[string]assignedroutes.Result, len(results))
	for _, r := range results {
		byKey[assignedRouteKey(r.AssignmentID, r.Destination)] = r
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sites == nil {
		s.sites = map[string]map[string]assignedroutes.Result{}
	}
	s.sites[agentID] = byKey
}

func (s *assignedRouteStates) setPeers(agentID string, problems map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.peers == nil {
		s.peers = map[string]map[string]string{}
	}
	s.peers[agentID] = problems
}

// kept tells which routes of a site gave way to a route of its own. reported
// is false until the site has answered.
func (s *assignedRouteStates) kept(agentID string) (keys map[string]bool, reported bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	results, reported := s.sites[agentID]
	keys = map[string]bool{}
	for key, r := range results {
		if r.State == assignedroutes.StateKept {
			keys[key] = true
		}
	}
	return keys, reported
}

func (s *assignedRouteStates) peerProblem(agentID, key string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.peers[agentID][key]
}

// get returns the state of a route on a site. A route that is in place but
// whose tunnel does not accept the destination carries no traffic.
func (s *assignedRouteStates) get(agentID, assignmentID, destination string) (state, detail string) {
	key := assignedRouteKey(assignmentID, destination)
	s.mu.Lock()
	defer s.mu.Unlock()
	r, reported := s.sites[agentID][key]
	if !reported {
		return routeStatePending, ""
	}
	if problem := s.peers[agentID][key]; problem != "" && (r.State == assignedroutes.StateActive || r.State == assignedroutes.StatePresent) {
		return assignedroutes.StateFailed, problem
	}
	return r.State, r.Detail
}

// assignedRoutesFor turns the expanded assignments into what the reconciler
// and the agents take.
func assignedRoutesFor(routes []AgentRouteExpanded) []assignedroutes.Route {
	out := make([]assignedroutes.Route, 0, len(routes))
	for _, r := range routes {
		out = append(out, assignedroutes.Route{
			AssignmentID: r.AssignmentID.String(),
			Destination:  r.DestinationCIDR,
			Gateway:      derefString(r.Gateway),
			Interface:    derefString(r.InterfaceName),
			Metric:       r.Metric,
			Table:        r.RoutingTableID,
		})
	}
	return out
}

// runGatewayIP runs `ip` on the gateway host.
func runGatewayIP(args ...string) (string, error) {
	if testing.Testing() {
		return "", fmt.Errorf("tests must not touch the host's routes")
	}
	out, err := exec.Command("sudo", append([]string{"-n", "ip"}, args...)...).CombinedOutput() // #nosec G204 -- arguments are built from parsed prefixes, addresses, numbers and a checked interface name
	if err != nil {
		reason := strings.TrimSpace(string(out))
		if reason == "" {
			reason = err.Error()
		}
		return "", fmt.Errorf("%s", strings.TrimPrefix(reason, "Error: "))
	}
	return string(out), nil
}

// gatewayIP is replaced in tests.
var gatewayIP assignedroutes.Run = runGatewayIP

// applyGatewayRouting brings the gateway host's own routing table to the
// routes assigned to it.
func (g *Gateway) applyGatewayRouting(ctx context.Context) error {
	if g.connectionPool == nil {
		return fmt.Errorf("connection pool not initialized")
	}
	routes, err := (&RoutingRepository{connectionPool: g.connectionPool}).GetAssignedRoutesForAgent(ctx, gatewayHostTarget)
	if err != nil {
		return fmt.Errorf("failed to query assigned routes: %w", err)
	}
	results, removed, err := assignedroutes.Reconcile(gatewayIP, assignedroutes.GatewayProto, assignedRoutesFor(routes))
	if results != nil {
		g.assignedRoutes.setSite(gatewayHostTarget, results)
	}
	active, failed := 0, []string{}
	for _, r := range results {
		switch r.State {
		case assignedroutes.StateActive:
			active++
		case assignedroutes.StateFailed:
			failed = append(failed, r.Destination+": "+r.Detail)
		}
	}
	if err == nil && len(failed) > 0 {
		err = fmt.Errorf("%s", strings.Join(failed, "; "))
	}
	message := ""
	if err != nil {
		message = err.Error()
	}
	g.storeRoutingSyncStatus(gatewayHostTarget, err == nil, active, removed, message)
	return err
}

// assignedRoutesRecheckInterval is how often the gateway host's own routes are
// checked. They go away with the interface they use.
const assignedRoutesRecheckInterval = time.Minute

// startGatewayRouting applies the gateway host's assigned routes and keeps
// them in place.
func (g *Gateway) startGatewayRouting() {
	last := ""
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		g.assignedRoutes.syncMu.Lock()
		err := g.applyGatewayRouting(ctx)
		g.assignedRoutes.syncMu.Unlock()
		cancel()
		message := ""
		if err != nil {
			message = err.Error()
		}
		if message != last {
			if err != nil {
				logger.Warning("[Gateway] Assigned routes of this host: %v", err)
			} else {
				logger.Info("[Gateway] Assigned routes of this host are in place")
			}
			last = message
		}
		// A peer edited in the meantime may have lost the network of a route.
		for _, agent := range g.connectedAgentsSnapshot() {
			g.syncAssignedPeerNetworks(context.Background(), agent.ID)
		}
		time.Sleep(assignedRoutesRecheckInterval)
	}
}

// resyncAssignedRoutes brings a changed template, assignment, group or network
// to the gateway host and to every connected site. Sites that are offline get
// it when they connect.
func (g *Gateway) resyncAssignedRoutes(ctx context.Context) {
	if g == nil || g.connectionPool == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	g.assignedRoutes.syncMu.Lock()
	defer g.assignedRoutes.syncMu.Unlock()

	if err := g.applyGatewayRouting(ctx); err != nil {
		logger.Warning("[RoutingAPI] Assigned routes of the gateway host: %v", err)
	}
	for _, agent := range g.connectedAgentsSnapshot() {
		g.sendRoutingSync(agent, false)
	}
}

func (g *Gateway) connectedAgentsSnapshot() []*AgentConnection {
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()
	agents := make([]*AgentConnection, 0, len(g.agents))
	for _, agent := range g.agents {
		if agent.Conn != nil && agent.Authenticated {
			agents = append(agents, agent)
		}
	}
	return agents
}

// sendRoutingSync sends a site its assigned routes. With discovered, which is
// for a site that has just connected, it also gets the routes it had itself
// before, so that it can put back those that are gone.
func (g *Gateway) sendRoutingSync(agent *AgentConnection, discovered bool) {
	if g.connectionPool == nil {
		logger.Warning("Cannot send routing sync to agent %s - connection pool not initialized", agent.ID)
		return
	}
	repo := &RoutingRepository{connectionPool: g.connectionPool}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Taken before the read: a set read later has the higher number, and the
	// agent ignores an older one that arrives late.
	revision := time.Now().UnixMicro()
	assigned, err := repo.GetAssignedRoutesForAgent(ctx, agent.ID)
	if err != nil {
		logger.Error("Failed to query assigned routes for agent %s: %v", agent.ID, err)
		g.sendRoutingSyncError(agent, err.Error())
		return
	}
	own := []AgentRouteExpanded{}
	if discovered {
		if own, err = repo.GetRestorableRoutesForAgent(ctx, agent.ID); err != nil {
			logger.Error("Failed to query routes for agent %s: %v", agent.ID, err)
			g.sendRoutingSyncError(agent, err.Error())
			return
		}
	}

	if err := agent.SendMessage(GatewayMessage{
		Type:      MessageTypeRoutingSync,
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"routes":            own,
			"route_count":       len(own),
			"assigned_routes":   assignedRoutesFor(assigned),
			"assigned_revision": revision,
			"sync_time":         time.Now().Unix(),
		},
	}); err != nil {
		logger.Error("Failed to send routing sync to agent %s: %v", agent.ID, err)
		return
	}
	logger.Info("Routing sync sent to agent %s: %d own routes, %d assigned routes", agent.ID, len(own), len(assigned))
}

// storeAssignedRouteResults keeps what a site reports about its assigned routes.
func (g *Gateway) storeAssignedRouteResults(agentID string, data map[string]interface{}) {
	raw, ok := data["assigned_routes"]
	if !ok || raw == nil {
		return
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return
	}
	var results []assignedroutes.Result
	if err := json.Unmarshal(encoded, &results); err != nil {
		logger.Warning("Agent %s: unreadable result for its assigned routes: %v", agentID, err)
		return
	}
	g.assignedRoutes.setSite(agentID, results)
	// Not in the caller's goroutine: it is the one that reads the site's answers.
	go g.syncAssignedPeerNetworks(context.Background(), agentID)
}

// AssignedRouteStatus is the state of one assigned route on one site.
type AssignedRouteStatus struct {
	AssignmentID    string `json:"assignment_id"`
	TargetType      string `json:"target_type"`
	AgentID         string `json:"agent_id"`
	TemplateName    string `json:"template_name"`
	DestinationCIDR string `json:"destination_cidr"`
	DestinationName string `json:"destination_name"`
	Gateway         string `json:"gateway"`
	InterfaceName   string `json:"interface_name"`
	Metric          int    `json:"metric"`
	RoutingTableID  int    `json:"routing_table_id"`
	State           string `json:"state"`
	Detail          string `json:"detail,omitempty"`
}

func (g *Gateway) assignedRouteStatuses(routes []AgentRouteExpanded) []AssignedRouteStatus {
	out := make([]AssignedRouteStatus, 0, len(routes))
	for _, r := range routes {
		s := AssignedRouteStatus{
			AssignmentID: r.AssignmentID.String(), TargetType: r.TargetType, AgentID: r.AgentID, TemplateName: r.TemplateName,
			DestinationCIDR: r.DestinationCIDR, DestinationName: r.DestinationName,
			Gateway: strings.TrimSuffix(strings.TrimSuffix(derefString(r.Gateway), "/32"), "/128"), InterfaceName: derefString(r.InterfaceName),
			Metric: r.Metric, RoutingTableID: r.RoutingTableID, State: routeStatePending,
		}
		if g != nil {
			s.State, s.Detail = g.assignedRoutes.get(r.AgentID, s.AssignmentID, r.DestinationCIDR)
			if r.AgentID != gatewayHostTarget && g.GetAgentByID(r.AgentID) == nil {
				s.State, s.Detail = routeStatePending, "the site is offline; it gets the route when it connects"
			}
		}
		out = append(out, s)
	}
	return out
}
