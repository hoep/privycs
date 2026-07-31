package main

import (
	"github.com/hoep/privycs/pkg/logger"
)

// Verification that applied routes actually reached the kernel.
//
// applyRoutingChanges used to be followed straight by a success response: the
// agent reported what it had ATTEMPTED, not what the kernel ended up with. A
// route that `ip route add` accepted but the kernel dropped -- a device that
// disappeared between the delta and the apply, a table that no longer exists, a
// conflicting entry installed by something else -- was reported as installed.
// That is the same defect class as a handler claiming success for work it did
// not do, one layer down.
//
// The check re-reads the routing tables and looks for each desired route. That
// is kernel truth: no ICMP, so a gateway that drops ping cannot produce a false
// alarm, and no dependency on anything being reachable at the moment of the
// check.
//
// There is deliberately NO rollback here. A missing route means the state is
// incomplete, not wrong, and the answer to incomplete state is to report it so
// it can be re-sent -- not to start deleting. A reconciler that removes what is
// absent from its own desired view destroys live routing whenever that view is
// itself incomplete, which has taken this system down before.

// RouteVerificationResult reports which desired routes the kernel actually holds.
type RouteVerificationResult struct {
	Success    bool     `json:"success"`
	VerifiedOK []string `json:"verified_ok"`
	Missing    []string `json:"missing"`
	Error      string   `json:"error,omitempty"`
}

// verifyRoutesInKernel checks that every route the agent was asked to install is
// present in the kernel's routing tables.
//
// Only routes that were meant to be ADDED are checked. Routes the delta left
// untouched were already present and re-reading them proves nothing, and a
// removal is verified by its absence, which the same query would report as
// success for the wrong reason.
//
// A failure to read the routing table returns Success=false with the error
// rather than an empty verification: being unable to check is not the same as
// having checked and found everything, and reporting the latter would be the
// exact lie this function exists to prevent.
func (w *WebSocketAgent) verifyRoutesInKernel(expected []AgentRouteExpanded) RouteVerificationResult {
	result := RouteVerificationResult{
		Success:    true,
		VerifiedOK: []string{},
		Missing:    []string{},
	}
	if len(expected) == 0 {
		return result
	}

	actual, err := w.getCurrentKernelRoutes()
	if err != nil {
		return RouteVerificationResult{
			Success: false,
			Error:   "could not read the routing table to verify: " + err.Error(),
		}
	}

	present := make(map[string]bool, len(actual))
	for _, route := range actual {
		present[w.getRouteKey(route.DestinationCIDR, route.RoutingTableID)] = true
	}

	for _, route := range expected {
		key := w.getRouteKey(route.DestinationCIDR, route.RoutingTableID)
		if present[key] {
			result.VerifiedOK = append(result.VerifiedOK, route.DestinationCIDR)
			continue
		}
		result.Missing = append(result.Missing, route.DestinationCIDR)
		result.Success = false
	}

	if !result.Success {
		logger.Warning("Route verification: %d of %d routes are NOT in the kernel: %v",
			len(result.Missing), len(expected), result.Missing)
	} else {
		logger.Debug("Route verification: all %d routes present in the kernel", len(result.VerifiedOK))
	}
	return result
}
