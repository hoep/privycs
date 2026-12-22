package use_cases

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/application/services"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/config"
)

// parserIface builds a config.InterfaceConfig with the given addresses.
func parserIface(t *testing.T, addresses []string) config.InterfaceConfig {
	t.Helper()
	return config.InterfaceConfig{Address: addresses}
}

// validWGKey is a syntactically valid 44-character base64 WireGuard key.
const validWGKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="

var errBoom = errors.New("boom")

// ---------------------------------------------------------------------------
// Hand-written repository fakes
// ---------------------------------------------------------------------------

// fakeProviderRepo implements repositories.OverlayProviderRepository.
type fakeProviderRepo struct {
	createErr error
	created   *entities.OverlayProvider

	getByID    map[uuid.UUID]*entities.OverlayProvider
	getByIDErr error

	byInterface    []*entities.OverlayProvider
	byInterfaceErr error

	healthy    []*entities.OverlayProvider
	healthyErr error

	byCountry    []*entities.OverlayProvider
	byCountryErr error

	active    *entities.OverlayProvider
	activeErr error

	setActiveErr  error
	setActiveCall int

	deleteErr error

	updateHealthErr error

	linkErr            error
	updateLinkPrioErr  error
	updateStrategyErr  error
	updateStrategyCall int
}

func (f *fakeProviderRepo) Create(ctx context.Context, p *entities.OverlayProvider) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.created = p
	return nil
}

func (f *fakeProviderRepo) GetByID(ctx context.Context, id uuid.UUID) (*entities.OverlayProvider, error) {
	if f.getByIDErr != nil {
		return nil, f.getByIDErr
	}
	if p, ok := f.getByID[id]; ok {
		return p, nil
	}
	return nil, errors.New("not found")
}

func (f *fakeProviderRepo) GetByInterface(ctx context.Context, interfaceID int) ([]*entities.OverlayProvider, error) {
	return f.byInterface, f.byInterfaceErr
}

func (f *fakeProviderRepo) GetHealthy(ctx context.Context, interfaceID int) ([]*entities.OverlayProvider, error) {
	return f.healthy, f.healthyErr
}

func (f *fakeProviderRepo) GetByCountry(ctx context.Context, interfaceID int, countryCode string) ([]*entities.OverlayProvider, error) {
	return f.byCountry, f.byCountryErr
}

func (f *fakeProviderRepo) GetActive(ctx context.Context, interfaceID int) (*entities.OverlayProvider, error) {
	return f.active, f.activeErr
}

func (f *fakeProviderRepo) Update(ctx context.Context, p *entities.OverlayProvider) error { return nil }

func (f *fakeProviderRepo) UpdateHealthMetrics(ctx context.Context, id uuid.UUID, latency int, status value_objects.HealthStatus) error {
	return f.updateHealthErr
}

func (f *fakeProviderRepo) SetActive(ctx context.Context, providerID uuid.UUID) error {
	f.setActiveCall++
	return f.setActiveErr
}

func (f *fakeProviderRepo) Delete(ctx context.Context, id uuid.UUID) error { return f.deleteErr }

func (f *fakeProviderRepo) CountByInterface(ctx context.Context, interfaceID int) (int, error) {
	return 0, nil
}

func (f *fakeProviderRepo) ListAll(ctx context.Context) ([]*entities.OverlayProvider, error) {
	return nil, nil
}

func (f *fakeProviderRepo) LinkToInterface(ctx context.Context, interfaceID int, providerID uuid.UUID, priority int, addedBy *string) error {
	return f.linkErr
}

func (f *fakeProviderRepo) UnlinkFromInterface(ctx context.Context, interfaceID int, providerID uuid.UUID) error {
	return nil
}

func (f *fakeProviderRepo) UpdateLinkPriority(ctx context.Context, interfaceID int, providerID uuid.UUID, priority int) error {
	return f.updateLinkPrioErr
}

func (f *fakeProviderRepo) UpdateRoutingStrategy(ctx context.Context, interfaceID int, strategy string, currentProviderID *uuid.UUID) error {
	f.updateStrategyCall++
	return f.updateStrategyErr
}

func (f *fakeProviderRepo) GetLinkedInterfaces(ctx context.Context, providerID uuid.UUID) ([]int, error) {
	return nil, nil
}

// fakeHistoryRepo implements repositories.EndpointHistoryRepository.
type fakeHistoryRepo struct {
	createErr  error
	createCall int
}

func (f *fakeHistoryRepo) Create(ctx context.Context, h *entities.EndpointHistory) error {
	f.createCall++
	return f.createErr
}

func (f *fakeHistoryRepo) GetByInterface(ctx context.Context, interfaceID, limit, offset int) ([]*entities.EndpointHistory, error) {
	return nil, nil
}

