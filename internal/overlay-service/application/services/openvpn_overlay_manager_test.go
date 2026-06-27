package services

import (
	"context"
	"errors"
	"testing"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

var errMgrBoom = errors.New("mgr boom")

// ---------------------------------------------------------------------------
// Fake: repositories.OpenVPNOverlayProviderRepository
// ---------------------------------------------------------------------------

type fakeOVProviderRepo struct {
	createErr  error
	createCall int

	getByID    map[int]*entities.OpenVPNOverlayProvider
	getByIDErr error

	byAgentAndName    *entities.OpenVPNOverlayProvider
	byAgentAndNameErr error

	byAgent    []*entities.OpenVPNOverlayProvider
	byAgentErr error

	enabled    []*entities.OpenVPNOverlayProvider
	enabledErr error

	updateErr     error
	deleteErr     error
	deleteCall    int
	setEnabledErr error
}

func (f *fakeOVProviderRepo) Create(ctx context.Context, p *entities.OpenVPNOverlayProvider) error {
	f.createCall++
	return f.createErr
}

func (f *fakeOVProviderRepo) GetByID(ctx context.Context, id int) (*entities.OpenVPNOverlayProvider, error) {
	if f.getByIDErr != nil {
		return nil, f.getByIDErr
	}
	if p, ok := f.getByID[id]; ok {
		return p, nil
	}
	return nil, errors.New("provider not found")
}

func (f *fakeOVProviderRepo) GetByAgentID(ctx context.Context, agentID string) ([]*entities.OpenVPNOverlayProvider, error) {
	return f.byAgent, f.byAgentErr
}

func (f *fakeOVProviderRepo) GetByAgentAndName(ctx context.Context, agentID, name string) (*entities.OpenVPNOverlayProvider, error) {
	return f.byAgentAndName, f.byAgentAndNameErr
}

func (f *fakeOVProviderRepo) GetEnabled(ctx context.Context, agentID string) ([]*entities.OpenVPNOverlayProvider, error) {
	return f.enabled, f.enabledErr
}

func (f *fakeOVProviderRepo) GetByType(ctx context.Context, agentID string, providerType value_objects.OpenVPNProviderType) ([]*entities.OpenVPNOverlayProvider, error) {
	return nil, nil
}

func (f *fakeOVProviderRepo) Update(ctx context.Context, p *entities.OpenVPNOverlayProvider) error {
	return f.updateErr
}

func (f *fakeOVProviderRepo) Delete(ctx context.Context, id int) error {
	f.deleteCall++
	return f.deleteErr
}

func (f *fakeOVProviderRepo) CountByAgent(ctx context.Context, agentID string) (int, error) {
	return 0, nil
}

func (f *fakeOVProviderRepo) ListAll(ctx context.Context) ([]*entities.OpenVPNOverlayProvider, error) {
	return nil, nil
}

func (f *fakeOVProviderRepo) SetEnabled(ctx context.Context, id int, enabled bool) error {
	return f.setEnabledErr
}

// ---------------------------------------------------------------------------
// Fake: repositories.OpenVPNOverlayExitRepository
// ---------------------------------------------------------------------------

type fakeOVExitRepo struct {
	createErr  error
	createCall int

	getByID    map[int]*entities.OpenVPNOverlayExit
	getByIDErr error

	byProviderAndName    *entities.OpenVPNOverlayExit
	byProviderAndNameErr error

	byProvider    []*entities.OpenVPNOverlayExit
	byProviderErr error

	healthy    []*entities.OpenVPNOverlayExit
	healthyErr error

	active    []*entities.OpenVPNOverlayExit
	activeErr error

	countActive    int
	countActiveErr error

	countByProvider    int
	countByProviderErr error

	deleteErr  error
	deleteCall int
}

func (f *fakeOVExitRepo) Create(ctx context.Context, e *entities.OpenVPNOverlayExit) error {
	f.createCall++
	return f.createErr
}

func (f *fakeOVExitRepo) GetByID(ctx context.Context, id int) (*entities.OpenVPNOverlayExit, error) {
	if f.getByIDErr != nil {
		return nil, f.getByIDErr
	}
	if e, ok := f.getByID[id]; ok {
		return e, nil
	}
	return nil, errors.New("exit not found")
}

func (f *fakeOVExitRepo) GetByProviderID(ctx context.Context, providerID int) ([]*entities.OpenVPNOverlayExit, error) {
	return f.byProvider, f.byProviderErr
}

func (f *fakeOVExitRepo) GetByProviderAndName(ctx context.Context, providerID int, exitName string) (*entities.OpenVPNOverlayExit, error) {
	return f.byProviderAndName, f.byProviderAndNameErr
}

func (f *fakeOVExitRepo) GetActive(ctx context.Context, providerID int) ([]*entities.OpenVPNOverlayExit, error) {
	return f.active, f.activeErr
}

func (f *fakeOVExitRepo) GetHealthy(ctx context.Context, providerID int) ([]*entities.OpenVPNOverlayExit, error) {
	return f.healthy, f.healthyErr
}

func (f *fakeOVExitRepo) GetByCountry(ctx context.Context, providerID int, countryCode string) ([]*entities.OpenVPNOverlayExit, error) {
	return nil, nil
}

func (f *fakeOVExitRepo) GetByAgentID(ctx context.Context, agentID string) ([]*entities.OpenVPNOverlayExit, error) {
	return f.byProvider, f.byProviderErr
}

func (f *fakeOVExitRepo) GetAutostart(ctx context.Context, agentID string) ([]*entities.OpenVPNOverlayExit, error) {
	return f.byProvider, f.byProviderErr
}

func (f *fakeOVExitRepo) GetByNamespace(ctx context.Context, namespace string) (*entities.OpenVPNOverlayExit, error) {
	return f.byProviderAndName, f.byProviderAndNameErr
}

func (f *fakeOVExitRepo) Update(ctx context.Context, e *entities.OpenVPNOverlayExit) error {
	return f.createErr
}

func (f *fakeOVExitRepo) UpdateHealth(ctx context.Context, id, latencyMs int, status value_objects.HealthStatus) error {
	return nil
}

func (f *fakeOVExitRepo) UpdateTrafficStats(ctx context.Context, id int, bytesRx, bytesTx int64) error {
	return nil
}

func (f *fakeOVExitRepo) SetActive(ctx context.Context, id int, active bool) error { return nil }

func (f *fakeOVExitRepo) SetNamespace(ctx context.Context, id int, namespace, vethHost, vethNs, vethSubnet string) error {
	return nil
}

func (f *fakeOVExitRepo) ClearNamespace(ctx context.Context, id int) error { return nil }
func (f *fakeOVExitRepo) SetTunnelIP(ctx context.Context, id int, ip string) error {
	return nil
}

func (f *fakeOVExitRepo) Delete(ctx context.Context, id int) error {
	f.deleteCall++
	return f.deleteErr
}

func (f *fakeOVExitRepo) CountByProvider(ctx context.Context, providerID int) (int, error) {
	return f.countByProvider, f.countByProviderErr
}

func (f *fakeOVExitRepo) CountActiveByProvider(ctx context.Context, providerID int) (int, error) {
	return f.countActive, f.countActiveErr
}

func (f *fakeOVExitRepo) GetLowestLatency(ctx context.Context, providerID int) (*entities.OpenVPNOverlayExit, error) {
	return nil, nil
}

func (f *fakeOVExitRepo) GetByRegion(ctx context.Context, providerID int, regionCode string) ([]*entities.OpenVPNOverlayExit, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func newProvider(t *testing.T, id int) *entities.OpenVPNOverlayProvider {
	t.Helper()
	return &entities.OpenVPNOverlayProvider{ID: id, AgentID: "agent-1", Name: "prov"}
}

func newExit(t *testing.T, id, providerID int) *entities.OpenVPNOverlayExit {
	t.Helper()
	e, err := entities.NewOpenVPNOverlayExit(providerID, "exit-1", "vpn.example.com", 1194, "udp")
	if err != nil {
		t.Fatalf("build exit: %v", err)
	}
	e.ID = id
	return e
}

func healthyExit(t *testing.T, id, providerID int, cc string, latency int) *entities.OpenVPNOverlayExit {
	t.Helper()
	e := newExit(t, id, providerID)
	e.IsActive = true
	e.HealthStatus = value_objects.Healthy
	c := cc
	e.CountryCode = &c
	l := latency
	e.LatencyMs = &l
	return e
}

// ---------------------------------------------------------------------------
// Provider operations
// ---------------------------------------------------------------------------

func TestManager_CreateProvider(t *testing.T) {
	// happy: name does not already exist
	pr := &fakeOVProviderRepo{byAgentAndNameErr: errors.New("not found")}
	m := NewOpenVPNOverlayManager(pr, &fakeOVExitRepo{})
	if err := m.CreateProvider(context.Background(), newProvider(t, 1)); err != nil {
		t.Fatalf("CreateProvider: %v", err)
	}
	if pr.createCall != 1 {
		t.Errorf("Create not called")
	}

	// duplicate name
	pr2 := &fakeOVProviderRepo{byAgentAndName: newProvider(t, 2)}
	m2 := NewOpenVPNOverlayManager(pr2, &fakeOVExitRepo{})
	if err := m2.CreateProvider(context.Background(), newProvider(t, 1)); err == nil {
		t.Fatal("expected duplicate-name error")
	}
}

func TestManager_GetProvider_And_Lists(t *testing.T) {
	p := newProvider(t, 7)
	pr := &fakeOVProviderRepo{
		getByID: map[int]*entities.OpenVPNOverlayProvider{7: p},
		byAgent: []*entities.OpenVPNOverlayProvider{p},
		enabled: []*entities.OpenVPNOverlayProvider{p},
	}
	m := NewOpenVPNOverlayManager(pr, &fakeOVExitRepo{})

	if got, err := m.GetProvider(context.Background(), 7); err != nil || got.ID != 7 {
		t.Fatalf("GetProvider: %v %v", got, err)
	}
	if got, err := m.GetProvidersByAgent(context.Background(), "agent-1"); err != nil || len(got) != 1 {
		t.Fatalf("GetProvidersByAgent: %v %v", got, err)
	}
	if got, err := m.GetEnabledProviders(context.Background(), "agent-1"); err != nil || len(got) != 1 {
		t.Fatalf("GetEnabledProviders: %v %v", got, err)
	}
	if err := m.UpdateProvider(context.Background(), p); err != nil {
		t.Fatalf("UpdateProvider: %v", err)
	}
	if err := m.SetProviderEnabled(context.Background(), 7, true); err != nil {
		t.Fatalf("SetProviderEnabled: %v", err)
	}
}

func TestManager_DeleteProvider(t *testing.T) {
	// happy: no active exits
	pr := &fakeOVProviderRepo{}
	ex := &fakeOVExitRepo{countActive: 0}
	m := NewOpenVPNOverlayManager(pr, ex)
	if err := m.DeleteProvider(context.Background(), 1); err != nil {
		t.Fatalf("DeleteProvider: %v", err)
	}
	if pr.deleteCall != 1 {
		t.Error("Delete not called")
	}

	// blocked: active exits exist
	m2 := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, &fakeOVExitRepo{countActive: 3})
	if err := m2.DeleteProvider(context.Background(), 1); err == nil {
		t.Fatal("expected active-exits block")
	}

	// count error
	m3 := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, &fakeOVExitRepo{countActiveErr: errMgrBoom})
	if err := m3.DeleteProvider(context.Background(), 1); err == nil {
		t.Fatal("expected count error")
	}
}

