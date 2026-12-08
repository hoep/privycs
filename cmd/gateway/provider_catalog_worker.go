package main

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/providercatalog"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// Provider catalog check.
//
// For every overlay provider interface with a catalog selected, the worker
// fetches the provider's public server list and compares it with the
// interface's exits (providercatalog.Evaluate). It records the result per exit
// and, when catalog_auto_update_endpoint is on, re-points exits whose server
// moved to a new address and re-applies their config. Servers that are gone or
// deactivated are only reported, with a replacement suggestion -- replacing a
// server and anything about keys stays a manual decision.
//
// It also counts, per local key, the deployed exits whose server is current and
// warns when that exceeds the interface's max_connections_per_key (Mullvad
// rejects a key used on too many servers at once), and -- for providers with an
// identity service -- asks the agent which server each deployed exit's traffic
// really leaves from (exit_identity_check).

const (
	providerCatalogInterval     = 1 * time.Hour
	providerCatalogInitialDelay = 2 * time.Minute
	// providerCatalogMaxReapply caps tunnel restarts per interface and run.
	providerCatalogMaxReapply = 10
)

// catalogKeyLoad is the number of deployed, reachable exits sharing one key.
type catalogKeyLoad struct {
	KeyPrefix string `json:"key_prefix"`
	Active    int    `json:"active"`
	Limit     int    `json:"limit"`
	Over      bool   `json:"over_limit"`
	// TotalActive counts the key's reachable exits on ALL catalog interfaces
	// (all agents): the provider's limit applies per key, not per agent.
	TotalActive int  `json:"total_active"`
	OverTotal   bool `json:"over_total"`
}

// catalogSummary is the result of the last check of one interface.
type catalogSummary struct {
	InterfaceID int              `json:"interface_id"`
	Catalog     string           `json:"catalog"`
	CheckedAt   time.Time        `json:"checked_at"`
	Error       string           `json:"error,omitempty"`
	Counts      map[string]int   `json:"counts"`
	Updated     int              `json:"endpoints_updated"`
	KeyLoad     []catalogKeyLoad `json:"key_load"`
}

// ProviderCatalogWorker runs the periodic catalog check.
type ProviderCatalogWorker struct {
	g        *Gateway
	trigger  chan struct{}
	stop     chan struct{}
	mu       sync.Mutex
	runMu    sync.Mutex
	summary  map[int]catalogSummary
	accounts *accountInventory // device inventory of the current run
	interval time.Duration
	delay    time.Duration
}

// providerCatalog is the process-wide worker (nil until the gateway starts it).
var providerCatalog *ProviderCatalogWorker

// NewProviderCatalogWorker creates the worker.
func NewProviderCatalogWorker(g *Gateway) *ProviderCatalogWorker {
	return &ProviderCatalogWorker{
		g:        g,
		trigger:  make(chan struct{}, 1),
		stop:     make(chan struct{}),
		summary:  map[int]catalogSummary{},
		interval: providerCatalogInterval,
		delay:    providerCatalogInitialDelay,
	}
}

