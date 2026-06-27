package use_cases

import (
	"context"
	"encoding/base64"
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

// fakeRoutingRuleRepo implements repositories.PeerRoutingRuleRepository.
type fakeRoutingRuleRepo struct {
	deleteByTypeN   int
	deleteByTypeErr error

	getByCountry    *entities.PeerRoutingRule
	getByCountryErr error

	createErr error
	updateErr error

	byInterface    []*entities.PeerRoutingRule
	byInterfaceErr error
}

func (f *fakeRoutingRuleRepo) Create(ctx context.Context, rule *entities.PeerRoutingRule) error {
	return f.createErr
}

func (f *fakeRoutingRuleRepo) GetByID(ctx context.Context, id int) (*entities.PeerRoutingRule, error) {
	return nil, nil
}

func (f *fakeRoutingRuleRepo) GetByInterface(ctx context.Context, interfaceID int) ([]*entities.PeerRoutingRule, error) {
	return f.byInterface, f.byInterfaceErr
}

func (f *fakeRoutingRuleRepo) GetByInterfaceAndCountry(ctx context.Context, interfaceID int, countryCode string) (*entities.PeerRoutingRule, error) {
	return f.getByCountry, f.getByCountryErr
}

func (f *fakeRoutingRuleRepo) GetByInterfaceAndPeer(ctx context.Context, interfaceID, peerID int) (*entities.PeerRoutingRule, error) {
	return nil, nil
}

func (f *fakeRoutingRuleRepo) GetActiveByCountry(ctx context.Context, interfaceID int, countryCode string) (*entities.PeerRoutingRule, error) {
	return nil, nil
}

func (f *fakeRoutingRuleRepo) GetActiveByPeer(ctx context.Context, interfaceID, peerID int) (*entities.PeerRoutingRule, error) {
	return nil, nil
}

func (f *fakeRoutingRuleRepo) Update(ctx context.Context, rule *entities.PeerRoutingRule) error {
	return f.updateErr
}

func (f *fakeRoutingRuleRepo) UpdatePriority(ctx context.Context, id, priority int) error { return nil }
func (f *fakeRoutingRuleRepo) Enable(ctx context.Context, id int) error                   { return nil }
func (f *fakeRoutingRuleRepo) Disable(ctx context.Context, id int) error                  { return nil }
func (f *fakeRoutingRuleRepo) Delete(ctx context.Context, id int) error                   { return nil }

func (f *fakeRoutingRuleRepo) DeleteByInterfaceAndType(ctx context.Context, interfaceID int, ruleType string) (int, error) {
	return f.deleteByTypeN, f.deleteByTypeErr
}

func (f *fakeRoutingRuleRepo) DeleteByInterface(ctx context.Context, interfaceID int) (int, error) {
	return 0, nil
}

func (f *fakeRoutingRuleRepo) CountByInterface(ctx context.Context, interfaceID int) (int, error) {
	return 0, nil
}

func (f *fakeRoutingRuleRepo) ListGeoRules(ctx context.Context, interfaceID int) ([]*entities.PeerRoutingRule, error) {
	return nil, nil
}

func (f *fakeRoutingRuleRepo) ListPeerRules(ctx context.Context, interfaceID int) ([]*entities.PeerRoutingRule, error) {
	return nil, nil
}

// fakeInterfaceRepo implements repositories.InterfaceRepository.
type fakeInterfaceRepo struct {
	exists    bool
	existsErr error
}

func (f *fakeInterfaceRepo) Exists(ctx context.Context, interfaceID int) (bool, error) {
	return f.exists, f.existsErr
}

func (f *fakeInterfaceRepo) GetName(ctx context.Context, interfaceID int) (string, error) {
	return "", nil
}

func (f *fakeInterfaceRepo) ListAll(ctx context.Context) ([]int, error) { return nil, nil }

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
// ListOverlayProvidersUseCase
// ---------------------------------------------------------------------------

func TestListOverlayProviders(t *testing.T) {
	prov := healthyProvider(t)
	cc := "DE"

	tests := []struct {
		name      string
		req       *ListRequest
		repo      *fakeProviderRepo
		wantErr   bool
		errSubstr string
		wantTotal int
	}{
		{
			name:      "invalid interface",
			req:       &ListRequest{InterfaceID: 0},
			repo:      &fakeProviderRepo{},
			wantErr:   true,
			errSubstr: "invalid interface_id",
		},
		{
			name:      "by country",
			req:       &ListRequest{InterfaceID: 1, CountryCode: &cc},
			repo:      &fakeProviderRepo{byCountry: []*entities.OverlayProvider{prov}},
			wantTotal: 1,
		},
		{
			name:      "by country error",
			req:       &ListRequest{InterfaceID: 1, CountryCode: &cc},
			repo:      &fakeProviderRepo{byCountryErr: errBoom},
			wantErr:   true,
			errSubstr: "retrieve providers failed",
		},
		{
			name:      "healthy only",
			req:       &ListRequest{InterfaceID: 1, HealthyOnly: true},
			repo:      &fakeProviderRepo{healthy: []*entities.OverlayProvider{prov, prov}},
			wantTotal: 2,
		},
		{
			name:      "all by interface",
			req:       &ListRequest{InterfaceID: 1},
			repo:      &fakeProviderRepo{byInterface: []*entities.OverlayProvider{prov}},
			wantTotal: 1,
		},
		{
			name:      "all by interface empty",
			req:       &ListRequest{InterfaceID: 1},
			repo:      &fakeProviderRepo{byInterface: nil},
			wantTotal: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			uc := NewListOverlayProvidersUseCase(tc.repo)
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
			if resp.Total != tc.wantTotal {
				t.Errorf("total = %d, want %d", resp.Total, tc.wantTotal)
			}
			for _, info := range resp.Providers {
				if info.Endpoint != prov.PeerEndpoint {
					t.Errorf("endpoint = %s", info.Endpoint)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// DeleteOverlayProviderUseCase
// ---------------------------------------------------------------------------

func TestDeleteOverlayProvider(t *testing.T) {
	prov := healthyProvider(t)

	tests := []struct {
		name      string
		repo      *fakeProviderRepo
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "provider not found",
			repo:      &fakeProviderRepo{getByIDErr: errBoom},
			wantErr:   true,
			errSubstr: "provider not found",
		},
		{
			name:      "delete fails",
			repo:      &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov}, deleteErr: errBoom},
			wantErr:   true,
			errSubstr: "delete provider failed",
		},
		{
			name: "happy delete",
			repo: &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			uc := NewDeleteOverlayProviderUseCase(tc.repo, &fakeHistoryRepo{})
			resp, err := uc.Execute(context.Background(), &DeleteRequest{ProviderID: prov.ID})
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
			if !resp.Deleted || resp.ProviderName != prov.ProviderName {
				t.Errorf("bad response: %+v", resp)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// ActivateOverlayProviderUseCase
// ---------------------------------------------------------------------------

func TestActivateOverlayProvider(t *testing.T) {
	healthy := healthyProvider(t)
	unhealthy := healthyProvider(t)
	unhealthy.HealthStatus = value_objects.Unreachable

	tests := []struct {
		name      string
		provRepo  *fakeProviderRepo
		histRepo  *fakeHistoryRepo
		req       *ActivateRequest
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "provider not found",
			provRepo:  &fakeProviderRepo{getByIDErr: errBoom},
			histRepo:  &fakeHistoryRepo{},
			req:       &ActivateRequest{InterfaceID: 1, ProviderID: healthy.ID, TriggerType: entities.TriggerManual},
			wantErr:   true,
			errSubstr: "provider not found",
		},
		{
			name:      "provider unhealthy",
			provRepo:  &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{unhealthy.ID: unhealthy}},
			histRepo:  &fakeHistoryRepo{},
			req:       &ActivateRequest{InterfaceID: 1, ProviderID: unhealthy.ID, TriggerType: entities.TriggerManual},
			wantErr:   true,
			errSubstr: "not healthy",
		},
		{
			name:      "set active fails",
			provRepo:  &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{healthy.ID: healthy}, setActiveErr: errBoom},
			histRepo:  &fakeHistoryRepo{},
			req:       &ActivateRequest{InterfaceID: 1, ProviderID: healthy.ID, TriggerType: entities.TriggerManual},
			wantErr:   true,
			errSubstr: "update routing policy failed",
		},
		{
			name:      "history create fails",
			provRepo:  &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{healthy.ID: healthy}},
			histRepo:  &fakeHistoryRepo{createErr: errBoom},
			req:       &ActivateRequest{InterfaceID: 1, ProviderID: healthy.ID, TriggerType: entities.TriggerManual},
			wantErr:   true,
			errSubstr: "record history failed",
		},
		{
			name:     "happy activate with metadata",
			provRepo: &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{healthy.ID: healthy}},
			histRepo: &fakeHistoryRepo{},
			req: &ActivateRequest{
				InterfaceID: 1, ProviderID: healthy.ID, TriggerType: entities.TriggerAPI,
				Metadata: map[string]interface{}{"k": "v"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			uc := NewActivateOverlayProviderUseCase(tc.provRepo, tc.histRepo)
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
			if resp.Endpoint != healthy.PeerEndpoint || resp.PublicKey != healthy.PeerPublicKey {
				t.Errorf("bad response: %+v", resp)
			}
			if resp.AllowedIPs != strings.Join(healthy.PeerAllowedIPs, ", ") {
				t.Errorf("allowed ips = %q", resp.AllowedIPs)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// HealthCheckProviderUseCase
// ---------------------------------------------------------------------------

func TestHealthCheckProvider(t *testing.T) {
	prov := healthyProvider(t)

	t.Run("provider not found", func(t *testing.T) {
		uc := NewHealthCheckProviderUseCase(&fakeProviderRepo{getByIDErr: errBoom}, &fakeHistoryRepo{})
		_, err := uc.Execute(context.Background(), &HealthCheckRequest{ProviderID: prov.ID})
		if err == nil || !strings.Contains(err.Error(), "provider not found") {
			t.Fatalf("want provider not found, got %v", err)
		}
	})

	t.Run("update metrics fails", func(t *testing.T) {
		p := healthyProvider(t)
		p.PeerEndpoint = "bad-endpoint-without-port"
		repo := &fakeProviderRepo{
			getByID:         map[uuid.UUID]*entities.OverlayProvider{p.ID: p},
			updateHealthErr: errBoom,
		}
		uc := NewHealthCheckProviderUseCase(repo, &fakeHistoryRepo{})
		_, err := uc.Execute(context.Background(), &HealthCheckRequest{ProviderID: p.ID})
		if err == nil || !strings.Contains(err.Error(), "update health metrics failed") {
			t.Fatalf("want update health metrics failed, got %v", err)
		}
	})

	t.Run("invalid endpoint format returns unknown", func(t *testing.T) {
		p := healthyProvider(t)
		p.PeerEndpoint = "no-port"
		repo := &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{p.ID: p}}
		uc := NewHealthCheckProviderUseCase(repo, &fakeHistoryRepo{})
		resp, err := uc.Execute(context.Background(), &HealthCheckRequest{ProviderID: p.ID, TimeoutSeconds: 1})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.HealthStatus != value_objects.Unknown {
			t.Errorf("status = %v, want unknown", resp.HealthStatus)
		}
		if resp.ErrorMessage == nil {
			t.Errorf("expected error message for invalid endpoint")
		}
	})

	t.Run("unreachable endpoint records failure", func(t *testing.T) {
		p := healthyProvider(t)
		// 192.0.2.0/24 is TEST-NET-1, guaranteed non-routable.
		p.PeerEndpoint = "192.0.2.1:9"
		repo := &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{p.ID: p}}
		hist := &fakeHistoryRepo{}
		uc := NewHealthCheckProviderUseCase(repo, hist)
		resp, err := uc.Execute(context.Background(), &HealthCheckRequest{
			ProviderID: p.ID, TimeoutSeconds: 1, RecordFailure: true,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.HealthStatus != value_objects.Unreachable {
			t.Errorf("status = %v, want unreachable", resp.HealthStatus)
		}
		if resp.Reachable {
			t.Errorf("expected unreachable")
		}
	})
}

func TestHealthCheck_DetermineHealthStatus(t *testing.T) {
	uc := NewHealthCheckProviderUseCase(&fakeProviderRepo{}, &fakeHistoryRepo{})
	tests := []struct {
		latency int
		want    value_objects.HealthStatus
	}{
		{50, value_objects.Healthy},
		{100, value_objects.Healthy},
		{200, value_objects.Degraded},
		{500, value_objects.Degraded},
	}
	for _, tc := range tests {
		if got := uc.determineHealthStatus(tc.latency); got != tc.want {
			t.Errorf("determineHealthStatus(%d) = %v, want %v", tc.latency, got, tc.want)
		}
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

// ---------------------------------------------------------------------------
// ConfigureGeoRulesUseCase
// ---------------------------------------------------------------------------

func TestConfigureGeoRules(t *testing.T) {
	prov := healthyProvider(t)

	baseRule := func() GeoRule {
		return GeoRule{CountryCode: "DE", RoutingInterfaceID: prov.ID, Priority: 1}
	}

	t.Run("invalid interface id", func(t *testing.T) {
		uc := NewConfigureGeoRulesUseCase(&fakeRoutingRuleRepo{}, &fakeProviderRepo{}, &fakeInterfaceRepo{})
		_, err := uc.Execute(context.Background(), &ConfigureGeoRulesRequest{ServerInterfaceID: 0})
		if err == nil || !strings.Contains(err.Error(), "invalid server_interface_id") {
			t.Fatalf("want invalid id, got %v", err)
		}
	})

	t.Run("interface existence error", func(t *testing.T) {
		uc := NewConfigureGeoRulesUseCase(&fakeRoutingRuleRepo{}, &fakeProviderRepo{}, &fakeInterfaceRepo{existsErr: errBoom})
		_, err := uc.Execute(context.Background(), &ConfigureGeoRulesRequest{ServerInterfaceID: 1})
		if err == nil || !strings.Contains(err.Error(), "check interface existence") {
			t.Fatalf("want existence error, got %v", err)
		}
	})

	t.Run("interface not found", func(t *testing.T) {
		uc := NewConfigureGeoRulesUseCase(&fakeRoutingRuleRepo{}, &fakeProviderRepo{}, &fakeInterfaceRepo{exists: false})
		_, err := uc.Execute(context.Background(), &ConfigureGeoRulesRequest{ServerInterfaceID: 5})
		if err == nil || !strings.Contains(err.Error(), "not found") {
			t.Fatalf("want not found, got %v", err)
		}
	})

	t.Run("invalid country code", func(t *testing.T) {
		uc := NewConfigureGeoRulesUseCase(&fakeRoutingRuleRepo{}, &fakeProviderRepo{}, &fakeInterfaceRepo{exists: true})
		_, err := uc.Execute(context.Background(), &ConfigureGeoRulesRequest{
			ServerInterfaceID: 1,
			Rules:             []GeoRule{{CountryCode: "de", RoutingInterfaceID: prov.ID}},
		})
		if err == nil || !strings.Contains(err.Error(), "invalid country_code") {
			t.Fatalf("want invalid country, got %v", err)
		}
	})

	t.Run("duplicate country code", func(t *testing.T) {
		provRepo := &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov}}
		uc := NewConfigureGeoRulesUseCase(&fakeRoutingRuleRepo{}, provRepo, &fakeInterfaceRepo{exists: true})
		_, err := uc.Execute(context.Background(), &ConfigureGeoRulesRequest{
			ServerInterfaceID: 1,
			Rules:             []GeoRule{baseRule(), baseRule()},
		})
		if err == nil || !strings.Contains(err.Error(), "duplicate country_code") {
			t.Fatalf("want duplicate, got %v", err)
		}
	})

	t.Run("routing interface not found", func(t *testing.T) {
		uc := NewConfigureGeoRulesUseCase(&fakeRoutingRuleRepo{}, &fakeProviderRepo{getByIDErr: errBoom}, &fakeInterfaceRepo{exists: true})
		_, err := uc.Execute(context.Background(), &ConfigureGeoRulesRequest{
			ServerInterfaceID: 1,
			Rules:             []GeoRule{baseRule()},
		})
		if err == nil || !strings.Contains(err.Error(), "routing interface not found") {
			t.Fatalf("want routing interface not found, got %v", err)
		}
	})

	t.Run("negative priority", func(t *testing.T) {
		provRepo := &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov}}
		uc := NewConfigureGeoRulesUseCase(&fakeRoutingRuleRepo{}, provRepo, &fakeInterfaceRepo{exists: true})
		_, err := uc.Execute(context.Background(), &ConfigureGeoRulesRequest{
			ServerInterfaceID: 1,
			Rules:             []GeoRule{{CountryCode: "DE", RoutingInterfaceID: prov.ID, Priority: -1}},
		})
		if err == nil || !strings.Contains(err.Error(), "priority cannot be negative") {
			t.Fatalf("want negative priority, got %v", err)
		}
	})

	t.Run("create new rule with replace", func(t *testing.T) {
		provRepo := &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov}}
		created := &entities.PeerRoutingRule{ServerInterfaceID: 1, Enabled: true}
		cc := "DE"
		created.PeerCountryCode = &cc
		ruleRepo := &fakeRoutingRuleRepo{
			deleteByTypeN:   2,
			getByCountryErr: errors.New("no rows in result set"),
			byInterface:     []*entities.PeerRoutingRule{created},
		}
		creator := "admin"
		uc := NewConfigureGeoRulesUseCase(ruleRepo, provRepo, &fakeInterfaceRepo{exists: true})
		resp, err := uc.Execute(context.Background(), &ConfigureGeoRulesRequest{
			ServerInterfaceID: 1,
			Rules:             []GeoRule{baseRule()},
			ReplaceExisting:   true,
			CreatedBy:         &creator,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.RulesDeleted != 2 || resp.RulesCreated != 1 {
			t.Errorf("bad counts: %+v", resp)
		}
		if resp.TotalActiveRules != 1 {
			t.Errorf("total active = %d", resp.TotalActiveRules)
		}
	})

	t.Run("update existing rule", func(t *testing.T) {
		provRepo := &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov}}
		existing := &entities.PeerRoutingRule{ID: 42, ServerInterfaceID: 1}
		ruleRepo := &fakeRoutingRuleRepo{getByCountry: existing}
		uc := NewConfigureGeoRulesUseCase(ruleRepo, provRepo, &fakeInterfaceRepo{exists: true})
		resp, err := uc.Execute(context.Background(), &ConfigureGeoRulesRequest{
			ServerInterfaceID: 1,
			Rules:             []GeoRule{baseRule()},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.RulesUpdated != 1 || resp.RulesCreated != 0 {
			t.Errorf("bad counts: %+v", resp)
		}
	})

	t.Run("delete existing rules fails", func(t *testing.T) {
		provRepo := &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov}}
		ruleRepo := &fakeRoutingRuleRepo{deleteByTypeErr: errBoom}
		uc := NewConfigureGeoRulesUseCase(ruleRepo, provRepo, &fakeInterfaceRepo{exists: true})
		_, err := uc.Execute(context.Background(), &ConfigureGeoRulesRequest{
			ServerInterfaceID: 1,
			Rules:             []GeoRule{baseRule()},
			ReplaceExisting:   true,
		})
		if err == nil || !strings.Contains(err.Error(), "delete existing rules failed") {
			t.Fatalf("want delete failed, got %v", err)
		}
	})

	t.Run("create rule fails", func(t *testing.T) {
		provRepo := &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov}}
		ruleRepo := &fakeRoutingRuleRepo{
			getByCountryErr: errors.New("not found"),
			createErr:       errBoom,
		}
		uc := NewConfigureGeoRulesUseCase(ruleRepo, provRepo, &fakeInterfaceRepo{exists: true})
		_, err := uc.Execute(context.Background(), &ConfigureGeoRulesRequest{
			ServerInterfaceID: 1,
			Rules:             []GeoRule{baseRule()},
		})
		if err == nil || !strings.Contains(err.Error(), "create/update rules failed") {
			t.Fatalf("want create failed, got %v", err)
		}
	})

	t.Run("count active rules fails", func(t *testing.T) {
		provRepo := &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov}}
		ruleRepo := &fakeRoutingRuleRepo{
			getByCountryErr: errors.New("not found"),
			byInterfaceErr:  errBoom,
		}
		uc := NewConfigureGeoRulesUseCase(ruleRepo, provRepo, &fakeInterfaceRepo{exists: true})
		_, err := uc.Execute(context.Background(), &ConfigureGeoRulesRequest{
			ServerInterfaceID: 1,
			Rules:             []GeoRule{baseRule()},
		})
		if err == nil || !strings.Contains(err.Error(), "count active rules failed") {
			t.Fatalf("want count failed, got %v", err)
		}
	})
}