func (f *fakeHistoryRepo) GetByProvider(ctx context.Context, providerID uuid.UUID, limit, offset int) ([]*entities.EndpointHistory, error) {
	return nil, nil
}

func (f *fakeHistoryRepo) GetRecent(ctx context.Context, limit, offset int) ([]*entities.EndpointHistory, error) {
	return nil, nil
}

func (f *fakeHistoryRepo) CountByInterface(ctx context.Context, interfaceID int) (int, error) {
	return 0, nil
}

func (f *fakeHistoryRepo) CountByProvider(ctx context.Context, providerID uuid.UUID) (int, error) {
	return 0, nil
}

func (f *fakeHistoryRepo) GetCurrentActiveProvider(ctx context.Context, interfaceID int) (*entities.EndpointHistory, error) {
	return nil, nil
}

// fakePolicyRepo implements repositories.RoutingPolicyRepository.
type fakePolicyRepo struct {
	byInterface    *entities.RoutingPolicy
	byInterfaceErr error

	createErr error
	created   *entities.RoutingPolicy

	updateErr  error
	updateCall int
}

func (f *fakePolicyRepo) Create(ctx context.Context, p *entities.RoutingPolicy) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.created = p
	return nil
}

func (f *fakePolicyRepo) GetByInterface(ctx context.Context, interfaceID int) (*entities.RoutingPolicy, error) {
	return f.byInterface, f.byInterfaceErr
}

func (f *fakePolicyRepo) GetByID(ctx context.Context, id uuid.UUID) (*entities.RoutingPolicy, error) {
	return nil, nil
}

func (f *fakePolicyRepo) Update(ctx context.Context, p *entities.RoutingPolicy) error {
	f.updateCall++
	return f.updateErr
}

func (f *fakePolicyRepo) Delete(ctx context.Context, id uuid.UUID) error { return nil }

