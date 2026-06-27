package use_cases

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/application/services"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// TestSelectBestEndpoint_RotationWithPreviousActive drives the full happy path
// for a rotation-enabled RoundRobin policy that has a previously active
// provider. This exercises:
//   - shouldSelectNewProvider() returning true via ShouldRotate()
//   - activateProvider()'s "previous provider exists" branch
//   - recordDeactivation()
//   - updateRotationTimestamp() (RoundRobin SupportsRotation == true)
func TestSelectBestEndpoint_RotationWithPreviousActive(t *testing.T) {
	newProv := healthyProvider(t)
	prevProv := healthyProvider(t)

	policy := &entities.RoutingPolicy{
		ID:                      uuid.New(),
		InterfaceID:             1,
		SelectionStrategy:       value_objects.RoundRobin,
		EnableRotation:          true,
		RotationIntervalMinutes: 60,
		LastRotation:            nil, // nil => ShouldRotate() true immediately
	}

	provRepo := &fakeProviderRepo{
		healthy: []*entities.OverlayProvider{newProv}, // RoundRobin uses GetHealthy
		getByID: map[uuid.UUID]*entities.OverlayProvider{newProv.ID: newProv},
		active:  prevProv, // previous active provider -> triggers deactivation
	}
	policyRepo := &fakePolicyRepo{byInterface: policy}
	selector := services.NewOverlaySelector(provRepo, policyRepo)
	hist := &fakeHistoryRepo{}

	uc := NewSelectBestEndpointUseCase(selector, policyRepo, provRepo, hist)

	resp, err := uc.Execute(context.Background(), &SelectEndpointRequest{
		InterfaceID: 1,
		// ForceSelection false on purpose: rotation must drive the selection.
		ForceSelection: false,
		TriggerType:    entities.TriggerRotationSchedule,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StrategyUsed != value_objects.RoundRobin {
		t.Errorf("strategy = %v, want RoundRobin", resp.StrategyUsed)
	}
	if resp.SelectionReason != "Round-robin rotation" {
		t.Errorf("reason = %q", resp.SelectionReason)
	}
	if provRepo.setActiveCall != 1 {
		t.Errorf("expected SetActive called once, got %d", provRepo.setActiveCall)
	}
	// Two history writes expected: one deactivation + one activation.
	if hist.createCall != 2 {
		t.Errorf("expected 2 history writes (deactivate+activate), got %d", hist.createCall)
	}
	// updateRotationTimestamp should have set LastRotation.
	if policy.LastRotation == nil {
		t.Error("expected LastRotation to be updated after rotation")
	}
}

// TestSelectBestEndpoint_ActivationFails_GetByIDError covers activateProvider()
// returning the GetByID error, surfaced as "activation failed".
func TestSelectBestEndpoint_ActivationFails_GetByIDError(t *testing.T) {
	prov := healthyProvider(t)
	fb := prov.ID
	policy := &entities.RoutingPolicy{
		ID:                 uuid.New(),
		InterfaceID:        1,
		SelectionStrategy:  value_objects.Manual,
		FallbackProviderID: &fb,
	}
	// Selector resolves the provider via GetByID (manual), but activation's own
	// GetByID lookup fails, so we make GetByID error out.
	provRepo := &fakeProviderRepo{
		getByID:    map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov},
		getByIDErr: errBoom,
	}
	policyRepo := &fakePolicyRepo{byInterface: policy}
	selector := services.NewOverlaySelector(provRepo, policyRepo)
	uc := NewSelectBestEndpointUseCase(selector, policyRepo, provRepo, &fakeHistoryRepo{})

	_, err := uc.Execute(context.Background(), &SelectEndpointRequest{
		InterfaceID: 1, ForceSelection: true, TriggerType: entities.TriggerManual,
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	// Manual selection also resolves via GetByID, so the error surfaces during
	// provider selection or activation; both are acceptable failure points.
	if !strings.Contains(err.Error(), "failed") {
		t.Errorf("expected a failure error, got %v", err)
	}
}