func TestIsValidCountryCode(t *testing.T) {
	tests := []struct {
		code string
		want bool
	}{
		{"DE", true},
		{"US", true},
		{"de", false},
		{"D", false},
		{"DEU", false},
		{"D1", false},
	}
	for _, tc := range tests {
		if got := isValidCountryCode(tc.code); got != tc.want {
			t.Errorf("isValidCountryCode(%q) = %v, want %v", tc.code, got, tc.want)
		}
	}
}

func TestNotFoundAndDuplicateHelpers(t *testing.T) {
	if !isNotFoundError(errors.New("no rows in result set")) {
		t.Error("expected no rows to be not found")
	}
	if !isNotFoundError(errors.New("relation does not exist")) {
		t.Error("expected does not exist to be not found")
	}
	if isNotFoundError(nil) {
		t.Error("nil should not be not found")
	}
	if isNotFoundError(errors.New("some other error")) {
		t.Error("other error should not be not found")
	}
	if !isDuplicateError(errors.New("duplicate key value violates unique constraint")) {
		t.Error("expected duplicate key to be duplicate")
	}
	if isDuplicateError(nil) {
		t.Error("nil should not be duplicate")
	}
}

// ---------------------------------------------------------------------------
// LinkRoutingInterfacesUseCase
// ---------------------------------------------------------------------------