func (f *fakePolicyRepo) GetRotationDue(ctx context.Context) ([]*entities.RoutingPolicy, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func healthyProvider(t *testing.T) *entities.OverlayProvider {
	t.Helper()
	p, err := entities.NewOverlayProvider("Mullvad", "wg-mullvad", validWGKey, "10.70.23.254/32", validWGKey, "1.2.3.4:51820")
	if err != nil {
		t.Fatalf("build provider: %v", err)
	}
	p.HealthStatus = value_objects.Healthy
	cc := "DE"
	p.CountryCode = &cc
	return p
}

// ---------------------------------------------------------------------------
// GetRoutingPolicyUseCase
// ---------------------------------------------------------------------------

func TestGetRoutingPolicy(t *testing.T) {
	last := time.Now().Add(-30 * time.Minute)
	policy := &entities.RoutingPolicy{
		ID:                      uuid.New(),
		InterfaceID:             7,
		SelectionStrategy:       value_objects.RoundRobin,
		EnableRotation:          true,
		RotationIntervalMinutes: 60,
		LastRotation:            &last,
	}

	tests := []struct {
		name      string
		req       *GetPolicyRequest
		repo      *fakePolicyRepo
		wantErr   bool
		wantNext  bool
		errSubstr string
	}{
		{
			name:      "invalid interface id",
			req:       &GetPolicyRequest{InterfaceID: 0},
			repo:      &fakePolicyRepo{},
			wantErr:   true,
			errSubstr: "invalid interface_id",
		},
		{
			name:      "repo error",
			req:       &GetPolicyRequest{InterfaceID: 7},
			repo:      &fakePolicyRepo{byInterfaceErr: errBoom},
			wantErr:   true,
			errSubstr: "get policy failed",
		},
		{
			name:      "nil policy not found",
			req:       &GetPolicyRequest{InterfaceID: 7},
			repo:      &fakePolicyRepo{byInterface: nil},
			wantErr:   true,
			errSubstr: "no policy configured",
		},
		{
			name:     "happy path with rotation",
			req:      &GetPolicyRequest{InterfaceID: 7},
			repo:     &fakePolicyRepo{byInterface: policy},
			wantErr:  false,
			wantNext: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			uc := NewGetRoutingPolicyUseCase(tc.repo)
			resp, err := uc.Execute(context.Background(), tc.req)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error")
				}
				if tc.errSubstr != "" && !strings.Contains(err.Error(), tc.errSubstr) {
					t.Fatalf("error %q missing %q", err, tc.errSubstr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.InterfaceID != 7 {
				t.Errorf("interface id = %d", resp.InterfaceID)
			}
			if tc.wantNext && resp.NextRotation == nil {
				t.Errorf("expected NextRotation to be set")
			}
		})
	}
}

func TestGetRoutingPolicy_NextRotationNilWhenDisabled(t *testing.T) {
	policy := &entities.RoutingPolicy{
		ID:             uuid.New(),
		InterfaceID:    3,
		EnableRotation: false,
	}
	uc := NewGetRoutingPolicyUseCase(&fakePolicyRepo{byInterface: policy})
	resp, err := uc.Execute(context.Background(), &GetPolicyRequest{InterfaceID: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.NextRotation != nil {
		t.Errorf("expected nil NextRotation when rotation disabled")
	}
}

// ---------------------------------------------------------------------------
// SetRoutingPolicyUseCase
// ---------------------------------------------------------------------------

func TestSetRoutingPolicy(t *testing.T) {
	tests := []struct {
		name        string
		req         *SetPolicyRequest
		repo        *fakePolicyRepo
		wantErr     bool
		errSubstr   string
		wantUpdated bool
	}{
		{
			name:      "invalid interface id",
			req:       &SetPolicyRequest{InterfaceID: 0, SelectionStrategy: value_objects.Manual},
			repo:      &fakePolicyRepo{},
			wantErr:   true,
			errSubstr: "invalid interface_id",
		},
		{
			name:      "invalid selection strategy",
			req:       &SetPolicyRequest{InterfaceID: 1, SelectionStrategy: value_objects.SelectionStrategy("bogus")},
			repo:      &fakePolicyRepo{},
			wantErr:   true,
			errSubstr: "invalid selection_strategy",
		},
		{
			name:      "invalid preferred country",
			req:       &SetPolicyRequest{InterfaceID: 1, SelectionStrategy: value_objects.Manual, PreferredCountries: []string{"de"}},
			repo:      &fakePolicyRepo{},
			wantErr:   true,
			errSubstr: "invalid preferred_countries",
		},
		{
			name:      "invalid exclude country",
			req:       &SetPolicyRequest{InterfaceID: 1, SelectionStrategy: value_objects.Manual, ExcludeCountries: []string{"USA"}},
			repo:      &fakePolicyRepo{},
			wantErr:   true,
			errSubstr: "invalid exclude_countries",
		},
		{
			name:      "rotation enabled without interval",
			req:       &SetPolicyRequest{InterfaceID: 1, SelectionStrategy: value_objects.RoundRobin, EnableRotation: true, RotationIntervalMinutes: 0},
			repo:      &fakePolicyRepo{},
			wantErr:   true,
			errSubstr: "rotation_interval_minutes must be positive",
		},
		{
			name:      "create fails",
			req:       &SetPolicyRequest{InterfaceID: 1, SelectionStrategy: value_objects.Manual},
			repo:      &fakePolicyRepo{byInterface: nil, createErr: errBoom},
			wantErr:   true,
			errSubstr: "create policy failed",
		},
		{
			name:    "create new policy",
			req:     &SetPolicyRequest{InterfaceID: 1, SelectionStrategy: value_objects.Manual, PreferredCountries: []string{"DE", "AT"}},
			repo:    &fakePolicyRepo{byInterface: nil},
			wantErr: false,
		},
		{
			name: "update existing policy",
			req:  &SetPolicyRequest{InterfaceID: 1, SelectionStrategy: value_objects.LowestLatency},
			repo: &fakePolicyRepo{byInterface: &entities.RoutingPolicy{
				ID: uuid.New(), InterfaceID: 1, SelectionStrategy: value_objects.Manual,
			}},
			wantErr:     false,
			wantUpdated: true,
		},
		{
			name: "update fails",
			req:  &SetPolicyRequest{InterfaceID: 1, SelectionStrategy: value_objects.LowestLatency},
			repo: &fakePolicyRepo{
				byInterface: &entities.RoutingPolicy{ID: uuid.New(), InterfaceID: 1},
				updateErr:   errBoom,
			},
			wantErr:   true,
			errSubstr: "update policy failed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			uc := NewSetRoutingPolicyUseCase(tc.repo)
			resp, err := uc.Execute(context.Background(), tc.req)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error")
				}
				if tc.errSubstr != "" && !strings.Contains(err.Error(), tc.errSubstr) {
					t.Fatalf("error %q missing %q", err, tc.errSubstr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.StrategyApplied != tc.req.SelectionStrategy {
				t.Errorf("strategy = %v", resp.StrategyApplied)
			}
			if tc.wantUpdated && tc.repo.updateCall != 1 {
				t.Errorf("expected update to be called")
			}
		})
	}
}

// ---------------------------------------------------------------------------
// SelectBestEndpointUseCase
// ---------------------------------------------------------------------------

func TestSelectBestEndpoint(t *testing.T) {
	prov := healthyProvider(t)

	t.Run("policy retrieval fails", func(t *testing.T) {
		policyRepo := &fakePolicyRepo{byInterfaceErr: errBoom}
		selector := services.NewOverlaySelector(&fakeProviderRepo{}, policyRepo)
		uc := NewSelectBestEndpointUseCase(selector, policyRepo, &fakeProviderRepo{}, &fakeHistoryRepo{})
		_, err := uc.Execute(context.Background(), &SelectEndpointRequest{InterfaceID: 1})
		if err == nil || !strings.Contains(err.Error(), "get policy failed") {
			t.Fatalf("want get policy failed, got %v", err)
		}
	})

	t.Run("nil policy", func(t *testing.T) {
		policyRepo := &fakePolicyRepo{byInterface: nil}
		selector := services.NewOverlaySelector(&fakeProviderRepo{}, policyRepo)
		uc := NewSelectBestEndpointUseCase(selector, policyRepo, &fakeProviderRepo{}, &fakeHistoryRepo{})
		_, err := uc.Execute(context.Background(), &SelectEndpointRequest{InterfaceID: 1})
		if err == nil || !strings.Contains(err.Error(), "no routing policy configured") {
			t.Fatalf("want no routing policy, got %v", err)
		}
	})

	t.Run("selection not needed without force", func(t *testing.T) {
		policy := &entities.RoutingPolicy{
			ID: uuid.New(), InterfaceID: 1,
			SelectionStrategy: value_objects.Manual,
			EnableRotation:    false,
		}
		policyRepo := &fakePolicyRepo{byInterface: policy}
		selector := services.NewOverlaySelector(&fakeProviderRepo{}, policyRepo)
		uc := NewSelectBestEndpointUseCase(selector, policyRepo, &fakeProviderRepo{}, &fakeHistoryRepo{})
		_, err := uc.Execute(context.Background(), &SelectEndpointRequest{InterfaceID: 1, ForceSelection: false})
		if err == nil || !strings.Contains(err.Error(), "provider selection not needed") {
			t.Fatalf("want selection not needed, got %v", err)
		}
	})

	t.Run("happy manual selection forced", func(t *testing.T) {
		fb := prov.ID
		policy := &entities.RoutingPolicy{
			ID: uuid.New(), InterfaceID: 1,
			SelectionStrategy:  value_objects.Manual,
			FallbackProviderID: &fb,
		}
		provRepo := &fakeProviderRepo{
			getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov},
		}
		policyRepo := &fakePolicyRepo{byInterface: policy}
		selector := services.NewOverlaySelector(provRepo, policyRepo)
		hist := &fakeHistoryRepo{}
		uc := NewSelectBestEndpointUseCase(selector, policyRepo, provRepo, hist)
		resp, err := uc.Execute(context.Background(), &SelectEndpointRequest{
			InterfaceID: 1, ForceSelection: true, TriggerType: entities.TriggerManual,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.ProviderID != prov.ID {
			t.Errorf("provider id = %v", resp.ProviderID)
		}
		if resp.StrategyUsed != value_objects.Manual {
			t.Errorf("strategy = %v", resp.StrategyUsed)
		}
		if resp.SelectionReason != "Manual provider selection" {
			t.Errorf("reason = %q", resp.SelectionReason)
		}
		if provRepo.setActiveCall == 0 {
			t.Errorf("expected SetActive to be called")
		}
	})

	t.Run("selection fails when manual without fallback", func(t *testing.T) {
		policy := &entities.RoutingPolicy{
			ID: uuid.New(), InterfaceID: 1,
			SelectionStrategy: value_objects.Manual,
		}
		policyRepo := &fakePolicyRepo{byInterface: policy}
		selector := services.NewOverlaySelector(&fakeProviderRepo{}, policyRepo)
		uc := NewSelectBestEndpointUseCase(selector, policyRepo, &fakeProviderRepo{}, &fakeHistoryRepo{})
		_, err := uc.Execute(context.Background(), &SelectEndpointRequest{InterfaceID: 1, ForceSelection: true})
		if err == nil || !strings.Contains(err.Error(), "provider selection failed") {
			t.Fatalf("want provider selection failed, got %v", err)
		}
	})
}

func TestSelectBestEndpoint_BuildSelectionReason(t *testing.T) {
	uc := &SelectBestEndpointUseCase{}
	tests := []struct {
		strategy value_objects.SelectionStrategy
		want     string
	}{
		{value_objects.Manual, "Manual provider selection"},
		{value_objects.LowestLatency, "Lowest latency provider selected"},
		{value_objects.CountryPreference, "Country preference policy applied"},
		{value_objects.RoundRobin, "Round-robin rotation"},
		{value_objects.Random, "Random provider selection"},
		{value_objects.SelectionStrategy("other"), "Automatic provider selection"},
	}
	for _, tc := range tests {
		policy := &entities.RoutingPolicy{SelectionStrategy: tc.strategy}
		if got := uc.buildSelectionReason(policy); got != tc.want {
			t.Errorf("reason(%v) = %q, want %q", tc.strategy, got, tc.want)
		}
	}
}
