package workers

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/application/use_cases"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
	"github.com/hoep/privycs/pkg/logger"
)

// OverlayHealthWorker checks provider health periodically
type OverlayHealthWorker struct {
	db                 *sql.DB
	healthCheckUseCase *use_cases.HealthCheckProviderUseCase
	stopChan           chan struct{}
	doneChan           chan struct{}
}

// NewOverlayHealthWorker creates health worker
func NewOverlayHealthWorker(db *sql.DB) *OverlayHealthWorker {
	// Initialize repositories
	providerRepo := persistence.NewPostgresOverlayProviderRepository(db)
	historyRepo := persistence.NewPostgresEndpointHistoryRepository(db)

	// Initialize use case
	healthCheckUseCase := use_cases.NewHealthCheckProviderUseCase(
		providerRepo,
		historyRepo,
	)

	return &OverlayHealthWorker{
		db:                 db,
		healthCheckUseCase: healthCheckUseCase,
		stopChan:           make(chan struct{}),
		doneChan:           make(chan struct{}),
	}
}

// Start begins health check loop
func (w *OverlayHealthWorker) Start() {
	logger.Info("Overlay health worker started (1 minute interval for faster exit failure detection)")
	ticker := time.NewTicker(1 * time.Minute) // CRITICAL: Reduced from 5m to 1m for faster detection
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.checkAllProviders()
		case <-w.stopChan:
			logger.Info("Overlay health worker stopping")
			close(w.doneChan)
			return
		}
	}
}

// Stop gracefully stops worker
func (w *OverlayHealthWorker) Stop() {
	logger.Info("Stopping overlay health worker")
	close(w.stopChan)
	<-w.doneChan
	logger.Info("Overlay health worker stopped")
}

// checkAllProviders health checks all enabled providers
func (w *OverlayHealthWorker) checkAllProviders() {
	ctx := context.Background()

	providers, err := w.getProvidersForHealthCheck(ctx)
	if err != nil {
		logger.Error("Get providers for health check failed: %v", err)
		return
	}

	logger.Info("Health checking %d providers", len(providers))

	// Use goroutines for parallel health checks
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 10) // Max 10 concurrent checks

	for _, provider := range providers {
		wg.Add(1)
		go func(p ProviderHealth) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			w.checkProvider(ctx, p)
		}(provider)
	}

	wg.Wait()
	logger.Info("Health check completed for %d providers", len(providers))
}

// checkProvider performs health check on single provider
func (w *OverlayHealthWorker) checkProvider(
	ctx context.Context,
	provider ProviderHealth,
) {
	// Skip if checked recently
	if !w.shouldCheck(provider) {
		return
	}

	// Execute health check
	// Convert integer peer ID to UUID for use_case compatibility
	providerUUID := uuid.NewSHA1(uuid.NameSpaceOID, []byte(fmt.Sprintf("wireguard-peer-%d", provider.ID)))
	req := &use_cases.HealthCheckRequest{
		ProviderID:     providerUUID,
		TimeoutSeconds: 5,
		RecordFailure:  true,
	}

	result, err := w.healthCheckUseCase.Execute(ctx, req)
	if err != nil {
		logger.Warning(
			"Health check failed for provider %s: %v",
			provider.Name,
			err,
		)
		return
	}

	logger.Info(
		"Provider %s health: %s (latency: %dms)",
		provider.Name,
		result.HealthStatus,
		result.LatencyMs,
	)
}

// shouldCheck determines if provider should be checked
func (w *OverlayHealthWorker) shouldCheck(
	provider ProviderHealth,
) bool {
	if !provider.LastHealthCheck.Valid {
		return true
	}

	elapsed := time.Since(provider.LastHealthCheck.Time)
	interval := time.Duration(provider.CheckInterval) * time.Minute

	return elapsed >= interval
}

// getProvidersForHealthCheck retrieves providers to check
func (w *OverlayHealthWorker) getProvidersForHealthCheck(
	ctx context.Context,
) ([]ProviderHealth, error) {
	query := `
		SELECT
			p.id,
			COALESCE(p.peer_name, ''),
			p.last_health_check,
			COALESCE(rp.latency_check_interval_minutes, 15) as check_interval
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		LEFT JOIN overlay_routing_policies rp
			ON rp.interface_id = p.interface_id
		WHERE i.interface_role = 'overlay_providers'
			AND p.pending_deletion = false
		ORDER BY p.last_health_check ASC NULLS FIRST
		LIMIT 100
	`

	rows, err := w.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Error("Failed to close rows: %v", err)
		}
	}()

	var providers []ProviderHealth
	for rows.Next() {
		var p ProviderHealth
		err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.LastHealthCheck,
			&p.CheckInterval,
		)
		if err != nil {
			logger.Error("Scan provider health failed: %v", err)
			continue
		}

		providers = append(providers, p)
	}

	return providers, nil
}

// ProviderHealth represents provider health check info
type ProviderHealth struct {
	ID              int
	Name            string
	LastHealthCheck sql.NullTime
	CheckInterval   int
}
