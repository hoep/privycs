// Command loadgen is a fake-agent load harness for the Privycs gateway. It
// speaks the REAL agent<->gateway WebSocket protocol (auth -> metrics /
// heartbeat / peer_traffic / suricata_alert) so it drives real gateway
// handlers, letting operators measure the gateway under fleet-scale load
// WITHOUT touching production.
//
// SAFETY: loadgen refuses to run against anything that looks like production
// (see checkIsolation). Only ever point it at a throwaway gateway + database.
package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// burstConfig carries the parameters the "burst" scenario needs.
type burstConfig struct {
	suricataPerSec     int
	disconnectFraction float64
}

// logf is the harness's single logging entrypoint (stderr, timestamped).
func logf(format string, args ...interface{}) {
	log.Printf(format, args...)
}

func main() {
	cfg := parseFlags()

	if err := checkIsolation(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "ISOLATION GUARD: %v\n", err)
		fmt.Fprintln(os.Stderr, "Refusing to run. loadgen may only target a throwaway (non-production) gateway + database.")
		os.Exit(2)
	}

	if cfg.jwtMode == "enroll" {
		fmt.Fprintln(os.Stderr, "--jwt-mode=enroll is not yet implemented (documented stub).")
		fmt.Fprintln(os.Stderr, "Use --jwt-mode=credentials with a --secrets-file produced by scripts/loadtest_seed_agents.sh.")
		os.Exit(3)
	}

	secrets, err := loadSecrets(cfg.secretsFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load secrets: %v\n", err)
		os.Exit(1)
	}

	// Deterministic agent ordering so --agents N always selects the same subset.
	agentIDs := sortedAgentIDs(secrets)
	if cfg.agents > len(agentIDs) {
		fmt.Fprintf(os.Stderr, "requested --agents %d but secrets file only has %d credentials\n", cfg.agents, len(agentIDs))
		os.Exit(1)
	}
	agentIDs = agentIDs[:cfg.agents]

	logf("loadgen starting: scenario=%s gateway=%s agents=%d peers/agent=%d metrics=%s heartbeat=%s",
		cfg.scenario, cfg.gateway, cfg.agents, cfg.peersPerAgent, cfg.metricsInterval, cfg.heartbeatInterval)

	stats := &runStats{}
	runScenario(cfg, agentIDs, secrets, stats)
}

// loadgenConfig holds all parsed CLI flags.
type loadgenConfig struct {
	gateway           string
	agents            int
	peersPerAgent     int
	metricsInterval   time.Duration
	heartbeatInterval time.Duration
	rampStep          int
	rampEvery         time.Duration
	jwtMode           string
	scenario          string
	suricataBurstRate int
	disconnectFrac    float64
	secretsFile       string
	duration          time.Duration
}

func parseFlags() *loadgenConfig {
	c := &loadgenConfig{}
	flag.StringVar(&c.gateway, "gateway", "", "gateway WebSocket URL, e.g. wss://10.100.10.150:8443/ws/agent (REQUIRED)")
	flag.IntVar(&c.agents, "agents", 10, "number of fake agents to run")
	flag.IntVar(&c.peersPerAgent, "peers-per-agent", 0, "peer_traffic messages emitted per agent per metrics cycle (write-amplification)")
	flag.DurationVar(&c.metricsInterval, "metrics-interval", 2*time.Second, "interval between agent_metrics reports")
	flag.DurationVar(&c.heartbeatInterval, "heartbeat-interval", 30*time.Second, "interval between heartbeat messages")
	flag.IntVar(&c.rampStep, "ramp-step", 10, "ramp scenario: agents to add each step")
	flag.DurationVar(&c.rampEvery, "ramp-every", 5*time.Second, "ramp scenario: time between steps")
	flag.StringVar(&c.jwtMode, "jwt-mode", "credentials", "credentials (mint from --secrets-file) or enroll (stub)")
	flag.StringVar(&c.scenario, "scenario", "ramp", "ramp | burst | soak")
	flag.IntVar(&c.suricataBurstRate, "suricata-burst-rate", 0, "burst scenario: suricata_alert messages per agent per second")
	flag.Float64Var(&c.disconnectFrac, "disconnect-fraction", 0, "burst scenario: fraction (0-1) of agents to disconnect abruptly at steady state")
	flag.StringVar(&c.secretsFile, "secrets-file", "", "path to agent_id->jwt_secret map (JSON or CSV) from the seed script (REQUIRED)")
	flag.DurationVar(&c.duration, "duration", 60*time.Second, "soak scenario: how long to hold the load")
	flag.Parse()

	if c.gateway == "" {
		fmt.Fprintln(os.Stderr, "--gateway is required")
		flag.Usage()
		os.Exit(64)
	}
	if c.secretsFile == "" {
		fmt.Fprintln(os.Stderr, "--secrets-file is required")
		flag.Usage()
		os.Exit(64)
	}
	if c.agents < 1 {
		c.agents = 1
	}
	return c
}

// agentLauncher starts fake agents and tracks them so the caller can wait for
// them all to exit. Each agent is bound to a stop channel of the caller's
// choosing (the global stop, or a per-group stop for the burst disconnect set).
type agentLauncher struct {
	cfg     *loadgenConfig
	secrets map[string]string
	tlsCfg  *tls.Config
	stats   *runStats
	wg      sync.WaitGroup
}

