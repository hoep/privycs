package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// Exit key drift check.
//
// A WireGuard provider exit is only reachable when the agent runs the SAME local
// private key the database holds (the provider registered its public key). Two
// things on the agent can drift away from the database without anyone noticing:
// the key of the running interface and the key in the config on disk (the
// agent's own recovery restarts from disk, so a drifted file keeps coming back).
//
// The agent reports the PUBLIC keys of both with every peer health report
// (private keys never leave the agent). The gateway derives the expected public
// key from the database, compares, and on a mismatch logs, records a system
// event and re-applies the config from the database -- at most once per exit per
// exitKeyDriftRepairCooldown so a repair that does not stick cannot loop.

const exitKeyDriftRepairCooldown = time.Hour

// exitKeyDriftResult describes which agent-side key differs from the database.
type exitKeyDriftResult struct {
	LiveDiffers   bool
	ConfigDiffers bool
}

// Drifted reports whether any agent-side key differs from the expected one.
func (r exitKeyDriftResult) Drifted() bool { return r.LiveDiffers || r.ConfigDiffers }

// String names the drifted locations, e.g. "running interface, config file".
func (r exitKeyDriftResult) String() string {
	var parts []string
	if r.LiveDiffers {
		parts = append(parts, "running interface")
	}
	if r.ConfigDiffers {
		parts = append(parts, "config file")
	}
	return strings.Join(parts, ", ")
}

// evaluateExitKeyDrift compares the expected public key with the keys the agent
// reported. An empty reported key means "not reported" (older agent, interface
// down, file unreadable) and is never treated as drift; an empty expected key
// means the database holds no key, in which case nothing can be judged.
func evaluateExitKeyDrift(expected, live, config string) exitKeyDriftResult {
	if expected == "" {
		return exitKeyDriftResult{}
	}
	return exitKeyDriftResult{
		LiveDiffers:   live != "" && live != expected,
		ConfigDiffers: config != "" && config != expected,
	}
}

// keyPrefix shortens a public key for logs and events.
func keyPrefix(pub string) string {
	if len(pub) > 8 {
		return pub[:8] + "..."
	}
	return pub
}

// cachedExpectedKey memoises the public key derived from one encrypted value, so
// a health report does not decrypt every exit's key on every cycle.
type cachedExpectedKey struct {
	encrypted string
	public    string
}

// exitKeyDriftChecker holds the derivation cache and the per-exit repair state.
type exitKeyDriftChecker struct {
	mu         sync.Mutex
	expected   map[string]cachedExpectedKey
	lastRepair map[string]time.Time
	inFlight   map[string]bool
	cooldown   time.Duration
	now        func() time.Time
}

func newExitKeyDriftChecker(cooldown time.Duration) *exitKeyDriftChecker {
	return &exitKeyDriftChecker{
		expected:   make(map[string]cachedExpectedKey),
		lastRepair: make(map[string]time.Time),
		inFlight:   make(map[string]bool),
		cooldown:   cooldown,
		now:        time.Now,
	}
}

// exitKeyDrift is the process-wide checker used by the peer health handler.
var exitKeyDrift = newExitKeyDriftChecker(exitKeyDriftRepairCooldown)

func exitKeyDriftID(agentID, peerName string) string { return agentID + "|" + peerName }

// expectedPublicKey returns the public key for an encrypted private key, deriving
// it with decrypt only when the encrypted value changed since the last call.
func (c *exitKeyDriftChecker) expectedPublicKey(id, encrypted string, decrypt func(string) (string, error)) (string, error) {
	c.mu.Lock()
	if e, ok := c.expected[id]; ok && e.encrypted == encrypted {
		c.mu.Unlock()
		return e.public, nil
	}
	c.mu.Unlock()

	plain, err := decrypt(encrypted)
	if err != nil {
		return "", err
	}
	pub, err := wgPublicFromPrivate(plain)
	if err != nil {
		return "", err
	}

	c.mu.Lock()
	c.expected[id] = cachedExpectedKey{encrypted: encrypted, public: pub}
	c.mu.Unlock()
	return pub, nil
}

