package workers

import (
	"context"
	"database/sql"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/application/services"
	"github.com/hoep/privycs/internal/overlay-service/application/use_cases"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/persistence"
	"github.com/hoep/privycs/pkg/logger"
)

// ProviderRotationWorker rotates overlay providers based on policy
type ProviderRotationWorker struct {
	db                    *sql.DB
	selectEndpointUseCase *use_cases.SelectBestEndpointUseCase
	policyRepo            *persistence.PostgresRoutingPolicyRepository
	stopChan              chan struct{}
	doneChan              chan struct{}
}

// NewProviderRotationWorker creates rotation worker
func NewProviderRotationWorker(db *sql.DB) *ProviderRotationWorker {
	// Initialize repositories
	providerRepo := persistence.NewPostgresOverlayProviderRepository(db)
	policyRepoInterface := persistence.NewPostgresRoutingPolicyRepository(db)
	policyRepo := policyRepoInterface.(*persistence.PostgresRoutingPolicyRepository)
	historyRepo := persistence.NewPostgresEndpointHistoryRepository(db)

	// Initialize services
	overlaySelector := services.NewOverlaySelector(providerRepo, policyRepoInterface)

	// Initialize use case
	selectEndpointUseCase := use_cases.NewSelectBestEndpointUseCase(
		overlaySelector,
		policyRepoInterface,
		providerRepo,
		historyRepo,
	)

	return &ProviderRotationWorker{
		db:                    db,
		selectEndpointUseCase: selectEndpointUseCase,
		policyRepo:            policyRepo,
		stopChan:              make(chan struct{}),
		doneChan:              make(chan struct{}),
	}
}

// Start begins rotation worker loop
func (w *ProviderRotationWorker) Start() {
	logger.Info("Provider rotation worker started")
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.checkRotations()
		case <-w.stopChan:
			logger.Info("Provider rotation worker stopping")
			close(w.doneChan)
			return
		}
	}
}

// Stop gracefully stops worker
func (w *ProviderRotationWorker) Stop() {
	logger.Info("Stopping provider rotation worker")
	close(w.stopChan)
	<-w.doneChan
	logger.Info("Provider rotation worker stopped")
}

// checkRotations checks all interfaces for rotation
func (w *ProviderRotationWorker) checkRotations() {
	ctx := context.Background()

	// Get interfaces with rotation enabled
	interfaces, err := w.getRotationEnabledInterfaces(ctx)
	if err != nil {
		logger.Error("Get rotation interfaces failed: %v", err)
		return
	}

	for _, iface := range interfaces {
		w.processRotation(ctx, iface)
	}
}

// processRotation processes single interface rotation
func (w *ProviderRotationWorker) processRotation(
	ctx context.Context,
	iface RotationInterface,
) {
	// Check if rotation interval elapsed
	if !w.shouldRotate(iface) {
		return
	}

	// Select best endpoint
	req := &use_cases.SelectEndpointRequest{
		InterfaceID:    iface.InterfaceID,
		ForceSelection: false,
		TriggerType:    entities.TriggerRotationSchedule,
	}

	result, err := w.selectEndpointUseCase.Execute(ctx, req)
	if err != nil {
		logger.Warning(
			"Rotation failed for interface %d: %v",
			iface.InterfaceID,
			err,
		)
		return
	}

	countryCode := ""
	if result.CountryCode != nil {
		countryCode = *result.CountryCode
	}
	logger.Info(
		"Rotated interface %d to provider %s (%s)",
		iface.InterfaceID,
		result.ProviderName,
		countryCode,
	)

	// Update last rotation timestamp
	w.updateLastRotation(ctx, iface.InterfaceID)
}

// shouldRotate checks if rotation interval elapsed
func (w *ProviderRotationWorker) shouldRotate(
	iface RotationInterface,
) bool {
	if !iface.LastRotation.Valid {
		return true
	}

	elapsed := time.Since(iface.LastRotation.Time)
	interval := time.Duration(iface.RotationInterval) * time.Minute

	return elapsed >= interval
}

// updateLastRotation updates policy last_rotation
func (w *ProviderRotationWorker) updateLastRotation(
	ctx context.Context,
	interfaceID int,
) {
	query := `
		UPDATE overlay_routing_policies
		SET last_rotation = NOW()
		WHERE interface_id = $1
	`

	_, err := w.db.ExecContext(ctx, query, interfaceID)
	if err != nil {
		logger.Error(
			"Update last_rotation failed for interface %d: %v",
			interfaceID,
			err,
		)
	}
}

// getRotationEnabledInterfaces retrieves interfaces with rotation
func (w *ProviderRotationWorker) getRotationEnabledInterfaces(
	ctx context.Context,
) ([]RotationInterface, error) {
	query := `
		SELECT
			interface_id,
			rotation_interval_minutes,
			last_rotation
		FROM overlay_routing_policies
		WHERE enable_rotation = true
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

	var interfaces []RotationInterface
	for rows.Next() {
		var iface RotationInterface
		err := rows.Scan(
			&iface.InterfaceID,
			&iface.RotationInterval,
			&iface.LastRotation,
		)
		if err != nil {
			logger.Error("Scan rotation interface failed: %v", err)
			continue
		}

		interfaces = append(interfaces, iface)
	}

	return interfaces, nil
}

// RotationInterface represents interface with rotation enabled
type RotationInterface struct {
	InterfaceID      int
	RotationInterval int
	LastRotation     sql.NullTime
}
