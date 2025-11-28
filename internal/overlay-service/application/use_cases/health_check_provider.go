package use_cases

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// HealthCheckProviderUseCase handles provider health check operations
type HealthCheckProviderUseCase struct {
	providerRepository repositories.OverlayProviderRepository
	historyRepository  repositories.EndpointHistoryRepository
}

// NewHealthCheckProviderUseCase creates a new health check use case instance
func NewHealthCheckProviderUseCase(
	providerRepository repositories.OverlayProviderRepository,
	historyRepository repositories.EndpointHistoryRepository,
) *HealthCheckProviderUseCase {
	return &HealthCheckProviderUseCase{
		providerRepository: providerRepository,
		historyRepository:  historyRepository,
	}
}

// HealthCheckRequest contains the health check request parameters
type HealthCheckRequest struct {
	ProviderID     uuid.UUID
	TimeoutSeconds int
	RecordFailure  bool
}

// HealthCheckResponse contains the health check result
type HealthCheckResponse struct {
	ProviderID   uuid.UUID
	HealthStatus value_objects.HealthStatus
	LatencyMs    int
	Endpoint     string
	Reachable    bool
	ErrorMessage *string
}

// Execute performs health check on provider endpoint
func (uc *HealthCheckProviderUseCase) Execute(
	ctx context.Context,
	req *HealthCheckRequest,
) (*HealthCheckResponse, error) {
	// Step 1: Retrieve provider
	provider, err := uc.providerRepository.GetByID(ctx, req.ProviderID)
	if err != nil {
		return nil, fmt.Errorf("provider not found: %w", err)
	}

	// Step 2: Perform connectivity check
	healthResult := uc.checkEndpointHealth(provider.PeerEndpoint, req.TimeoutSeconds)

	// Step 3: Update provider health metrics
	if err := uc.updateHealthMetrics(ctx, provider, healthResult); err != nil {
		return nil, fmt.Errorf("update health metrics failed: %w", err)
	}

	// Step 4: Record failure event if needed
	if req.RecordFailure && healthResult.HealthStatus == value_objects.Unreachable {
		_ = uc.recordHealthCheckFailure(ctx, provider)
	}

	return healthResult, nil
}

// checkEndpointHealth performs TCP connectivity check to endpoint
func (uc *HealthCheckProviderUseCase) checkEndpointHealth(
	endpoint string,
	timeoutSeconds int,
) *HealthCheckResponse {
	response := &HealthCheckResponse{
		Endpoint:  endpoint,
		Reachable: false,
	}

	// Parse endpoint (format: host:port)
	host, port, err := uc.parseEndpoint(endpoint)
	if err != nil {
		errMsg := fmt.Sprintf("invalid endpoint format: %v", err)
		response.ErrorMessage = &errMsg
		response.HealthStatus = value_objects.Unknown
		return response
	}

	// Set timeout
	timeout := time.Duration(timeoutSeconds) * time.Second
	if timeout == 0 {
		timeout = 5 * time.Second
	}

	// Measure latency with TCP dial
	start := time.Now()
	conn, err := net.DialTimeout("tcp", host+":"+port, timeout)
	latency := time.Since(start)

	if err != nil {
		errMsg := err.Error()
		response.ErrorMessage = &errMsg
		response.HealthStatus = value_objects.Unreachable
		response.LatencyMs = int(latency.Milliseconds())
		return response
	}

	// Close connection
	_ = conn.Close()

	// Success - calculate health status based on latency
	response.Reachable = true
	response.LatencyMs = int(latency.Milliseconds())
	response.HealthStatus = uc.determineHealthStatus(response.LatencyMs)

	return response
}

// parseEndpoint extracts host and port from endpoint string
func (uc *HealthCheckProviderUseCase) parseEndpoint(
	endpoint string,
) (string, string, error) {
	parts := strings.Split(endpoint, ":")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("expected host:port format")
	}
	return parts[0], parts[1], nil
}

// determineHealthStatus calculates health status based on latency
func (uc *HealthCheckProviderUseCase) determineHealthStatus(
	latencyMs int,
) value_objects.HealthStatus {
	switch {
	case latencyMs <= 100:
		return value_objects.Healthy
	case latencyMs <= 300:
		return value_objects.Degraded
	default:
		return value_objects.Degraded
	}
}

// updateHealthMetrics updates provider health in database
func (uc *HealthCheckProviderUseCase) updateHealthMetrics(
	ctx context.Context,
	provider *entities.OverlayProvider,
	healthResult *HealthCheckResponse,
) error {
	return uc.providerRepository.UpdateHealthMetrics(
		ctx,
		provider.ID,
		healthResult.LatencyMs,
		healthResult.HealthStatus,
	)
}

// recordHealthCheckFailure creates history entry for failed health check
func (uc *HealthCheckProviderUseCase) recordHealthCheckFailure(
	ctx context.Context,
	provider *entities.OverlayProvider,
) error {
	// In new architecture, providers are global and not bound to a single interface
	// TODO: Query all interfaces this provider is assigned to and create history for each
	// For now, skip history recording for health check failures
	return nil

	/*
		history, err := entities.NewEndpointHistory(
			interfaceID, // Need interfaceID parameter or iterate over assigned interfaces
			&provider.ID,
			entities.EventHealthCheckFailed,
			entities.TriggerHealthCheck,
		)
		if err != nil {
			return err
		}

		history.SetProviderInfo(
			provider.ProviderName,
			provider.CountryCode,
			provider.PeerEndpoint,
			provider.LatencyMs,
		)

		return uc.historyRepository.Create(ctx, history)
	*/
}
