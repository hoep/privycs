package services

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// svcValidWGKey is a syntactically valid 44-character base64 WireGuard key.
const svcValidWGKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="

var errSvcBoom = errors.New("svc boom")

// ---------------------------------------------------------------------------
// Fake: repositories.OverlayProviderRepository (only methods OverlaySelector uses)
// ---------------------------------------------------------------------------

type fakeSelProviderRepo struct {
	getByID    map[uuid.UUID]*entities.OverlayProvider
	getByIDErr error

	healthy    []*entities.OverlayProvider
	healthyErr error

	active    *entities.OverlayProvider
	activeErr error
}

func (f *fakeSelProviderRepo) Create(ctx context.Context, p *entities.OverlayProvider) error {
	return nil
}

func (f *fakeSelProviderRepo) GetByID(ctx context.Context, id uuid.UUID) (*entities.OverlayProvider, error) {
	if f.getByIDErr != nil {
		return nil, f.getByIDErr
	}
	if p, ok := f.getByID[id]; ok {
		return p, nil
	}
	return nil, errors.New("not found")
}

func (f *fakeSelProviderRepo) GetByInterface(ctx context.Context, interfaceID int) ([]*entities.OverlayProvider, error) {
	return nil, nil
}

func (f *fakeSelProviderRepo) GetHealthy(ctx context.Context, interfaceID int) ([]*entities.OverlayProvider, error) {
	return f.healthy, f.healthyErr
}

func (f *fakeSelProviderRepo) GetByCountry(ctx context.Context, interfaceID int, countryCode string) ([]*entities.OverlayProvider, error) {
	return nil, nil
}

func (f *fakeSelProviderRepo) GetActive(ctx context.Context, interfaceID int) (*entities.OverlayProvider, error) {
	return f.active, f.activeErr
}

func (f *fakeSelProviderRepo) Update(ctx context.Context, p *entities.OverlayProvider) error {
	return nil
}

func (f *fakeSelProviderRepo) UpdateHealthMetrics(ctx context.Context, id uuid.UUID, latency int, status value_objects.HealthStatus) error {
	return nil
}

func (f *fakeSelProviderRepo) SetActive(ctx context.Context, providerID uuid.UUID) error { return nil }
func (f *fakeSelProviderRepo) Delete(ctx context.Context, id uuid.UUID) error            { return nil }

func (f *fakeSelProviderRepo) CountByInterface(ctx context.Context, interfaceID int) (int, error) {
	return 0, nil
}

func (f *fakeSelProviderRepo) ListAll(ctx context.Context) ([]*entities.OverlayProvider, error) {
	return nil, nil
}

func (f *fakeSelProviderRepo) LinkToInterface(ctx context.Context, interfaceID int, providerID uuid.UUID, priority int, addedBy *string) error {
	return nil
}

func (f *fakeSelProviderRepo) UnlinkFromInterface(ctx context.Context, interfaceID int, providerID uuid.UUID) error {
	return nil
}

func (f *fakeSelProviderRepo) UpdateLinkPriority(ctx context.Context, interfaceID int, providerID uuid.UUID, priority int) error {
	return nil
}

func (f *fakeSelProviderRepo) UpdateRoutingStrategy(ctx context.Context, interfaceID int, strategy string, currentProviderID *uuid.UUID) error {
	return nil
}

func (f *fakeSelProviderRepo) GetLinkedInterfaces(ctx context.Context, providerID uuid.UUID) ([]int, error) {
	return nil, nil
}

// fakeSelPolicyRepo implements repositories.RoutingPolicyRepository (unused calls).
type fakeSelPolicyRepo struct{}

func (f *fakeSelPolicyRepo) Create(ctx context.Context, p *entities.RoutingPolicy) error { return nil }
func (f *fakeSelPolicyRepo) GetByInterface(ctx context.Context, interfaceID int) (*entities.RoutingPolicy, error) {
	return nil, nil
}
func (f *fakeSelPolicyRepo) GetByID(ctx context.Context, id uuid.UUID) (*entities.RoutingPolicy, error) {
	return nil, nil
}
func (f *fakeSelPolicyRepo) Update(ctx context.Context, p *entities.RoutingPolicy) error { return nil }
func (f *fakeSelPolicyRepo) Delete(ctx context.Context, id uuid.UUID) error              { return nil }
func (f *fakeSelPolicyRepo) GetRotationDue(ctx context.Context) ([]*entities.RoutingPolicy, error) {
	return nil, nil
}