// ---------------------------------------------------------------------------
// Exit operations
// ---------------------------------------------------------------------------

func TestManager_CreateExit(t *testing.T) {
	p := newProvider(t, 1)
	// happy: provider exists, name free
	pr := &fakeOVProviderRepo{getByID: map[int]*entities.OpenVPNOverlayProvider{1: p}}
	ex := &fakeOVExitRepo{byProviderAndNameErr: errors.New("not found")}
	m := NewOpenVPNOverlayManager(pr, ex)
	if err := m.CreateExit(context.Background(), newExit(t, 0, 1)); err != nil {
		t.Fatalf("CreateExit: %v", err)
	}
	if ex.createCall != 1 {
		t.Error("Create not called")
	}

	// provider missing
	m2 := NewOpenVPNOverlayManager(&fakeOVProviderRepo{getByIDErr: errors.New("nope")}, &fakeOVExitRepo{})
	if err := m2.CreateExit(context.Background(), newExit(t, 0, 1)); err == nil {
		t.Fatal("expected provider-not-found error")
	}

	// duplicate exit name
	pr3 := &fakeOVProviderRepo{getByID: map[int]*entities.OpenVPNOverlayProvider{1: p}}
	ex3 := &fakeOVExitRepo{byProviderAndName: newExit(t, 9, 1)}
	m3 := NewOpenVPNOverlayManager(pr3, ex3)
	if err := m3.CreateExit(context.Background(), newExit(t, 0, 1)); err == nil {
		t.Fatal("expected duplicate exit-name error")
	}
}

