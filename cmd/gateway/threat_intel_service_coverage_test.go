package main

// Additional coverage tests for threat_intel_service.go (monolith grind WS5).
//
// These exercise PURE logic + early-return branches + sqlmock DB reads only.
// No network calls (queryAbuseIPDB/queryGreyNoise/queryOTX hit external APIs
// and are deliberately NOT invoked) and no exec/shell-outs.
//
// Functions targeted (previously 0% or partial):
//   Lookup                 -- input validation + "no services" early returns
//   lookupFromServices     -- result-shape with zero services enabled
//   GetSettings            -- nil-default + populated
//   GetStatus              -- status assembly (pure)
//   getServiceStatus       -- per-service mapping (pure)
//   UpdateSettings         -- nil-DB / no-updates / sqlmock UPDATE
//   persistCacheEntry      -- nil-DB early return
//   loadSettings           -- sqlmock row + ErrNoRows defaults
//   loadRateLimits         -- sqlmock rows
//   LoadCacheFromDatabase  -- sqlmock rows
//   BulkLookup             -- empty input + "no services" early returns

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// tiCovService builds a bare ThreatIntelService with the maps the early-return
// branches read, a fixed cacheTTL, and an injectable getDB callback.
func tiCovService(db *sql.DB) *ThreatIntelService {
	return &ThreatIntelService{
		cache:      map[string]*ThreatIntelResult{},
		cacheTTL:   24 * time.Hour,
		rateLimits: map[string]*ThreatIntelRateLimit{},
		getDB:      func() *sql.DB { return db },
	}
}

// ============================================================================
// Lookup -- validation + early returns (no network)
// ============================================================================

func TestTiCovLookup_InvalidIPRejected(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	res, err := s.Lookup(context.Background(), "not-an-ip")
	if err == nil {
		t.Fatal("invalid IP must error")
	}
	if res != nil {
		t.Errorf("result must be nil on invalid IP, got %+v", res)
	}
}

func TestTiCovLookup_PrivateIPRejected(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	if _, err := s.Lookup(context.Background(), "10.0.0.1"); err == nil {
		t.Error("private IP must be rejected")
	}
}

// CONTRACT PIN: a public IP with NO services configured returns the
// "no threat intelligence services configured" error -- this is the
// branch that prevents any network call when nothing is enabled.
func TestTiCovLookup_NoServicesConfiguredErrors(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	s.settings = &ThreatIntelSettings{} // all disabled
	if _, err := s.Lookup(context.Background(), "8.8.8.8"); err == nil {
		t.Error("public IP with no services must error")
	}
}

// CONTRACT PIN: a fresh, unexpired cache hit short-circuits before any
// settings check or network call.
func TestTiCovLookup_CacheHitShortCircuits(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	cached := &ThreatIntelResult{IP: "8.8.8.8", RiskScore: 42, ExpiresAt: time.Now().Add(time.Hour)}
	s.cache["8.8.8.8"] = cached
	got, err := s.Lookup(context.Background(), "8.8.8.8")
	if err != nil {
		t.Fatalf("cache hit must not error: %v", err)
	}
	if got != cached {
		t.Errorf("must return cached pointer, got %+v", got)
	}
}

// ============================================================================
// lookupFromServices -- zero services enabled (no goroutines / no network)
// ============================================================================

// With settings present but every service disabled, lookupFromServices
// spawns no goroutines and returns an empty result carrying only IP +
// cache timestamps.
func TestTiCovLookupFromServices_NoneEnabled(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	s.settings = &ThreatIntelSettings{}
	res := s.lookupFromServices(context.Background(), "8.8.8.8")
	if res == nil {
		t.Fatal("result must not be nil")
	}
	if res.IP != "8.8.8.8" {
		t.Errorf("IP: got %q want 8.8.8.8", res.IP)
	}
	if res.AbuseIPDBQueried || res.GreyNoiseQueried || res.OTXQueried {
		t.Error("no service should be marked queried when all disabled")
	}
	if !res.ExpiresAt.After(res.CachedAt) {
		t.Error("ExpiresAt must be after CachedAt (cacheTTL applied)")
	}
}

// ============================================================================
// GetSettings
// ============================================================================

// CONTRACT PIN: nil settings returns a default with DefaultCacheTTLHours.
func TestTiCovGetSettings_NilReturnsDefault(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	got := s.GetSettings()
	if got == nil {
		t.Fatal("must not be nil")
	}
	if got.CacheTTLHours != DefaultCacheTTLHours {
		t.Errorf("CacheTTLHours: got %d want %d", got.CacheTTLHours, DefaultCacheTTLHours)
	}
}