// tryStartRepair reserves a repair slot for an exit. It refuses while a repair is
// running or within the cooldown after the last one.
func (c *exitKeyDriftChecker) tryStartRepair(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.inFlight[id] {
		return false
	}
	if last, ok := c.lastRepair[id]; ok && c.now().Sub(last) < c.cooldown {
		return false
	}
	c.inFlight[id] = true
	c.lastRepair[id] = c.now()
	return true
}

// finishRepair releases the in-flight reservation of an exit.
func (c *exitKeyDriftChecker) finishRepair(id string) {
	c.mu.Lock()
	delete(c.inFlight, id)
	c.mu.Unlock()
}

// checkExitKeyDrift compares the agent-reported public keys of one WireGuard
// provider exit with the database and starts a repair on a mismatch. Old agents
// report no keys; they are skipped without a database lookup.
func (g *Gateway) checkExitKeyDrift(ctx context.Context, agentID, peerName, livePub, configPub string) {
	if livePub == "" && configPub == "" {
		return
	}
	if g.dbManager == nil || g.agentKeyManager == nil {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	peerID, interfaceID, enc, err := repository.NewPeerHealthSQL(db).GetWGProviderPeerKey(ctx, agentID, peerName)
	if err != nil || enc == "" {
		return
	}

	id := exitKeyDriftID(agentID, peerName)
	expected, err := exitKeyDrift.expectedPublicKey(id, enc, func(e string) (string, error) {
		plain, aerr := g.agentKeyManager.DecryptWithAgentKey(agentID, e)
		if aerr == nil {
			return plain, nil
		}
		return g.agentKeyManager.decryptKey(e)
	})
	if err != nil {
		logger.Warning("[ExitKeyDrift] %s on %s: cannot derive expected key: %v", peerName, agentID, err)
		return
	}

	result := evaluateExitKeyDrift(expected, livePub, configPub)
	if !result.Drifted() {
		return
	}

	msg := fmt.Sprintf("Exit %s: key on agent differs from database (%s). expected %s, running %s, config %s",
		peerName, result, keyPrefix(expected), keyPrefix(livePub), keyPrefix(configPub))
	logger.Warning("[ExitKeyDrift] %s on %s", msg, agentID)

	if !exitKeyDrift.tryStartRepair(id) {
		return
	}
	g.logExitKeyDriftEvent(agentID, peerName, "exit_key_drift_detected", "warning", false, msg)

	startExitKeyDriftRepair(g, agentID, peerName, peerID, interfaceID, id)
}

// startExitKeyDriftRepair runs the repair in the background. A DI seam so
// tests can observe the decision without starting a goroutine.
var startExitKeyDriftRepair = func(g *Gateway, agentID, peerName string, peerID, interfaceID int, id string) {
	go g.repairExitKeyDrift(agentID, peerName, peerID, interfaceID, id)
}

// repairExitKeyDrift re-applies the exit's config from the database.
func (g *Gateway) repairExitKeyDrift(agentID, peerName string, peerID, interfaceID int, id string) {
	defer exitKeyDrift.finishRepair(id)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	manager := NewOverlayNamespaceManager(g.dbManager.GetDB, g)
	if err := manager.ReapplyWireGuardConfig(ctx, peerID, interfaceID); err != nil {
		msg := fmt.Sprintf("Exit %s: re-applying the config from the database failed: %v", peerName, err)
		logger.Warning("[ExitKeyDrift] %s on %s", msg, agentID)
		g.logExitKeyDriftEvent(agentID, peerName, "exit_key_drift_repair_failed", "error", false, msg)
		return
	}
	msg := fmt.Sprintf("Exit %s: config re-applied from the database", peerName)
	logger.Info("[ExitKeyDrift] %s on %s", msg, agentID)
	g.logExitKeyDriftEvent(agentID, peerName, "exit_key_drift_repaired", "info", true, msg)
}

func (g *Gateway) logExitKeyDriftEvent(agentID, peerName, eventType, severity string, success bool, msg string) {
	_ = g.LogSystemEvent(&SystemActivityEvent{
		EventType:     eventType,
		EventCategory: "configuration",
		Severity:      severity,
		Success:       success,
		TargetType:    "overlay_exit",
		TargetID:      peerName,
		TargetName:    peerName,
		ErrorMessage:  msg,
		Metadata:      map[string]interface{}{"agent_id": agentID},
	})
}