func TestLinkRoutingInterfaces(t *testing.T) {
	prov := healthyProvider(t)
	other := healthyProvider(t)

	t.Run("invalid server interface", func(t *testing.T) {
		uc := NewLinkRoutingInterfacesUseCase(&fakeProviderRepo{}, &fakeInterfaceRepo{})
		_, err := uc.Execute(context.Background(), &LinkRequest{ServerInterfaceID: 0})
		if err == nil || !strings.Contains(err.Error(), "invalid server_interface_id") {
			t.Fatalf("want invalid id, got %v", err)
		}
	})

	t.Run("no routing interfaces", func(t *testing.T) {
		uc := NewLinkRoutingInterfacesUseCase(&fakeProviderRepo{}, &fakeInterfaceRepo{})
		_, err := uc.Execute(context.Background(), &LinkRequest{ServerInterfaceID: 1, RoutingStrategy: "manual"})
		if err == nil || !strings.Contains(err.Error(), "at least one routing_interface_id required") {
			t.Fatalf("want routing required, got %v", err)
		}
	})

	t.Run("invalid strategy", func(t *testing.T) {
		uc := NewLinkRoutingInterfacesUseCase(&fakeProviderRepo{}, &fakeInterfaceRepo{})
		_, err := uc.Execute(context.Background(), &LinkRequest{
			ServerInterfaceID: 1, RoutingInterfaceIDs: []uuid.UUID{prov.ID}, RoutingStrategy: "bogus",
		})
		if err == nil || !strings.Contains(err.Error(), "invalid routing_strategy") {
			t.Fatalf("want invalid strategy, got %v", err)
		}
	})

	t.Run("current provider not in list", func(t *testing.T) {
		stray := uuid.New()
		uc := NewLinkRoutingInterfacesUseCase(&fakeProviderRepo{}, &fakeInterfaceRepo{})
		_, err := uc.Execute(context.Background(), &LinkRequest{
			ServerInterfaceID: 1, RoutingInterfaceIDs: []uuid.UUID{prov.ID},
			RoutingStrategy: "failover", CurrentProviderID: &stray,
		})
		if err == nil || !strings.Contains(err.Error(), "current_provider_id must be in") {
			t.Fatalf("want current provider error, got %v", err)
		}
	})

	t.Run("server interface missing", func(t *testing.T) {
		uc := NewLinkRoutingInterfacesUseCase(&fakeProviderRepo{}, &fakeInterfaceRepo{exists: false})
		_, err := uc.Execute(context.Background(), &LinkRequest{
			ServerInterfaceID: 1, RoutingInterfaceIDs: []uuid.UUID{prov.ID}, RoutingStrategy: "manual",
		})
		if err == nil || !strings.Contains(err.Error(), "server interface validation failed") {
			t.Fatalf("want server interface failed, got %v", err)
		}
	})

	t.Run("routing interface missing", func(t *testing.T) {
		uc := NewLinkRoutingInterfacesUseCase(&fakeProviderRepo{getByIDErr: errBoom}, &fakeInterfaceRepo{exists: true})
		_, err := uc.Execute(context.Background(), &LinkRequest{
			ServerInterfaceID: 1, RoutingInterfaceIDs: []uuid.UUID{prov.ID}, RoutingStrategy: "manual",
		})
		if err == nil || !strings.Contains(err.Error(), "routing interface validation failed") {
			t.Fatalf("want routing interface failed, got %v", err)
		}
	})

	t.Run("happy link two providers", func(t *testing.T) {
		provRepo := &fakeProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{
			prov.ID: prov, other.ID: other,
		}}
		cur := prov.ID
		uc := NewLinkRoutingInterfacesUseCase(provRepo, &fakeInterfaceRepo{exists: true})
		resp, err := uc.Execute(context.Background(), &LinkRequest{
			ServerInterfaceID: 1, RoutingInterfaceIDs: []uuid.UUID{prov.ID, other.ID},
			RoutingStrategy: "round-robin", CurrentProviderID: &cur,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.LinksCreated != 2 {
			t.Errorf("links created = %d", resp.LinksCreated)
		}
		if provRepo.updateStrategyCall != 1 {
			t.Errorf("expected strategy update")
		}
	})

	t.Run("duplicate link counts as existed", func(t *testing.T) {
		provRepo := &fakeProviderRepo{
			getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov},
			linkErr: errors.New("duplicate key value violates unique constraint"),
		}
		uc := NewLinkRoutingInterfacesUseCase(provRepo, &fakeInterfaceRepo{exists: true})
		resp, err := uc.Execute(context.Background(), &LinkRequest{
			ServerInterfaceID: 1, RoutingInterfaceIDs: []uuid.UUID{prov.ID}, RoutingStrategy: "manual",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.LinksAlreadyExisted != 1 || resp.LinksCreated != 0 {
			t.Errorf("bad counts: %+v", resp)
		}
	})

	t.Run("non-duplicate link error propagates", func(t *testing.T) {
		provRepo := &fakeProviderRepo{
			getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov},
			linkErr: errBoom,
		}
		uc := NewLinkRoutingInterfacesUseCase(provRepo, &fakeInterfaceRepo{exists: true})
		_, err := uc.Execute(context.Background(), &LinkRequest{
			ServerInterfaceID: 1, RoutingInterfaceIDs: []uuid.UUID{prov.ID}, RoutingStrategy: "manual",
		})
		if err == nil || !strings.Contains(err.Error(), "link operation failed") {
			t.Fatalf("want link operation failed, got %v", err)
		}
	})

	t.Run("update strategy fails", func(t *testing.T) {
		provRepo := &fakeProviderRepo{
			getByID:           map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov},
			updateStrategyErr: errBoom,
		}
		uc := NewLinkRoutingInterfacesUseCase(provRepo, &fakeInterfaceRepo{exists: true})
		_, err := uc.Execute(context.Background(), &LinkRequest{
			ServerInterfaceID: 1, RoutingInterfaceIDs: []uuid.UUID{prov.ID}, RoutingStrategy: "manual",
		})
		if err == nil || !strings.Contains(err.Error(), "update routing strategy failed") {
			t.Fatalf("want update strategy failed, got %v", err)
		}
	})
}