// healthyProviderWithLatency builds a healthy provider with country + latency.
func healthyProviderWithLatency(t *testing.T, cc string, latency int) *entities.OverlayProvider {
	t.Helper()
	p, err := entities.NewOverlayProvider("Prov", "wg-prov", svcValidWGKey, "10.70.23.254/32", svcValidWGKey, "1.2.3.4:51820")
	if err != nil {
		t.Fatalf("build provider: %v", err)
	}
	p.HealthStatus = value_objects.Healthy
	c := cc
	p.CountryCode = &c
	l := latency
	p.LatencyMs = &l
	return p
}

// ---------------------------------------------------------------------------
// OverlaySelector
// ---------------------------------------------------------------------------

func newSelector(provRepo *fakeSelProviderRepo) *OverlaySelector {
	return NewOverlaySelector(provRepo, &fakeSelPolicyRepo{})
}

func TestOverlaySelector_SelectProvider_UnknownStrategy(t *testing.T) {
	sel := newSelector(&fakeSelProviderRepo{})
	policy := &entities.RoutingPolicy{SelectionStrategy: value_objects.SelectionStrategy("bogus")}
	if _, err := sel.SelectProvider(context.Background(), 1, policy); err == nil {
		t.Fatal("expected unknown strategy error")
	}
}

func TestOverlaySelector_ManualSelection(t *testing.T) {
	prov := healthyProviderWithLatency(t, "DE", 10)
	repo := &fakeSelProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov}}
	sel := newSelector(repo)

	// happy
	got, err := sel.ManualSelection(context.Background(), &prov.ID)
	if err != nil {
		t.Fatalf("ManualSelection: %v", err)
	}
	if got.ID != prov.ID {
		t.Error("wrong provider")
	}

	// nil providerID
	if _, err := sel.ManualSelection(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil provider id")
	}

	// not found
	missing := uuid.New()
	if _, err := sel.ManualSelection(context.Background(), &missing); err == nil {
		t.Fatal("expected not-found error")
	}

	// unhealthy
	unhealthy := healthyProviderWithLatency(t, "DE", 10)
	unhealthy.HealthStatus = value_objects.Unreachable
	repo2 := &fakeSelProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{unhealthy.ID: unhealthy}}
	if _, err := newSelector(repo2).ManualSelection(context.Background(), &unhealthy.ID); err == nil {
		t.Fatal("expected unhealthy error")
	}
}

func TestOverlaySelector_SelectProvider_Manual(t *testing.T) {
	prov := healthyProviderWithLatency(t, "DE", 10)
	repo := &fakeSelProviderRepo{getByID: map[uuid.UUID]*entities.OverlayProvider{prov.ID: prov}}
	sel := newSelector(repo)
	policy := &entities.RoutingPolicy{SelectionStrategy: value_objects.Manual, FallbackProviderID: &prov.ID}
	got, err := sel.SelectProvider(context.Background(), 1, policy)
	if err != nil || got.ID != prov.ID {
		t.Fatalf("SelectProvider manual: got %v err %v", got, err)
	}
}

func TestOverlaySelector_LowestLatency(t *testing.T) {
	low := healthyProviderWithLatency(t, "DE", 5)
	high := healthyProviderWithLatency(t, "FR", 80)
	repo := &fakeSelProviderRepo{healthy: []*entities.OverlayProvider{high, low}}
	sel := newSelector(repo)

	policy := &entities.RoutingPolicy{SelectionStrategy: value_objects.LowestLatency}
	got, err := sel.LowestLatency(context.Background(), 1, policy)
	if err != nil {
		t.Fatalf("LowestLatency: %v", err)
	}
	if got.ID != low.ID {
		t.Error("expected lowest latency provider")
	}

	// via SelectProvider dispatch
	if _, err := sel.SelectProvider(context.Background(), 1, policy); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
}

func TestOverlaySelector_LowestLatency_NoHealthy(t *testing.T) {
	sel := newSelector(&fakeSelProviderRepo{healthy: nil})
	policy := &entities.RoutingPolicy{SelectionStrategy: value_objects.LowestLatency}
	if _, err := sel.LowestLatency(context.Background(), 1, policy); err == nil {
		t.Fatal("expected no-healthy error")
	}
}

func TestOverlaySelector_LowestLatency_RepoError(t *testing.T) {
	sel := newSelector(&fakeSelProviderRepo{healthyErr: errSvcBoom})
	policy := &entities.RoutingPolicy{SelectionStrategy: value_objects.LowestLatency}
	if _, err := sel.LowestLatency(context.Background(), 1, policy); err == nil {
		t.Fatal("expected repo error")
	}
}

func TestOverlaySelector_LowestLatency_CountryExclusion(t *testing.T) {
	de := healthyProviderWithLatency(t, "DE", 5)
	repo := &fakeSelProviderRepo{healthy: []*entities.OverlayProvider{de}}
	sel := newSelector(repo)
	policy := &entities.RoutingPolicy{SelectionStrategy: value_objects.LowestLatency, ExcludeCountries: []string{"DE"}}
	if _, err := sel.LowestLatency(context.Background(), 1, policy); err == nil {
		t.Fatal("expected error after country exclusion empties pool")
	}
}