func TestManager_ExitGetters(t *testing.T) {
	e := newExit(t, 3, 1)
	ex := &fakeOVExitRepo{
		getByID:           map[int]*entities.OpenVPNOverlayExit{3: e},
		byProvider:        []*entities.OpenVPNOverlayExit{e},
		active:            []*entities.OpenVPNOverlayExit{e},
		healthy:           []*entities.OpenVPNOverlayExit{e},
		byProviderAndName: e,
	}
	m := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, ex)
	ctx := context.Background()

	if got, err := m.GetExit(ctx, 3); err != nil || got.ID != 3 {
		t.Fatalf("GetExit: %v %v", got, err)
	}
	if got, err := m.GetExitsByProvider(ctx, 1); err != nil || len(got) != 1 {
		t.Fatalf("GetExitsByProvider: %v", err)
	}
	if got, err := m.GetExitsByAgent(ctx, "a"); err != nil || len(got) != 1 {
		t.Fatalf("GetExitsByAgent: %v", err)
	}
	if got, err := m.GetActiveExits(ctx, 1); err != nil || len(got) != 1 {
		t.Fatalf("GetActiveExits: %v", err)
	}
	if got, err := m.GetHealthyExits(ctx, 1); err != nil || len(got) != 1 {
		t.Fatalf("GetHealthyExits: %v", err)
	}
	if got, err := m.GetAutostartExits(ctx, "a"); err != nil || len(got) != 1 {
		t.Fatalf("GetAutostartExits: %v", err)
	}
	if got, err := m.GetExitByNamespace(ctx, "ns"); err != nil || got == nil {
		t.Fatalf("GetExitByNamespace: %v", err)
	}
}