// Start runs the loop until Stop.
func (w *ProviderCatalogWorker) Start() {
	timer := time.NewTimer(w.delay)
	defer timer.Stop()
	for {
		select {
		case <-w.stop:
			return
		case <-timer.C:
			timer.Reset(w.interval)
		case <-w.trigger:
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		w.RunOnce(ctx)
		cancel()
	}
}

// Stop ends the loop.
func (w *ProviderCatalogWorker) Stop() { close(w.stop) }

// Trigger requests a check soon (non-blocking; coalesces repeated triggers).
func (w *ProviderCatalogWorker) Trigger() {
	select {
	case w.trigger <- struct{}{}:
	default:
	}
}

// Summary returns the last result of one interface.
func (w *ProviderCatalogWorker) Summary(interfaceID int) (catalogSummary, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	s, ok := w.summary[interfaceID]
	return s, ok
}

// RunOnce checks every interface with a catalog selected.
func (w *ProviderCatalogWorker) RunOnce(ctx context.Context) {
	w.runMu.Lock()
	defer w.runMu.Unlock()
	if w.g == nil || w.g.dbManager == nil || w.g.dbManager.GetDB() == nil {
		return
	}
	repo := repository.NewProviderCatalogSQL(w.g.dbManager.GetDB())
	ifaces, err := repo.ListCatalogInterfaces(ctx)
	if err != nil {
		logger.Warning("[ProviderCatalog] listing interfaces failed: %v", err)
		return
	}
	w.accounts = w.syncProviderAccounts(ctx, repo)
	relaysByCatalog := map[string][]providercatalog.Relay{}
	fetchErr := map[string]error{}
	var checked []catalogSummary
	for _, ci := range ifaces {
		cat := providercatalog.Get(ci.Catalog)
		if cat == nil {
			w.store(catalogSummary{InterfaceID: ci.ID, Catalog: ci.Catalog, CheckedAt: time.Now(),
				Error: fmt.Sprintf("unknown catalog %q", ci.Catalog)})
			continue
		}
		if _, done := relaysByCatalog[cat.Name()]; !done && fetchErr[cat.Name()] == nil {
			relays, ferr := cat.Fetch(ctx)
			if ferr != nil {
				fetchErr[cat.Name()] = ferr
				logger.Warning("[ProviderCatalog] fetching %s failed: %v", cat.Name(), ferr)
			} else {
				relaysByCatalog[cat.Name()] = relays
			}
		}
		if ferr := fetchErr[cat.Name()]; ferr != nil {
			w.store(catalogSummary{InterfaceID: ci.ID, Catalog: ci.Catalog, CheckedAt: time.Now(), Error: ferr.Error()})
			continue
		}
		checked = append(checked, w.checkInterface(ctx, repo, ci, relaysByCatalog[cat.Name()]))
	}
	for _, sum := range applyKeyTotals(checked) {
		w.store(sum)
	}
}

func (w *ProviderCatalogWorker) store(s catalogSummary) {
	w.mu.Lock()
	w.summary[s.InterfaceID] = s
	w.mu.Unlock()
}

// reapplyExitConfig re-applies an exit's config from the database. A DI seam
// so tests do not need a connected agent.
var reapplyExitConfig = func(g *Gateway, ctx context.Context, peerID, interfaceID int) error {
	return NewOverlayNamespaceManager(g.dbManager.GetDB, g).ReapplyWireGuardConfig(ctx, peerID, interfaceID)
}

// checkInterface evaluates and records one interface.
func (w *ProviderCatalogWorker) checkInterface(ctx context.Context, repo *repository.ProviderCatalogSQL,
	ci repository.CatalogInterface, relays []providercatalog.Relay) catalogSummary {
	sum := catalogSummary{InterfaceID: ci.ID, Catalog: ci.Catalog, CheckedAt: time.Now(), Counts: map[string]int{}}
	exits, err := repo.ListCatalogExits(ctx, ci.ID)
	if err != nil {
		sum.Error = err.Error()
		return sum
	}
	refs := make([]providercatalog.Exit, 0, len(exits))
	byID := map[int]repository.CatalogExit{}
	for _, e := range exits {
		refs = append(refs, providercatalog.Exit{ID: e.ID, Name: e.Name, PublicKey: e.ServerPublicKey, Endpoint: e.Endpoint})
		byID[e.ID] = e
	}

	reachable := map[int]bool{}
	reapplied := 0
	findings := providercatalog.Evaluate(refs, relays)
	identity := w.exitIdentities(ci, findings, byID, relays)
	for _, f := range findings {
		status, note := f.Status, f.Note()
		switch f.Status {
		case providercatalog.StatusOK:
			reachable[f.Exit.ID] = true
			if r, ok := identity[f.Exit.ID]; ok {
				status, note = r[0], r[1]
				if status == providercatalog.StatusIdentityMismatch {
					identityBlockExit(w.g, ci.AgentID, f.Exit.Name)
				}
			} else if st, n, ok := w.accountCheck(ctx, repo, ci, byID[f.Exit.ID], w.accounts, &reapplied); ok {
				status, note = st, n
			}
		case providercatalog.StatusEndpointChanged:
			note = fmt.Sprintf("new address %s (was %s)", f.NewEndpoint, f.Exit.Endpoint)
			if ci.AutoUpdateEndpoint && (reapplied < providerCatalogMaxReapply || !byID[f.Exit.ID].Active) {
				if w.updateEndpoint(ctx, repo, ci, f, byID[f.Exit.ID].Active) {
					status = "endpoint_updated"
					note = fmt.Sprintf("address updated %s -> %s on %s", f.Exit.Endpoint, f.NewEndpoint, time.Now().Format("2006-01-02"))
					reachable[f.Exit.ID] = true
					sum.Updated++
					if byID[f.Exit.ID].Active {
						reapplied++
					}
				}
			}
		}
		sum.Counts[status]++
		if err := repo.SetExitCatalogStatus(ctx, f.Exit.ID, status, note); err != nil {
			logger.Warning("[ProviderCatalog] storing status of %s failed: %v", f.Exit.Name, err)
		}
	}
	sum.KeyLoad = w.keyLoad(ci, exits, reachable)
	logger.Info("[ProviderCatalog] %s on %s (%s): %v, %d endpoint(s) updated",
		ci.InterfaceName, ci.AgentID, ci.Catalog, sum.Counts, sum.Updated)
	return sum
}

// updateEndpoint stores the new address and, for a deployed exit, re-applies
// its config so the tunnel uses it.
func (w *ProviderCatalogWorker) updateEndpoint(ctx context.Context, repo *repository.ProviderCatalogSQL,
	ci repository.CatalogInterface, f providercatalog.Finding, active bool) bool {
	changed, err := repo.UpdateExitEndpoint(ctx, f.Exit.ID, f.Exit.Endpoint, f.NewEndpoint)
	if err != nil || !changed {
		if err != nil {
			logger.Warning("[ProviderCatalog] updating endpoint of %s failed: %v", f.Exit.Name, err)
		}
		return false
	}
	msg := fmt.Sprintf("Exit %s: server address changed, endpoint updated %s -> %s", f.Exit.Name, f.Exit.Endpoint, f.NewEndpoint)
	if active {
		if err := reapplyExitConfig(w.g, ctx, f.Exit.ID, ci.ID); err != nil {
			msg += fmt.Sprintf(" (re-applying the config failed: %v)", err)
		}
	}
	logger.Info("[ProviderCatalog] %s on %s", msg, ci.AgentID)
	_ = w.g.LogSystemEvent(&SystemActivityEvent{
		EventType: "provider_exit_endpoint_updated", EventCategory: "configuration", Severity: "info", Success: true,
		TargetType: "overlay_exit", TargetID: f.Exit.Name, TargetName: f.Exit.Name, ErrorMessage: msg,
		Metadata: map[string]interface{}{"agent_id": ci.AgentID, "old": f.Exit.Endpoint, "new": f.NewEndpoint},
	})
	return true
}

// keyLoad counts deployed exits with a reachable server per local key.
func (w *ProviderCatalogWorker) keyLoad(ci repository.CatalogInterface, exits []repository.CatalogExit, reachable map[int]bool) []catalogKeyLoad {
	counts := map[string]int{}
	for _, e := range exits {
		if !e.Active || !reachable[e.ID] || e.EncPrivateKey == "" {
			continue
		}
		pub, err := w.exitPublicKey(ci.AgentID, e)
		if err != nil {
			continue
		}
		counts[keyPrefix(pub)]++
	}
	out := make([]catalogKeyLoad, 0, len(counts))
	for k, n := range counts {
		over := ci.MaxConnectionsPerKey > 0 && n > ci.MaxConnectionsPerKey
		out = append(out, catalogKeyLoad{KeyPrefix: k, Active: n, Limit: ci.MaxConnectionsPerKey, Over: over})
		if over {
			msg := fmt.Sprintf("Key %s on %s is used by %d exits at once, limit %d: the provider may reject it",
				k, ci.InterfaceName, n, ci.MaxConnectionsPerKey)
			logger.Warning("[ProviderCatalog] %s (%s)", msg, ci.AgentID)
			_ = w.g.LogSystemEvent(&SystemActivityEvent{
				EventType: "provider_key_over_limit", EventCategory: "configuration", Severity: "warning",
				TargetType: "wireguard_interface", TargetID: ci.InterfaceName, TargetName: ci.InterfaceName,
				ErrorMessage: msg, Metadata: map[string]interface{}{"agent_id": ci.AgentID, "key": k, "active": n},
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Active > out[j].Active })
	return out
}

// identityCheckTimeout bounds one agent's identity batch (exits run in parallel
// on the agent, 8s each).
const identityCheckTimeout = 3 * time.Minute

// runExitIdentityCheck asks the agent to fetch the identity URL through the
// named exits and returns the per-exit answers. A DI seam for tests.
var runExitIdentityCheck = func(g *Gateway, agentID, url string, exits []string) (map[string]interface{}, error) {
	list := make([]interface{}, len(exits))
	for i, e := range exits {
		list[i] = e
	}
	raw, err := g.SendCommandAndWait(agentID, "exit_identity_check",
		map[string]interface{}{"url": url, "exits": list}, identityCheckTimeout)
	if err != nil {
		return nil, err
	}
	result, _ := raw["result"].(map[string]interface{})
	answers, _ := result["results"].(map[string]interface{})
	return answers, nil
}

// exitIdentities checks, for providers with an identity service, the deployed
// exits whose server is current. It returns [status, note] for every exit whose
// traffic leaves via another server or from a blocklisted address. Exits
// without an answer are not judged: an unreachable check proves nothing.
func (w *ProviderCatalogWorker) exitIdentities(ci repository.CatalogInterface, findings []providercatalog.Finding,
	byID map[int]repository.CatalogExit, relays []providercatalog.Relay) map[int][2]string {
	checker, ok := providercatalog.Get(ci.Catalog).(providercatalog.IdentityChecker)
	if !ok || w.g == nil {
		return nil
	}
	hostByKey := make(map[string]string, len(relays))
	for _, r := range relays {
		hostByKey[r.PublicKey] = r.Hostname
	}
	idByName := map[string]int{}
	expected := map[string]string{}
	var names []string
	for _, f := range findings {
		if f.Status == providercatalog.StatusOK && byID[f.Exit.ID].Active {
			names = append(names, f.Exit.Name)
			idByName[f.Exit.Name] = f.Exit.ID
			expected[f.Exit.Name] = hostByKey[f.Exit.PublicKey]
		}
	}
	if len(names) == 0 {
		return nil
	}
	answers, err := runExitIdentityCheck(w.g, ci.AgentID, checker.IdentityCheckURL(), names)
	if err != nil {
		logger.Info("[ProviderCatalog] identity check on %s skipped: %v", ci.AgentID, err)
		return nil
	}
	out := map[int][2]string{}
	for name, v := range answers {
		id, known := idByName[name]
		body, status := identityAnswer(v)
		if !known || status != 200 || body == "" {
			continue
		}
		ident, err := checker.ParseIdentity([]byte(body))
		if err != nil {
			continue
		}
		if st, note := providercatalog.CheckIdentity(expected[name], ident); st != providercatalog.StatusOK {
			out[id] = [2]string{st, note}
		}
	}
	return out
}

// identityAnswer extracts body and HTTP status from one agent answer.
func identityAnswer(v interface{}) (string, int) {
	m, _ := v.(map[string]interface{})
	body, _ := m["body"].(string)
	switch s := m["status"].(type) {
	case float64:
		return body, int(s)
	case int:
		return body, s
	}
	return body, 0
}

// identityBlockExit takes an exit whose traffic does not leave via its provider
// server out of service at once (offline + reroute of its clients), instead of
// waiting for the next health report. A DI seam for tests.
var identityBlockExit = func(g *Gateway, agentID, exitName string) {
	logger.Warning("[ProviderCatalog] exit %s on %s does not leave via its provider server: taking it out of service", exitName, agentID)
	g.handleExitConnectionLost(agentID, exitName)
}

// exitPublicKey returns the public key of an exit's local private key (cached
// per encrypted value by the key drift checker).
func (w *ProviderCatalogWorker) exitPublicKey(agentID string, e repository.CatalogExit) (string, error) {
	return exitKeyDrift.expectedPublicKey(exitKeyDriftID(agentID, e.Name), e.EncPrivateKey, func(enc string) (string, error) {
		if w.g == nil || w.g.agentKeyManager == nil {
			return "", fmt.Errorf("no key manager")
		}
		if plain, aerr := w.g.agentKeyManager.DecryptWithAgentKey(agentID, enc); aerr == nil {
			return plain, nil
		}
		return w.g.agentKeyManager.decryptKey(enc)
	})
}

// applyKeyTotals sums each key's reachable exits over all interfaces of the
// run and marks keys above an interface's limit in total.
func applyKeyTotals(sums []catalogSummary) []catalogSummary {
	total := map[string]int{}
	for _, s := range sums {
		for _, k := range s.KeyLoad {
			total[k.KeyPrefix] += k.Active
		}
	}
	for i := range sums {
		for j := range sums[i].KeyLoad {
			k := &sums[i].KeyLoad[j]
			k.TotalActive = total[k.KeyPrefix]
			k.OverTotal = k.Limit > 0 && k.TotalActive > k.Limit
		}
	}
	return sums
}