func TestTiCovGetSettings_ReturnsConfigured(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	s.settings = &ThreatIntelSettings{CacheTTLHours: 12, AbuseIPDBEnabled: true}
	got := s.GetSettings()
	if got.CacheTTLHours != 12 || !got.AbuseIPDBEnabled {
		t.Errorf("settings not returned verbatim: %+v", got)
	}
}

// ============================================================================
// getServiceStatus -- pure mapping
// ============================================================================

// CONTRACT PIN: enabled+configured flags come from settings, and with
// no rate-limit entry the Remaining defaults to the supplied limit.
func TestTiCovGetServiceStatus_EnabledConfiguredDefaults(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	settings := &ThreatIntelSettings{AbuseIPDBEnabled: true, AbuseIPDBApiKey: "k"}
	st := s.getServiceStatus("abuseipdb", settings, AbuseIPDBDailyLimit)
	if !st.Enabled || !st.Configured {
		t.Errorf("enabled/configured flags wrong: %+v", st)
	}
	if st.DailyLimit != AbuseIPDBDailyLimit {
		t.Errorf("DailyLimit: got %d want %d", st.DailyLimit, AbuseIPDBDailyLimit)
	}
	if st.Remaining != AbuseIPDBDailyLimit {
		t.Errorf("Remaining without rate-limit entry must default to limit, got %d", st.Remaining)
	}
}

// CONTRACT PIN: with a rate-limit entry, Remaining = DailyLimit - RequestsToday
// and never goes negative.
func TestTiCovGetServiceStatus_RateLimitRemainingClamped(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	s.rateLimits["greynoise"] = &ThreatIntelRateLimit{
		ServiceName:   "greynoise",
		DailyLimit:    50,
		RequestsToday: 80, // over limit
		ResetAt:       time.Now().Add(time.Hour),
	}
	settings := &ThreatIntelSettings{GreyNoiseEnabled: true, GreyNoiseApiKey: "k"}
	st := s.getServiceStatus("greynoise", settings, GreyNoiseDailyLimit)
	if st.RequestsToday != 80 {
		t.Errorf("RequestsToday: got %d want 80", st.RequestsToday)
	}
	if st.Remaining != 0 {
		t.Errorf("Remaining must clamp to 0 when over limit, got %d", st.Remaining)
	}
}

// ============================================================================
// GetStatus -- assembly
// ============================================================================

func TestTiCovGetStatus_NilSettingsDefaults(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	st := s.GetStatus()
	if st == nil {
		t.Fatal("status must not be nil")
	}
	if st.CacheTTLHours != DefaultCacheTTLHours {
		t.Errorf("CacheTTLHours: got %d want %d", st.CacheTTLHours, DefaultCacheTTLHours)
	}
	if st.IsConfigured {
		t.Error("nil settings must not be configured")
	}
	if len(st.EnabledServices) != 0 {
		t.Errorf("EnabledServices must be empty, got %v", st.EnabledServices)
	}
}

// CONTRACT PIN: enabled_services only lists services that are BOTH
// enabled AND have a key; CacheSize reflects the in-memory map.
func TestTiCovGetStatus_EnabledServicesAndCacheSize(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	s.settings = &ThreatIntelSettings{
		AbuseIPDBEnabled: true, AbuseIPDBApiKey: "k",
		GreyNoiseEnabled: true, GreyNoiseApiKey: "", // enabled but no key -> excluded
		OTXEnabled: true, OTXApiKey: "k",
		CacheTTLHours: 6,
	}
	s.cache["1.2.3.4"] = &ThreatIntelResult{IP: "1.2.3.4"}
	st := s.GetStatus()
	if !st.IsConfigured {
		t.Error("must be configured")
	}
	if st.CacheTTLHours != 6 {
		t.Errorf("CacheTTLHours: got %d want 6", st.CacheTTLHours)
	}
	if st.CacheSize != 1 {
		t.Errorf("CacheSize: got %d want 1", st.CacheSize)
	}
	found := map[string]bool{}
	for _, svc := range st.EnabledServices {
		found[svc] = true
	}
	if !found["abuseipdb"] || !found["otx"] {
		t.Errorf("abuseipdb+otx must be listed, got %v", st.EnabledServices)
	}
	if found["greynoise"] {
		t.Error("greynoise has no key -> must NOT be listed")
	}
}