func TestManager_ExitMutators(t *testing.T) {
	e := newExit(t, 3, 1)
	ex := &fakeOVExitRepo{getByID: map[int]*entities.OpenVPNOverlayExit{3: e}}
	m := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, ex)
	ctx := context.Background()

	if err := m.UpdateExit(ctx, e); err != nil {
		t.Fatalf("UpdateExit: %v", err)
	}
	if err := m.SetExitActive(ctx, 3, true); err != nil {
		t.Fatalf("SetExitActive: %v", err)
	}
	if err := m.UpdateExitHealth(ctx, 3, 12, value_objects.Healthy); err != nil {
		t.Fatalf("UpdateExitHealth: %v", err)
	}
	if err := m.UpdateExitTrafficStats(ctx, 3, 100, 200); err != nil {
		t.Fatalf("UpdateExitTrafficStats: %v", err)
	}
	if err := m.SetExitNamespace(ctx, 3, "ns", "v0", "v1", "10.0.0.0/30"); err != nil {
		t.Fatalf("SetExitNamespace: %v", err)
	}
	if err := m.ClearExitNamespace(ctx, 3); err != nil {
		t.Fatalf("ClearExitNamespace: %v", err)
	}
	if err := m.SetExitTunnelIP(ctx, 3, "10.0.0.2"); err != nil {
		t.Fatalf("SetExitTunnelIP: %v", err)
	}
}

func TestManager_DeleteExit(t *testing.T) {
	// happy: inactive exit
	inactive := newExit(t, 3, 1)
	inactive.IsActive = false
	ex := &fakeOVExitRepo{getByID: map[int]*entities.OpenVPNOverlayExit{3: inactive}}
	m := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, ex)
	if err := m.DeleteExit(context.Background(), 3); err != nil {
		t.Fatalf("DeleteExit: %v", err)
	}
	if ex.deleteCall != 1 {
		t.Error("Delete not called")
	}

	// blocked: active exit
	active := newExit(t, 4, 1)
	active.IsActive = true
	ex2 := &fakeOVExitRepo{getByID: map[int]*entities.OpenVPNOverlayExit{4: active}}
	m2 := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, ex2)
	if err := m2.DeleteExit(context.Background(), 4); err == nil {
		t.Fatal("expected active-exit block")
	}

	// get error
	m3 := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, &fakeOVExitRepo{getByIDErr: errMgrBoom})
	if err := m3.DeleteExit(context.Background(), 99); err == nil {
		t.Fatal("expected get error")
	}
}