// start launches one agent bound to the supplied stop channel.
func (l *agentLauncher) start(id string, burst *burstConfig, stop <-chan struct{}) {
	a := &fakeAgent{
		id:                id,
		location:          "loadtest",
		secret:            l.secrets[id],
		version:           "loadgen",
		build:             "0",
		gatewayURL:        l.cfg.gateway,
		tlsConfig:         l.tlsCfg,
		metricsInterval:   l.cfg.metricsInterval,
		heartbeatInterval: l.cfg.heartbeatInterval,
		peersPerAgent:     l.cfg.peersPerAgent,
		stats:             l.stats,
	}
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()
		a.run(stop, burst)
	}()
}

// runScenario wires the parsed config to the selected traffic pattern and runs
// a periodic summary logger for the duration of the run.
func runScenario(cfg *loadgenConfig, agentIDs []string, secrets map[string]string, stats *runStats) {
	stop := make(chan struct{})
	l := &agentLauncher{cfg: cfg, secrets: secrets, tlsCfg: devTLSConfig(), stats: stats}

	// Periodic summary line.
	summaryDone := make(chan struct{})
	go summaryLoop(stats, stop, summaryDone)

	switch cfg.scenario {
	case "ramp":
		runRamp(cfg, agentIDs, l, stop)
	case "burst":
		runBurst(cfg, agentIDs, l, stop)
	case "soak":
		runSoak(cfg, agentIDs, l, stop)
	default:
		fmt.Fprintf(os.Stderr, "unknown --scenario %q (want ramp|burst|soak)\n", cfg.scenario)
		close(stop)
		l.wg.Wait()
		<-summaryDone
		os.Exit(64)
	}

	close(stop)
	l.wg.Wait()
	<-summaryDone
	logf("loadgen finished: msgs_sent=%d errors=%d auth_failures=%d",
		atomic.LoadInt64(&stats.msgsSent), atomic.LoadInt64(&stats.errors), atomic.LoadInt64(&stats.authFailures))
}

// runRamp grows the active agent set by rampStep every rampEvery until all
// requested agents are up, then holds for --duration.
func runRamp(cfg *loadgenConfig, agentIDs []string, l *agentLauncher, stop chan struct{}) {
	step := cfg.rampStep
	if step < 1 {
		step = 1
	}
	idx := 0
	for idx < len(agentIDs) {
		end := idx + step
		if end > len(agentIDs) {
			end = len(agentIDs)
		}
		for ; idx < end; idx++ {
			l.start(agentIDs[idx], nil, stop)
		}
		logf("ramp: %d/%d agents launched", idx, len(agentIDs))
		if idx < len(agentIDs) {
			if sleepOrStop(cfg.rampEvery, stop) {
				return
			}
		}
	}
	sleepOrStop(cfg.duration, stop)
}

// runBurst brings all agents to steady state, then injects suricata bursts
// and/or abruptly disconnects a fraction of the fleet.
func runBurst(cfg *loadgenConfig, agentIDs []string, l *agentLauncher, stop chan struct{}) {
	burst := &burstConfig{
		suricataPerSec:     cfg.suricataBurstRate,
		disconnectFraction: cfg.disconnectFrac,
	}

	// The disconnect group gets its own stop channel, merged with the global
	// stop, so we can kill exactly that fraction abruptly without touching the
	// rest of the fleet.
	disconnectN := int(float64(len(agentIDs)) * cfg.disconnectFrac)
	dcStop := make(chan struct{})
	dcMerged := mergeStop(stop, dcStop)

	for i, id := range agentIDs {
		if i < disconnectN {
			l.start(id, burst, dcMerged)
		} else {
			l.start(id, burst, stop)
		}
	}
	logf("burst: %d agents at steady state (%d in disconnect group, suricata=%d/s/agent)",
		len(agentIDs), disconnectN, cfg.suricataBurstRate)

	// Let steady state settle, then abruptly disconnect the fraction.
	if disconnectN > 0 {
		if sleepOrStop(5*time.Second, stop) {
			return
		}
		logf("burst: abruptly disconnecting %d agents", disconnectN)
		close(dcStop)
	}

	sleepOrStop(cfg.duration, stop)
}

// runSoak holds the full agent set for --duration.
func runSoak(cfg *loadgenConfig, agentIDs []string, l *agentLauncher, stop chan struct{}) {
	for _, id := range agentIDs {
		l.start(id, nil, stop)
	}
	logf("soak: holding %d agents for %s", len(agentIDs), cfg.duration)
	sleepOrStop(cfg.duration, stop)
}

// mergeStop returns a channel that closes when EITHER input channel closes.
func mergeStop(a, b <-chan struct{}) <-chan struct{} {
	merged := make(chan struct{})
	go func() {
		select {
		case <-a:
		case <-b:
		}
		close(merged)
	}()
	return merged
}

// summaryLoop prints a status line every 5s until stop fires.
func summaryLoop(stats *runStats, stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			logf("summary: active_agents=%d msgs_sent=%d errors=%d auth_failures=%d",
				atomic.LoadInt64(&stats.activeAgents),
				atomic.LoadInt64(&stats.msgsSent),
				atomic.LoadInt64(&stats.errors),
				atomic.LoadInt64(&stats.authFailures))
		}
	}
}

// sleepOrStop waits for d or until stop closes. Returns true if stopped early.
func sleepOrStop(d time.Duration, stop chan struct{}) bool {
	if d <= 0 {
		return false
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-stop:
		return true
	case <-t.C:
		return false
	}
}

// isProdPort reports whether the gateway URL points at the production gateway
// port (:8090). The dev gateway listens on :8443.
func isProdPort(gatewayURL string) bool {
	return strings.Contains(gatewayURL, ":8090")
}