func TestContainsHelper(t *testing.T) {
	if !contains("hello world", "world") {
		t.Error("expected contains to find substring")
	}
	if !contains("exact", "exact") {
		t.Error("expected contains to match equal strings")
	}
	if contains("hi", "longer") {
		t.Error("did not expect match for longer needle")
	}
	if contains("abc", "xyz") {
		t.Error("did not expect match for absent needle")
	}
}

// ---------------------------------------------------------------------------
// ImportOverlayProviderUseCase
// ---------------------------------------------------------------------------

func b64conf(conf string) string {
	return base64.StdEncoding.EncodeToString([]byte(conf))
}

func TestImportOverlayProvider(t *testing.T) {
	validConf := "[Interface]\n" +
		"PrivateKey = " + validWGKey + "\n" +
		"Address = 10.70.23.254/32\n" +
		"DNS = 1.1.1.1\n" +
		"MTU = 1420\n" +
		"[Peer]\n" +
		"PublicKey = " + validWGKey + "\n" +
		"PresharedKey = " + validWGKey + "\n" +
		"Endpoint = 1.2.3.4:51820\n" +
		"AllowedIPs = 0.0.0.0/0\n" +
		"PersistentKeepalive = 25\n"

	t.Run("invalid base64", func(t *testing.T) {
		uc := NewImportOverlayProviderUseCase(nil, &fakeProviderRepo{}, nil)
		_, err := uc.Execute(context.Background(), &ImportRequest{ProviderName: "x", ConfigFile: "!!!not-base64!!!"})
		if err == nil || !strings.Contains(err.Error(), "parse config failed") {
			t.Fatalf("want parse config failed, got %v", err)
		}
	})

	t.Run("parse fails on empty config", func(t *testing.T) {
		uc := NewImportOverlayProviderUseCase(nil, &fakeProviderRepo{}, nil)
		_, err := uc.Execute(context.Background(), &ImportRequest{ProviderName: "x", ConfigFile: b64conf("")})
		if err == nil || !strings.Contains(err.Error(), "parse config failed") {
			t.Fatalf("want parse config failed, got %v", err)
		}
	})

	t.Run("save provider fails", func(t *testing.T) {
		repo := &fakeProviderRepo{createErr: errBoom}
		uc := NewImportOverlayProviderUseCase(nil, repo, nil)
		_, err := uc.Execute(context.Background(), &ImportRequest{
			ProviderName: "Mullvad", ConfigFile: b64conf(validConf),
		})
		if err == nil || !strings.Contains(err.Error(), "save provider failed") {
			t.Fatalf("want save failed, got %v", err)
		}
	})

	t.Run("happy import", func(t *testing.T) {
		repo := &fakeProviderRepo{}
		cc := "DE"
		city := "Berlin"
		by := "admin"
		uc := NewImportOverlayProviderUseCase(nil, repo, nil)
		resp, err := uc.Execute(context.Background(), &ImportRequest{
			ProviderName: "Mullvad", CountryCode: &cc, City: &city, ImportedBy: &by,
			ConfigFile: b64conf(validConf),
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.ImportStatus != entities.ImportSuccess {
			t.Errorf("status = %v", resp.ImportStatus)
		}
		if repo.created == nil {
			t.Fatalf("expected provider to be created")
		}
		if repo.created.PeerPresharedKey == nil {
			t.Errorf("expected preshared key carried over")
		}
		if repo.created.CountryCode == nil || *repo.created.CountryCode != "DE" {
			t.Errorf("country not set")
		}
		if repo.created.ImportedBy == nil || *repo.created.ImportedBy != "admin" {
			t.Errorf("imported_by not set")
		}
	})

	t.Run("missing private key", func(t *testing.T) {
		conf := "[Interface]\nAddress = 10.0.0.1/32\n[Peer]\nPublicKey = " + validWGKey + "\nEndpoint = 1.2.3.4:51820\n"
		uc := NewImportOverlayProviderUseCase(nil, &fakeProviderRepo{}, nil)
		_, err := uc.Execute(context.Background(), &ImportRequest{ProviderName: "x", ConfigFile: b64conf(conf)})
		if err == nil || !strings.Contains(err.Error(), "missing PrivateKey") {
			t.Fatalf("want missing PrivateKey, got %v", err)
		}
	})
}

func TestGenerateInterfaceName(t *testing.T) {
	cc := "DE"
	tests := []struct {
		name        string
		provider    string
		countryCode *string
		want        string
	}{
		{"simple", "mullvad", nil, "wg-mullvad"},
		{"with country", "mullvad", &cc, "wg-mullvad-de"},
		{"spaces lowercased", "Nord VPN", nil, "wg-nord-vpn"},
		{"truncated long no country", "verylongprovidername", nil, "wg-verylongprov"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := generateInterfaceName(tc.provider, tc.countryCode)
			if got != tc.want {
				t.Errorf("generateInterfaceName(%q) = %q, want %q", tc.provider, got, tc.want)
			}
			if len(got) > 15 {
				t.Errorf("name %q exceeds 15 chars", got)
			}
		})
	}
}

func TestGenerateInterfaceName_TruncationWithCountry(t *testing.T) {
	cc := "US"
	got := generateInterfaceName("verylongprovidername", &cc)
	if len(got) > 15 {
		t.Errorf("name %q exceeds 15 chars", got)
	}
	if !strings.HasPrefix(got, "wg-") || !strings.HasSuffix(got, "-us") {
		t.Errorf("unexpected name with country: %q", got)
	}
}

// ---------------------------------------------------------------------------
// ImportOverlayInterfaceUseCase (DB is a placeholder; only error paths reachable)
// ---------------------------------------------------------------------------

func TestImportOverlayInterface_ErrorPaths(t *testing.T) {
	uc := NewImportOverlayInterfaceUseCase(nil)

	t.Run("invalid base64", func(t *testing.T) {
		_, err := uc.Execute(context.Background(), &ImportInterfaceRequest{ConfigFile: "!!!bad!!!"})
		if err == nil || !strings.Contains(err.Error(), "base64 decode failed") {
			t.Fatalf("want base64 decode failed, got %v", err)
		}
	})

	t.Run("parse fails", func(t *testing.T) {
		_, err := uc.Execute(context.Background(), &ImportInterfaceRequest{ConfigFile: b64conf("garbage without sections")})
		if err == nil || !strings.Contains(err.Error(), "parse config failed") {
			t.Fatalf("want parse config failed, got %v", err)
		}
	})
}

func TestImportOverlayInterface_GetInterfaceName(t *testing.T) {
	uc := NewImportOverlayInterfaceUseCase(nil)

	override := "custom-iface"
	emptyIface := parserIface(t, nil)
	if got := uc.getInterfaceName(&emptyIface, &ImportInterfaceRequest{InterfaceName: &override}); got != "custom-iface" {
		t.Errorf("override name = %q", got)
	}

	iface := parserIface(t, []string{"10.5.6.7/24"})
	name := uc.getInterfaceName(&iface, &ImportInterfaceRequest{})
	if !strings.HasPrefix(name, "overlay-") {
		t.Errorf("derived name = %q", name)
	}
	if len(name) > 15 {
		t.Errorf("name %q exceeds 15 chars", name)
	}

	// No address -> uuid fallback.
	empty := parserIface(t, nil)
	fallback := uc.getInterfaceName(&empty, &ImportInterfaceRequest{})
	if !strings.HasPrefix(fallback, "overlay-") {
		t.Errorf("fallback name = %q", fallback)
	}
}