// ---------------------------------------------------------------------------
// Exit selection
// ---------------------------------------------------------------------------

func TestManager_SelectBestExit_Manual(t *testing.T) {
	// operational exit
	e := healthyExit(t, 3, 1, "DE", 10)
	ex := &fakeOVExitRepo{getByID: map[int]*entities.OpenVPNOverlayExit{3: e}}
	m := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, ex)
	id := 3
	got, err := m.SelectBestExit(context.Background(), SelectExitInput{Strategy: value_objects.Manual, FallbackExitID: &id})
	if err != nil || got.ID != 3 {
		t.Fatalf("manual select: %v %v", got, err)
	}

	// nil fallback
	if _, err := m.SelectBestExit(context.Background(), SelectExitInput{Strategy: value_objects.Manual}); err == nil {
		t.Fatal("expected nil-id error")
	}

	// not operational
	bad := newExit(t, 5, 1) // inactive + unknown health
	ex2 := &fakeOVExitRepo{getByID: map[int]*entities.OpenVPNOverlayExit{5: bad}}
	m2 := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, ex2)
	bid := 5
	if _, err := m2.SelectBestExit(context.Background(), SelectExitInput{Strategy: value_objects.Manual, FallbackExitID: &bid}); err == nil {
		t.Fatal("expected non-operational error")
	}
}

func TestManager_SelectBestExit_Unknown(t *testing.T) {
	m := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, &fakeOVExitRepo{})
	if _, err := m.SelectBestExit(context.Background(), SelectExitInput{Strategy: value_objects.SelectionStrategy("bogus")}); err == nil {
		t.Fatal("expected unknown strategy error")
	}
}

func TestManager_SelectBestExit_LowestLatency(t *testing.T) {
	low := healthyExit(t, 1, 1, "DE", 5)
	high := healthyExit(t, 2, 1, "FR", 90)
	ex := &fakeOVExitRepo{healthy: []*entities.OpenVPNOverlayExit{high, low}}
	m := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, ex)
	got, err := m.SelectBestExit(context.Background(), SelectExitInput{ProviderID: 1, Strategy: value_objects.LowestLatency})
	if err != nil || got.ID != 1 {
		t.Fatalf("lowest latency: %v %v", got, err)
	}

	// no healthy
	m2 := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, &fakeOVExitRepo{healthy: nil})
	if _, err := m2.SelectBestExit(context.Background(), SelectExitInput{ProviderID: 1, Strategy: value_objects.LowestLatency}); err == nil {
		t.Fatal("expected no-healthy error")
	}

	// exclusion empties
	m3 := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, &fakeOVExitRepo{healthy: []*entities.OpenVPNOverlayExit{low}})
	if _, err := m3.SelectBestExit(context.Background(), SelectExitInput{ProviderID: 1, Strategy: value_objects.LowestLatency, ExcludeCountries: []string{"DE"}}); err == nil {
		t.Fatal("expected exclusion error")
	}

	// latency threshold empties
	m4 := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, &fakeOVExitRepo{healthy: []*entities.OpenVPNOverlayExit{high}})
	if _, err := m4.SelectBestExit(context.Background(), SelectExitInput{ProviderID: 1, Strategy: value_objects.LowestLatency, MaxLatencyMs: 10}); err == nil {
		t.Fatal("expected latency-threshold error")
	}
}

func TestManager_SelectBestExit_Country(t *testing.T) {
	de := healthyExit(t, 1, 1, "DE", 50)
	fr := healthyExit(t, 2, 1, "FR", 10)
	ex := &fakeOVExitRepo{healthy: []*entities.OpenVPNOverlayExit{de, fr}}
	m := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, ex)

	got, err := m.SelectBestExit(context.Background(), SelectExitInput{ProviderID: 1, Strategy: value_objects.CountryPreference, PreferredCountries: []string{"FR"}})
	if err != nil || got.ID != 2 {
		t.Fatalf("country pref: %v %v", got, err)
	}

	// no match -> fallback lowest latency (FR)
	got2, err := m.SelectBestExit(context.Background(), SelectExitInput{ProviderID: 1, Strategy: value_objects.CountryPreference, PreferredCountries: []string{"US"}})
	if err != nil || got2.ID != 2 {
		t.Fatalf("country fallback: %v %v", got2, err)
	}
}

