package main

import (
	"sync"

	"github.com/hoep/privycs/pkg/logger"
)

// InterfaceMeta is the authoritative, name-agnostic description of a VPN
// interface as the gateway configured it. Code that needs to know an
// interface's role / protocol / MTU MUST query the InterfaceRegistry rather
// than matching on the interface name (e.g. HasPrefix("wg") or the literal
// "wgRouter1"), which is fragile and breaks on the 2nd interface of a kind.
// See docs/agent_interface_resolver_plan.md.
type InterfaceMeta struct {
	Name     string // the live interface name (wg0, wgRouter1, tun1, ...)
	Protocol string // "wireguard" | "amneziawg" | "openvpn" | "ipsec"
	Role     string // "server" | "routing" | "overlay" | "overlay_providers" | "overlay_clients"
	MTU      int    // configured MTU (0 = unknown)
}

// InterfaceRegistry is the agent's authoritative interface-state map. It is
// populated from the gateway's per-interface config pushes (create/update) and
// pruned on delete. All access is mutex-guarded so it is safe to read from the
// many goroutines that apply routing/firewall/metrics.
type InterfaceRegistry struct {
	mu     sync.RWMutex
	byName map[string]InterfaceMeta
}

// NewInterfaceRegistry returns an empty registry.
func NewInterfaceRegistry() *InterfaceRegistry {
	return &InterfaceRegistry{byName: make(map[string]InterfaceMeta)}
}

// Upsert records or updates an interface's metadata. A zero-valued field in m
// does NOT overwrite an existing non-zero value, so partial updates arriving
// from different config commands (one carries role, another carries mtu) merge
// instead of clobbering. An empty Name is ignored.
func (r *InterfaceRegistry) Upsert(m InterfaceMeta) {
	if r == nil || m.Name == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	existing := r.byName[m.Name]
	if m.Protocol == "" {
		m.Protocol = existing.Protocol
	}
	if m.Role == "" {
		m.Role = existing.Role
	}
	if m.MTU == 0 {
		m.MTU = existing.MTU
	}
	r.byName[m.Name] = m
}

// Remove drops an interface from the registry (on delete).
func (r *InterfaceRegistry) Remove(name string) {
	if r == nil || name == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.byName, name)
}

// Resolve returns the metadata for an interface and whether it is known.
// Callers MUST handle the not-known case with an explicit fallback rather than
// falling back to a name match.
func (r *InterfaceRegistry) Resolve(name string) (InterfaceMeta, bool) {
	if r == nil {
		return InterfaceMeta{}, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.byName[name]
	return m, ok
}

// Filter returns all interfaces matching pred, in unspecified order.
func (r *InterfaceRegistry) Filter(pred func(InterfaceMeta) bool) []InterfaceMeta {
	if r == nil || pred == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []InterfaceMeta
	for _, m := range r.byName {
		if pred(m) {
			out = append(out, m)
		}
	}
	return out
}

// ByRole returns all interfaces with the given role.
func (r *InterfaceRegistry) ByRole(role string) []InterfaceMeta {
	return r.Filter(func(m InterfaceMeta) bool { return m.Role == role })
}

// ByProtocol returns all interfaces with the given protocol.
func (r *InterfaceRegistry) ByProtocol(protocol string) []InterfaceMeta {
	return r.Filter(func(m InterfaceMeta) bool { return m.Protocol == protocol })
}

// Len returns the number of known interfaces.
func (r *InterfaceRegistry) Len() int {
	if r == nil {
		return 0
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.byName)
}

// registerInterfaceFromArgs extracts the interface name, role and MTU from a
// config command's args and records them under the given protocol. Missing
// fields are left zero and merged by later upserts. This is the single
// population entry point the create/update config handlers call.
func (w *WebSocketAgent) registerInterfaceFromArgs(args map[string]interface{}, protocol string) {
	if w == nil || w.interfaceRegistry == nil || args == nil {
		return
	}
	name := getInterfaceNameFromArgs(args)
	if name == "" {
		return
	}
	role, _ := args["interface_role"].(string)
	mtu := 0
	switch v := args["mtu"].(type) {
	case float64:
		mtu = int(v)
	case int:
		mtu = v
	}
	w.interfaceRegistry.Upsert(InterfaceMeta{Name: name, Protocol: protocol, Role: role, MTU: mtu})
	logger.Info("[InterfaceRegistry] registered %s: role=%q protocol=%q mtu=%d", name, role, protocol, mtu)
}

// unregisterInterface drops an interface from the registry (delete handlers).
func (w *WebSocketAgent) unregisterInterface(args map[string]interface{}) {
	if w == nil || w.interfaceRegistry == nil {
		return
	}
	if name := getInterfaceNameFromArgs(args); name != "" {
		w.interfaceRegistry.Remove(name)
	}
}

// handleInterfaceInventory records the gateway's WireGuard interface inventory,
// pushed on every (re)connect. Metadata only -- no config is applied. This keeps
// the registry populated after an agent restart, when WG configs would otherwise
// not be re-pushed until the next interface edit.
func (w *WebSocketAgent) handleInterfaceInventory(msg GatewayMessage) {
	if w == nil || w.interfaceRegistry == nil {
		return
	}
	raw, ok := msg.Data["interfaces"].([]interface{})
	if !ok {
		return
	}
	count := 0
	for _, item := range raw {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := m["interface_name"].(string)
		if name == "" {
			continue
		}
		role, _ := m["interface_role"].(string)
		protocol, _ := m["protocol"].(string)
		mtu := 0
		switch v := m["mtu"].(type) {
		case float64:
			mtu = int(v)
		case int:
			mtu = v
		}
		w.interfaceRegistry.Upsert(InterfaceMeta{Name: name, Protocol: protocol, Role: role, MTU: mtu})
		count++
	}
	logger.Info("[InterfaceRegistry] inventory from gateway: %d WireGuard interfaces", count)

	// Re-apply the name-agnostic s2s egress MSS clamp now that the routing
	// interfaces are known. Important after a restart: the inventory is the
	// first time the registry is populated, before any routing event fires.
	if count > 0 {
		w.ensureS2SEgressMSSClamp()
	}
}