// ============================================================================
// UpdateSettings -- nil-DB / no-updates / sqlmock UPDATE
// ============================================================================

// CONTRACT PIN: nil DB returns "database not available".
func TestTiCovUpdateSettings_NilDBErrors(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	err := s.UpdateSettings(context.Background(), &ThreatIntelSettingsRequest{})
	if err == nil {
		t.Error("nil DB must error")
	}
}

// CONTRACT PIN: a request with no fields set performs no UPDATE and
// returns nil (early no-op). Uses a mock DB with NO expectations so an
// unexpected query would fail.
func TestTiCovUpdateSettings_NoFieldsIsNoOp(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	s := tiCovService(db)
	if err := s.UpdateSettings(context.Background(), &ThreatIntelSettingsRequest{}); err != nil {
		t.Errorf("empty request must be a nil no-op, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("no query should have run: %v", err)
	}
}

func TestTiCovUpdateSettings_AppliesUpdateThenReloads(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	s := tiCovService(db)

	enabled := true
	ttl := 48

	mock.ExpectExec("UPDATE threat_intel_settings SET").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// UpdateSettings calls loadSettings() afterwards -> a SELECT. Return
	// ErrNoRows so loadSettings falls into its defaults branch.
	mock.ExpectQuery("SELECT id, abuseipdb_api_key").
		WillReturnError(sql.ErrNoRows)

	err := s.UpdateSettings(context.Background(), &ThreatIntelSettingsRequest{
		AbuseIPDBEnabled: &enabled,
		CacheTTLHours:    &ttl,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations not met: %v", err)
	}
}

// ============================================================================
// persistCacheEntry -- nil-DB early return
// ============================================================================

func TestTiCovPersistCacheEntry_NilDBNoOp(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	// Must not panic.
	s.persistCacheEntry(&ThreatIntelResult{IP: "8.8.8.8"})
}

// ============================================================================
// loadSettings -- sqlmock
// ============================================================================

func TestTiCovLoadSettings_NilDBUsesDefaults(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	s.loadSettings()
	if s.settings == nil || s.settings.CacheTTLHours != DefaultCacheTTLHours {
		t.Errorf("nil DB must yield default settings, got %+v", s.settings)
	}
}

func TestTiCovLoadSettings_NoRowsUsesDefaults(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	s := tiCovService(db)
	mock.ExpectQuery("SELECT id, abuseipdb_api_key").WillReturnError(sql.ErrNoRows)
	s.loadSettings()
	if s.settings == nil || s.settings.CacheTTLHours != DefaultCacheTTLHours {
		t.Errorf("ErrNoRows must yield defaults, got %+v", s.settings)
	}
}

func TestTiCovLoadSettings_RowPopulatesAndSetsTTL(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	s := tiCovService(db)
	now := time.Now()
	rows := sqlmock.NewRows([]string{
		"id", "abuseipdb_api_key", "abuseipdb_enabled", "greynoise_api_key",
		"greynoise_enabled", "otx_api_key", "otx_enabled", "cache_ttl_hours",
		"created_at", "updated_at",
	}).AddRow(1, "abkey", true, "gnkey", false, "otxkey", true, 12, now, now)
	mock.ExpectQuery("SELECT id, abuseipdb_api_key").WillReturnRows(rows)

	s.loadSettings()

	if s.settings == nil {
		t.Fatal("settings nil after successful load")
	}
	if s.settings.AbuseIPDBApiKey != "abkey" || !s.settings.AbuseIPDBEnabled {
		t.Errorf("AbuseIPDB fields wrong: %+v", s.settings)
	}
	if s.settings.OTXApiKey != "otxkey" || !s.settings.OTXEnabled {
		t.Errorf("OTX fields wrong: %+v", s.settings)
	}
	if s.settings.CacheTTLHours != 12 {
		t.Errorf("CacheTTLHours: got %d want 12", s.settings.CacheTTLHours)
	}
	if s.cacheTTL != 12*time.Hour {
		t.Errorf("cacheTTL must follow settings: got %v want 12h", s.cacheTTL)
	}
}

// ============================================================================
// loadRateLimits -- sqlmock
// ============================================================================

func TestTiCovLoadRateLimits_NilDBNoOp(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	s.loadRateLimits() // must not panic
	if len(s.rateLimits) != 0 {
		t.Errorf("nil DB must leave rateLimits empty, got %v", s.rateLimits)
	}
}

func TestTiCovLoadRateLimits_PopulatesMap(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	s := tiCovService(db)
	now := time.Now()
	rows := sqlmock.NewRows([]string{
		"service_name", "daily_limit", "requests_today", "last_request_at",
		"reset_at", "updated_at",
	}).AddRow("abuseipdb", 1000, 7, now, now.Add(time.Hour), now)
	mock.ExpectQuery("SELECT service_name, daily_limit").WillReturnRows(rows)

	s.loadRateLimits()

	rl, ok := s.rateLimits["abuseipdb"]
	if !ok {
		t.Fatal("abuseipdb rate limit not loaded")
	}
	if rl.DailyLimit != 1000 || rl.RequestsToday != 7 {
		t.Errorf("rate limit fields wrong: %+v", rl)
	}
}

// ============================================================================
// LoadCacheFromDatabase -- sqlmock
// ============================================================================

func TestTiCovLoadCacheFromDatabase_NilDBReturnsZero(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	if n := s.LoadCacheFromDatabase(); n != 0 {
		t.Errorf("nil DB must load 0 entries, got %d", n)
	}
}

func TestTiCovLoadCacheFromDatabase_LoadsRow(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	s := tiCovService(db)
	now := time.Now()
	rows := sqlmock.NewRows([]string{
		"ip_address", "abuseipdb_data", "greynoise_data", "otx_data",
		"risk_score", "risk_level", "threat_summary", "cached_at", "expires_at",
		"abuseipdb_queried", "greynoise_queried", "otx_queried",
	}).AddRow(
		"8.8.8.8",
		[]byte(`{"abuseConfidenceScore":90}`),
		[]byte("null"),
		[]byte("null"),
		75, "high", "summary", now, now.Add(time.Hour),
		true, false, false,
	)
	mock.ExpectQuery("FROM threat_intel_cache").WillReturnRows(rows)

	n := s.LoadCacheFromDatabase()
	if n != 1 {
		t.Fatalf("want 1 loaded entry, got %d", n)
	}
	cached, ok := s.cache["8.8.8.8"]
	if !ok {
		t.Fatal("entry not placed in cache map")
	}
	if !cached.Cached {
		t.Error("loaded entry must be flagged Cached")
	}
	if cached.AbuseIPDB == nil || cached.AbuseIPDB.AbuseConfidenceScore != 90 {
		t.Errorf("abuseipdb JSON not unmarshalled: %+v", cached.AbuseIPDB)
	}
	if cached.GreyNoise != nil {
		t.Error("'null' greynoise blob must stay nil")
	}
}

// ============================================================================
// BulkLookup -- early returns (no network)
// ============================================================================

// CONTRACT PIN: empty input returns a zero-valued result, no network.
func TestTiCovBulkLookup_EmptyInput(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	res := s.BulkLookup(context.Background(), nil)
	if res == nil {
		t.Fatal("result must not be nil")
	}
	if len(res.Results) != 0 || res.FromAPI != 0 || res.FromCache != 0 {
		t.Errorf("empty input must yield empty result, got %+v", res)
	}
}

// CONTRACT PIN: invalid + private IPs are counted as Skipped, and with
// no services configured the function returns BEFORE any network call,
// surfacing only cached entries (here: none).
func TestTiCovBulkLookup_SkipsInvalidAndPrivateNoServices(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	s.settings = &ThreatIntelSettings{} // nothing enabled
	res := s.BulkLookup(context.Background(), []string{"bad-ip", "10.0.0.1", "8.8.8.8", "8.8.8.8"})
	if res.Skipped != 2 {
		t.Errorf("Skipped: got %d want 2 (invalid + private)", res.Skipped)
	}
	// 8.8.8.8 is valid+public but no services configured -> not fetched.
	if res.FromAPI != 0 {
		t.Errorf("FromAPI must be 0 with no services, got %d", res.FromAPI)
	}
}

// CONTRACT PIN: a valid+public IP already in cache (unexpired) is served
// FromCache even with no services configured.
func TestTiCovBulkLookup_ServesCachedEntry(t *testing.T) {
	t.Parallel()
	s := tiCovService(nil)
	s.settings = &ThreatIntelSettings{}
	s.cache["8.8.8.8"] = &ThreatIntelResult{IP: "8.8.8.8", ExpiresAt: time.Now().Add(time.Hour)}
	res := s.BulkLookup(context.Background(), []string{"8.8.8.8"})
	if res.FromCache != 1 {
		t.Errorf("FromCache: got %d want 1", res.FromCache)
	}
	if _, ok := res.Results["8.8.8.8"]; !ok {
		t.Error("cached entry must appear in Results")
	}
}