func TestManager_SelectBestExit_RoundRobin(t *testing.T) {
	a := healthyExit(t, 1, 1, "DE", 10)
	b := healthyExit(t, 2, 1, "FR", 20)
	ex := &fakeOVExitRepo{healthy: []*entities.OpenVPNOverlayExit{a, b}, active: []*entities.OpenVPNOverlayExit{a}}
	m := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, ex)
	got, err := m.SelectBestExit(context.Background(), SelectExitInput{ProviderID: 1, Strategy: value_objects.RoundRobin})
	if err != nil {
		t.Fatalf("round robin: %v", err)
	}
	if got.ID == a.ID {
		t.Error("expected next exit after active")
	}

	// no active -> first
	ex2 := &fakeOVExitRepo{healthy: []*entities.OpenVPNOverlayExit{a, b}, active: nil}
	m2 := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, ex2)
	if _, err := m2.SelectBestExit(context.Background(), SelectExitInput{ProviderID: 1, Strategy: value_objects.RoundRobin}); err != nil {
		t.Fatalf("round robin no active: %v", err)
	}
}

func TestManager_SelectBestExit_Random(t *testing.T) {
	a := healthyExit(t, 1, 1, "DE", 10)
	ex := &fakeOVExitRepo{healthy: []*entities.OpenVPNOverlayExit{a}}
	m := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, ex)
	got, err := m.SelectBestExit(context.Background(), SelectExitInput{ProviderID: 1, Strategy: value_objects.Random})
	if err != nil || got.ID != 1 {
		t.Fatalf("random: %v %v", got, err)
	}

	// no healthy
	m2 := NewOpenVPNOverlayManager(&fakeOVProviderRepo{}, &fakeOVExitRepo{healthy: nil})
	if _, err := m2.SelectBestExit(context.Background(), SelectExitInput{ProviderID: 1, Strategy: value_objects.Random}); err == nil {
		t.Fatal("expected no-healthy error")
	}
}

// ---------------------------------------------------------------------------
// Summary + hash
// ---------------------------------------------------------------------------

func TestManager_GetProviderSummary(t *testing.T) {
	p := newProvider(t, 1)
	de := healthyExit(t, 1, 1, "DE", 10)
	noCC := newExit(t, 2, 1) // no country code -> "unknown"
	pr := &fakeOVProviderRepo{getByID: map[int]*entities.OpenVPNOverlayProvider{1: p}}
	ex := &fakeOVExitRepo{
		countByProvider: 2,
		countActive:     1,
		healthy:         []*entities.OpenVPNOverlayExit{de},
		byProvider:      []*entities.OpenVPNOverlayExit{de, noCC},
	}
	m := NewOpenVPNOverlayManager(pr, ex)
	sum, err := m.GetProviderSummary(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetProviderSummary: %v", err)
	}
	if sum.TotalExits != 2 || sum.ActiveExits != 1 || sum.HealthyExits != 1 {
		t.Errorf("summary counts wrong: %+v", sum)
	}
	if sum.CountryCounts["DE"] != 1 || sum.CountryCounts["unknown"] != 1 {
		t.Errorf("country counts wrong: %+v", sum.CountryCounts)
	}

	// provider lookup error
	m2 := NewOpenVPNOverlayManager(&fakeOVProviderRepo{getByIDErr: errMgrBoom}, &fakeOVExitRepo{})
	if _, err := m2.GetProviderSummary(context.Background(), 1); err == nil {
		t.Fatal("expected provider error")
	}
}

func TestCalculateConfigHash(t *testing.T) {
	h1 := CalculateConfigHash("hello")
	h2 := CalculateConfigHash("hello")
	h3 := CalculateConfigHash("world")
	if h1 != h2 {
		t.Error("hash not deterministic")
	}
	if h1 == h3 {
		t.Error("different inputs produced same hash")
	}
	if len(h1) != 64 {
		t.Errorf("expected 64-char hex sha256, got %d", len(h1))
	}
}