func TestOverlaySelector_LowestLatency_MaxLatencyThreshold(t *testing.T) {
	slow := healthyProviderWithLatency(t, "DE", 500)
	repo := &fakeSelProviderRepo{healthy: []*entities.OverlayProvider{slow}}
	sel := newSelector(repo)
	policy := &entities.RoutingPolicy{SelectionStrategy: value_objects.LowestLatency, MaxAcceptableLatencyMs: 100}
	if _, err := sel.LowestLatency(context.Background(), 1, policy); err == nil {
		t.Fatal("expected error when all providers exceed latency threshold")
	}
}

func TestOverlaySelector_CountryPreference(t *testing.T) {
	de := healthyProviderWithLatency(t, "DE", 50)
	fr := healthyProviderWithLatency(t, "FR", 10)
	repo := &fakeSelProviderRepo{healthy: []*entities.OverlayProvider{de, fr}}
	sel := newSelector(repo)

	// prefers FR even though DE listed first
	policy := &entities.RoutingPolicy{SelectionStrategy: value_objects.CountryPreference, PreferredCountries: []string{"FR"}}
	got, err := sel.CountryPreference(context.Background(), 1, policy)
	if err != nil {
		t.Fatalf("CountryPreference: %v", err)
	}
	if got.ID != fr.ID {
		t.Error("expected FR provider")
	}

	// no match -> falls back to lowest latency (FR=10)
	policy2 := &entities.RoutingPolicy{SelectionStrategy: value_objects.CountryPreference, PreferredCountries: []string{"US"}}
	got2, err := sel.CountryPreference(context.Background(), 1, policy2)
	if err != nil {
		t.Fatalf("CountryPreference fallback: %v", err)
	}
	if got2.ID != fr.ID {
		t.Error("expected fallback to lowest latency")
	}

	// dispatch
	if _, err := sel.SelectProvider(context.Background(), 1, policy); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
}

func TestOverlaySelector_CountryPreference_NoHealthy(t *testing.T) {
	sel := newSelector(&fakeSelProviderRepo{healthyErr: errSvcBoom})
	policy := &entities.RoutingPolicy{SelectionStrategy: value_objects.CountryPreference}
	if _, err := sel.CountryPreference(context.Background(), 1, policy); err == nil {
		t.Fatal("expected repo error")
	}
}

func TestOverlaySelector_RoundRobin(t *testing.T) {
	a := healthyProviderWithLatency(t, "DE", 10)
	b := healthyProviderWithLatency(t, "FR", 20)
	repo := &fakeSelProviderRepo{healthy: []*entities.OverlayProvider{a, b}, active: a}
	sel := newSelector(repo)

	got, err := sel.RoundRobin(context.Background(), 1)
	if err != nil {
		t.Fatalf("RoundRobin: %v", err)
	}
	// next after active should not be active
	if got.ID == a.ID {
		t.Error("expected rotation to next provider")
	}

	// no active -> first
	repo2 := &fakeSelProviderRepo{healthy: []*entities.OverlayProvider{a, b}, active: nil}
	got2, err := newSelector(repo2).RoundRobin(context.Background(), 1)
	if err != nil || got2 == nil {
		t.Fatalf("RoundRobin no active: %v", err)
	}

	// dispatch
	if _, err := sel.SelectProvider(context.Background(), 1, &entities.RoutingPolicy{SelectionStrategy: value_objects.RoundRobin}); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
}

func TestOverlaySelector_RoundRobin_NoHealthy(t *testing.T) {
	sel := newSelector(&fakeSelProviderRepo{healthyErr: errSvcBoom})
	if _, err := sel.RoundRobin(context.Background(), 1); err == nil {
		t.Fatal("expected repo error")
	}
}

func TestOverlaySelector_Random(t *testing.T) {
	a := healthyProviderWithLatency(t, "DE", 10)
	repo := &fakeSelProviderRepo{healthy: []*entities.OverlayProvider{a}}
	sel := newSelector(repo)
	got, err := sel.Random(context.Background(), 1)
	if err != nil || got.ID != a.ID {
		t.Fatalf("Random: got %v err %v", got, err)
	}

	// dispatch
	if _, err := sel.SelectProvider(context.Background(), 1, &entities.RoutingPolicy{SelectionStrategy: value_objects.Random}); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
}

func TestOverlaySelector_Random_NoHealthy(t *testing.T) {
	sel := newSelector(&fakeSelProviderRepo{healthy: nil})
	if _, err := sel.Random(context.Background(), 1); err == nil {
		t.Fatal("expected no-healthy error")
	}
}
