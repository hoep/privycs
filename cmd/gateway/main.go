package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hoep/privycs/cmd/gateway/workers"
	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/logger"
)

func main() {
	// Handle --version flag: print version and exit immediately
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		version.PrintVersion("Gateway")
		return
	}

	version.PrintVersion("Gateway")
	fmt.Println()

	config := loadAndInitialize()
	gateway := createGateway(config)

	sigChan := setupSignalHandler()
	workers := startGatewayAndWorkers(gateway)

	<-sigChan

	stopAllWorkers(workers)
	performGracefulShutdown(gateway)
}

// loadAndInitialize loads config and initializes logging
func loadAndInitialize() *GatewayConfig {
	config, err := LoadConfig()
	if err != nil {
		// Previously the error was only logged and execution continued,
		// which dereferenced the nil config on the next line and caused
		// a silent panic instead of a clear fatal exit. Now we fail fast
		// with a human-readable message before any logger is set up.
		fmt.Fprintf(os.Stderr, "fatal: failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	logLevel := logger.ParseLogLevel(config.LogLevel)
	if envLevel := os.Getenv("PRIVYCS_LOG_LEVEL"); envLevel != "" {
		logLevel = logger.ParseLogLevel(envLevel)
	}

	logger.InitGlobalLogger("gateway", logLevel)
	logger.InitGlobalEventLogger("gateway", logLevel)
	logger.InitGlobalConfigManager()

	hostname, _ := os.Hostname()
	logger.LogGatewayStartup("privycs-gateway", version.GetShortVersion(), config.Port)
	logger.Info("Gateway v%s starting on hostname %s, port %d",
		version.GetShortVersion(), hostname, config.Port)

	return config
}

// createGateway creates and initializes gateway instance
func createGateway(config *GatewayConfig) *Gateway {
	gateway, err := NewGateway(config)
	if err != nil {
		// Previously the error was logged twice (copy-paste artefact) and
		// execution continued with a nil *Gateway, causing a silent panic
		// in startGatewayAndWorkers on the first method call. Now we fail
		// fast with a clear fatal exit.
		logger.Error("Failed to create gateway: %v", err)
		os.Exit(1)
	}
	return gateway
}

// setupSignalHandler sets up OS signal handling
func setupSignalHandler() chan os.Signal {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	return sigChan
}

// performGracefulShutdown performs graceful gateway shutdown
func performGracefulShutdown(gateway *Gateway) {
	startTime := time.Now()
	logger.Info("Received shutdown signal, starting graceful shutdown")

	gateway.LogGatewayStopped()

	if err := gateway.Stop(); err != nil {
		logger.Error("Error during shutdown: %v", err)
		logger.Info("Error during shutdown: %v", err)
	} else {
		uptime := time.Since(startTime)
		logger.LogGatewayShutdown("privycs-gateway", "user_signal", uptime)
		logger.Info("Gateway shutdown completed successfully")
	}
}

// workerCollection holds all background workers
type workerCollection struct {
	snapshot     *StorageSnapshotWorker
	aggregation  *AggregationWorker
	cleanup      *CleanupWorker
	rotation     *workers.ProviderRotationWorker
	health       *workers.OverlayHealthWorker
	exitRerouter *workers.OverlayExitHealthRerouter
	learnedSync  *LearnedRulesSyncWorker
	dnsSync      *DNSSyncWorker
}

// startGatewayAndWorkers starts gateway and all background workers
func startGatewayAndWorkers(gateway *Gateway) *workerCollection {
	// Start gateway in goroutine
	go func() {
		if err := gateway.Start(); err != nil && err != http.ErrServerClosed {
			logger.Error("Gateway failed: %v", err)
		}
	}()

	// Start all workers
	snapshotWorker := NewStorageSnapshotWorker(gateway, 1*time.Hour)
	go snapshotWorker.Start()

	aggregationWorker := NewAggregationWorker(gateway)
	go aggregationWorker.Start()

	cleanupWorker := NewCleanupWorker(gateway)
	go cleanupWorker.Start()

	// Auto-update worker -- pushes the local agent binary version to
	// connected agents on a configurable rollout policy. Disabled by
	// default; opt-in via /api/v1/admin/auto-update/config. See
	// cmd/gateway/auto_update_worker.go for the safety invariants.
	autoUpdateWorker := NewAutoUpdateWorker(gateway)
	gateway.autoUpdateWorker = autoUpdateWorker
	autoUpdateWorker.MaybeEnqueueOnStart()
	// v0.9.0.14: periodic re-interview of the connected fleet so late-
	// connecting remote agents that missed the start snapshot still get
	// caught up. Interval read from DB per tick (UI changes apply on next).
	go autoUpdateWorker.RunPeriodicInterviewLoop(gateway.shutdownCh)

	rotationWorker := workers.NewProviderRotationWorker(gateway.dbManager.GetDB())
	go rotationWorker.Start()

	// IPSec public (ACME / Let's Encrypt) server-cert provisioner: issues and
	// renews the publicly-trusted RSA IKE server certs (Cloudflare DNS-01, token
	// from ssl_configurations) and redeploys cert+key+chain to the agents so
	// iOS/macOS keep trusting the server. Daily, idempotent.
	gateway.startIPSecPublicCertRenewalWorker(gateway.shutdownCh)

	healthWorker := workers.NewOverlayHealthWorker(gateway.dbManager.GetDB())
	go healthWorker.Start()

	// Exit health rerouter - automatically reroutes clients from unhealthy exits
	exitRerouter := workers.NewOverlayExitHealthRerouter(
		gateway.dbManager.GetDB(),
		func(clientPeerID, newExitPeerID, serverInterfaceID int) {
			gateway.triggerRoutingUpdate(context.Background(), clientPeerID, newExitPeerID, serverInterfaceID)
		},
	)
	// CRITICAL: Connect rerouter to gateway for immediate rerouting when exits become unhealthy
	gateway.SetExitHealthRerouter(exitRerouter)
	go exitRerouter.Start()

	// Learned-rules sync worker -- merges source domain-routing groups'
	// learned_ips into their synced copies (created via copy-to-agent with
	// keep_synced=true) every ~3 min and re-syncs the affected agents so
	// geo-unblock targets stay consistent fleet-wide. See
	// cmd/gateway/learned_rules_sync_worker.go.
	learnedSyncWorker := NewLearnedRulesSyncWorker(gateway)
	go learnedSyncWorker.Start()

	// DNS sync pull worker -- pulls custom DNS records from per-agent AdGuard
	// Home / Pi-hole sources on their configured intervals, stores them, and
	// pushes the merged set to each agent via dns_config_sync. See
	// cmd/gateway/dns_sync_worker.go.
	dnsSyncWorker := NewDNSSyncWorker(gateway)
	go dnsSyncWorker.Start()

	// Release-update checker -- periodically reads downloads/release.json and
	// compares against the running version so the dashboard can surface a
	// "new release available" banner with the changelog. See
	// cmd/gateway/release_update_checker.go.
	go startReleaseUpdateChecker(gateway.shutdownCh)

	return &workerCollection{
		snapshot:     snapshotWorker,
		aggregation:  aggregationWorker,
		cleanup:      cleanupWorker,
		rotation:     rotationWorker,
		health:       healthWorker,
		exitRerouter: exitRerouter,
		learnedSync:  learnedSyncWorker,
		dnsSync:      dnsSyncWorker,
	}
}

// stopAllWorkers gracefully stops all background workers
func stopAllWorkers(wc *workerCollection) {
	wc.snapshot.Stop()
	wc.aggregation.Stop()
	wc.cleanup.Stop()
	wc.rotation.Stop()
	wc.health.Stop()
	wc.exitRerouter.Stop()
	wc.learnedSync.Stop()
	wc.dnsSync.Stop()
}
