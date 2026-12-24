package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ThreatIntelService provides threat intelligence lookup with caching
type ThreatIntelService struct {
	cache      map[string]*ThreatIntelResult
	cacheMutex sync.RWMutex
	cacheTTL   time.Duration
	httpClient *http.Client
	settings   *ThreatIntelSettings
	settingsMu sync.RWMutex
	rateLimits map[string]*ThreatIntelRateLimit
	rateMu     sync.RWMutex
	getDB      func() *sql.DB
}

// NewThreatIntelService creates a new threat intelligence service
func NewThreatIntelService(getDB func() *sql.DB) *ThreatIntelService {
	s := &ThreatIntelService{
		cache:      make(map[string]*ThreatIntelResult),
		cacheTTL:   24 * time.Hour,
		rateLimits: make(map[string]*ThreatIntelRateLimit),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		getDB: getDB,
	}

	// Load settings from database
	s.loadSettings()
	s.loadRateLimits()

	// Start cache cleanup goroutine
	go s.cleanupExpiredCache()

	return s
}

// loadSettings loads threat intel settings from database
func (s *ThreatIntelService) loadSettings() {
	db := s.getDB()
	if db == nil {
		logger.Debug("[ThreatIntel] Database not available, using defaults")
		s.settings = &ThreatIntelSettings{
			CacheTTLHours: DefaultCacheTTLHours,
		}
		return
	}

	var settings ThreatIntelSettings
	// EncryptedString decrypts the stored keys (and passes legacy plaintext
	// through, which the encryption backfill then seals).
	var abuseKey, greynoiseKey, otxKey EncryptedString

	err := db.QueryRowContext(context.Background(), `
		SELECT id, abuseipdb_api_key, abuseipdb_enabled, greynoise_api_key, greynoise_enabled,
		       otx_api_key, otx_enabled, cache_ttl_hours, created_at, updated_at
		FROM threat_intel_settings WHERE id = 1
	`).Scan(
		&settings.ID, &abuseKey, &settings.AbuseIPDBEnabled,
		&greynoiseKey, &settings.GreyNoiseEnabled,
		&otxKey, &settings.OTXEnabled,
		&settings.CacheTTLHours, &settings.CreatedAt, &settings.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			logger.Debug("[ThreatIntel] No settings found, using defaults")
		} else {
			logger.Error("[ThreatIntel] Failed to load settings: %v", err)
		}
		s.settings = &ThreatIntelSettings{
			CacheTTLHours: DefaultCacheTTLHours,
		}
		return
	}

	settings.AbuseIPDBApiKey = abuseKey.String()
	settings.GreyNoiseApiKey = greynoiseKey.String()
	settings.OTXApiKey = otxKey.String()

	s.settingsMu.Lock()
	s.settings = &settings
	s.cacheTTL = time.Duration(settings.CacheTTLHours) * time.Hour
	s.settingsMu.Unlock()

	logger.Debug("[ThreatIntel] Settings loaded: AbuseIPDB=%v (key=%v), GreyNoise=%v (key=%v), OTX=%v (key=%v)",
		settings.AbuseIPDBEnabled, settings.AbuseIPDBApiKey != "",
		settings.GreyNoiseEnabled, settings.GreyNoiseApiKey != "",
		settings.OTXEnabled, settings.OTXApiKey != "")
}

// loadRateLimits loads rate limit tracking from database
func (s *ThreatIntelService) loadRateLimits() {
	db := s.getDB()
	if db == nil {
		return
	}

	rows, err := db.QueryContext(context.Background(), `
		SELECT service_name, daily_limit, requests_today, last_request_at, reset_at, updated_at
		FROM threat_intel_rate_limits
	`)
	if err != nil {
		logger.Error("[ThreatIntel] Failed to load rate limits: %v", err)
		return
	}
	defer rows.Close()

	s.rateMu.Lock()
	defer s.rateMu.Unlock()

	for rows.Next() {
		var rl ThreatIntelRateLimit
		err := rows.Scan(&rl.ServiceName, &rl.DailyLimit, &rl.RequestsToday,
			&rl.LastRequestAt, &rl.ResetAt, &rl.UpdatedAt)
		if err != nil {
			continue
		}

		// Reset counter if past reset time
		if time.Now().After(rl.ResetAt) {
			rl.RequestsToday = 0
			rl.ResetAt = time.Now().Truncate(24 * time.Hour).Add(24 * time.Hour)
		}

		s.rateLimits[rl.ServiceName] = &rl
	}
	if err := rows.Err(); err != nil {
		logger.Error("[ThreatIntel] Failed to load rate limits: %v", err)
		return
	}
}

// Lookup performs threat intelligence lookup for an IP
func (s *ThreatIntelService) Lookup(ctx context.Context, ipStr string) (*ThreatIntelResult, error) {
	// Validate IP
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return nil, fmt.Errorf("invalid IP address: %s", ipStr)
	}

	// Skip private IPs
	if isPrivateIP(ip) {
		return nil, fmt.Errorf("private IP address not supported: %s", ipStr)
	}

	// Check cache first
	s.cacheMutex.RLock()
	if result, ok := s.cache[ipStr]; ok {
		if time.Now().Before(result.ExpiresAt) {
			s.cacheMutex.RUnlock()
			return result, nil
		}
	}
	s.cacheMutex.RUnlock()

	// Check if any service is configured
	s.settingsMu.RLock()
	settings := s.settings
	s.settingsMu.RUnlock()

	if settings == nil || (!settings.AbuseIPDBEnabled && !settings.GreyNoiseEnabled && !settings.OTXEnabled) {
		return nil, errThreatIntelNotConfigured
	}

	return s.lookupAndCache(ctx, ipStr)
}

// errThreatIntelNotConfigured is returned by Lookup while no service is enabled.
var errThreatIntelNotConfigured = errors.New("threat intelligence is not configured")

// incompleteThreatIntelTTL is how long an answer is kept for which one of the
// services failed. Keeping it for the full time showed a malicious address as
// harmless for a day after a short outage of a service.
const incompleteThreatIntelTTL = 10 * time.Minute

// lookupAndCache asks the services, rates the answer and caches it. It fails
// when none of the services answered: that says nothing about the address.
func (s *ThreatIntelService) lookupAndCache(ctx context.Context, ip string) (*ThreatIntelResult, error) {
	result := s.lookupFromServices(ctx, ip)
	if !result.AbuseIPDBQueried && !result.GreyNoiseQueried && !result.OTXQueried {
		return nil, fmt.Errorf("no service answered: %s", serviceErrorText(result.ServiceErrors))
	}
	result.RiskScore, result.RiskLevel = s.calculateRiskScore(result)
	result.ThreatSummary = s.generateThreatSummary(result)

	complete := len(result.ServiceErrors) == 0
	if !complete {
		if until := time.Now().Add(incompleteThreatIntelTTL); until.Before(result.ExpiresAt) {
			result.ExpiresAt = until
		}
	}
	s.cacheMutex.Lock()
	s.cache[ip] = result
	s.cacheMutex.Unlock()
	if complete {
		// Persist to database for restart resilience
		go s.persistCacheEntry(result)
	}
	return result, nil
}

// serviceErrorText lists the failures of the services in a fixed order.
func serviceErrorText(failures map[string]string) string {
	if len(failures) == 0 {
		return "none is enabled"
	}
	names := make([]string, 0, len(failures))
	for name := range failures {
		names = append(names, name)
	}
	sort.Strings(names)
	parts := make([]string, 0, len(names))
	for _, name := range names {
		parts = append(parts, failures[name])
	}
	return strings.Join(parts, "; ")
}

// TestServices asks every enabled service now, past the cache.
func (s *ThreatIntelService) TestServices(ctx context.Context, ip string) (*ThreatIntelResult, error) {
	settings := s.GetSettings()
	if !settings.AbuseIPDBEnabled && !settings.GreyNoiseEnabled && !settings.OTXEnabled {
		return nil, errThreatIntelNotConfigured
	}
	result := s.lookupFromServices(ctx, ip)
	result.RiskScore, result.RiskLevel = s.calculateRiskScore(result)
	result.ThreatSummary = s.generateThreatSummary(result)
	return result, nil
}

// lookupFromServices queries all enabled services in parallel
func (s *ThreatIntelService) lookupFromServices(ctx context.Context, ip string) *ThreatIntelResult {
	result := &ThreatIntelResult{
		IP:        ip,
		CachedAt:  time.Now(),
		ExpiresAt: time.Now().Add(s.cacheTTL),
	}

	s.settingsMu.RLock()
	settings := s.settings
	s.settingsMu.RUnlock()

	var wg sync.WaitGroup
	var mu sync.Mutex

	// ask queries one enabled service; whatever keeps it from answering is
	// recorded, so nobody mistakes the missing answer for a clean address.
	ask := func(service, name, apiKey string, enabled bool, query func() error) {
		if !enabled {
			return
		}
		fail := func(reason string) {
			mu.Lock()
			defer mu.Unlock()
			if result.ServiceErrors == nil {
				result.ServiceErrors = make(map[string]string)
			}
			result.ServiceErrors[service] = name + ": " + reason
		}
		if apiKey == "" {
			fail("no API key is stored")
			return
		}
		if !s.canQuery(service) {
			fail("the daily request limit is reached")
			return
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := query(); err != nil {
				logger.Warning("[ThreatIntel] %s lookup failed for %s: %v", name, ip, err)
				fail(threatIntelFailure(err))
				return
			}
			s.incrementRequestCount(service)
		}()
	}

	ask("abuseipdb", "AbuseIPDB", settings.AbuseIPDBApiKey, settings.AbuseIPDBEnabled, func() error {
		data, err := s.queryAbuseIPDB(ctx, ip, settings.AbuseIPDBApiKey)
		if err == nil {
			mu.Lock()
			defer mu.Unlock()
			result.AbuseIPDB, result.AbuseIPDBQueried = data, true
		}
		return err
	})
	ask("greynoise", "GreyNoise", settings.GreyNoiseApiKey, settings.GreyNoiseEnabled, func() error {
		data, err := s.queryGreyNoise(ctx, ip, settings.GreyNoiseApiKey)
		if err == nil {
			mu.Lock()
			defer mu.Unlock()
			result.GreyNoise, result.GreyNoiseQueried = data, true
		}
		return err
	})
	ask("otx", "OTX", settings.OTXApiKey, settings.OTXEnabled, func() error {
		data, err := s.queryOTX(ctx, ip, settings.OTXApiKey)
		if err == nil {
			mu.Lock()
			defer mu.Unlock()
			result.OTX, result.OTXQueried = data, true
		}
		return err
	})

	wg.Wait()
	return result
}

// threatIntelStatusError is an answer of a service other than 200.
type threatIntelStatusError struct {
	service string
	status  int
}

func (e *threatIntelStatusError) Error() string {
	return fmt.Sprintf("%s returned status %d", e.service, e.status)
}

// threatIntelFailure says what a failed request means for the administrator.
func threatIntelFailure(err error) string {
	var status *threatIntelStatusError
	if !errors.As(err, &status) {
		return "not reachable"
	}
	switch status.status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return "the API key was refused"
	case http.StatusTooManyRequests:
		return "too many requests, the limit of the key is reached"
	default:
		return fmt.Sprintf("answered with status %d", status.status)
	}
}

// queryAbuseIPDB queries the AbuseIPDB API
func (s *ThreatIntelService) queryAbuseIPDB(ctx context.Context, ip, apiKey string) (*AbuseIPDBData, error) {
	url := fmt.Sprintf("https://api.abuseipdb.com/api/v2/check?ipAddress=%s&maxAgeInDays=90", ip)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Key", apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, &threatIntelStatusError{service: "AbuseIPDB", status: resp.StatusCode}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result AbuseIPDBResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return &result.Data, nil
}

// queryGreyNoise queries the GreyNoise Community API
func (s *ThreatIntelService) queryGreyNoise(ctx context.Context, ip, apiKey string) (*GreyNoiseResponse, error) {
	url := fmt.Sprintf("https://api.greynoise.io/v3/community/%s", ip)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("key", apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 404 is an answer: GreyNoise has not seen the address.
	if resp.StatusCode == http.StatusNotFound {
		return &GreyNoiseResponse{IP: ip}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &threatIntelStatusError{service: "GreyNoise", status: resp.StatusCode}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result GreyNoiseResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// queryOTX queries the OTX AlienVault API
func (s *ThreatIntelService) queryOTX(ctx context.Context, ip, apiKey string) (*OTXResponse, error) {
	section := "IPv4"
	if strings.Contains(ip, ":") {
		section = "IPv6"
	}
	url := fmt.Sprintf("https://otx.alienvault.com/api/v1/indicators/%s/%s/general", section, ip)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-OTX-API-KEY", apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, &threatIntelStatusError{service: "OTX", status: resp.StatusCode}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result OTXResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// calculateRiskScore calculates a weighted risk score from all services
func (s *ThreatIntelService) calculateRiskScore(result *ThreatIntelResult) (int, string) {
	var totalScore float64
	var totalWeight float64

	// AbuseIPDB: 40% weight
	if result.AbuseIPDB != nil {
		score := float64(result.AbuseIPDB.AbuseConfidenceScore)
		totalScore += score * 0.4
		totalWeight += 0.4
	}

	// GreyNoise: 30% weight
	if result.GreyNoise != nil {
		var gnScore float64
		switch result.GreyNoise.Classification {
		case "malicious":
			gnScore = 100
		case "unknown":
			if result.GreyNoise.Noise {
				gnScore = 60 // Unknown scanner
			} else {
				gnScore = 30
			}
		case "benign":
			gnScore = 0
		default:
			gnScore = 30
		}
		totalScore += gnScore * 0.3
		totalWeight += 0.3
	}

	// OTX: 30% weight
	if result.OTX != nil {
		var otxScore float64
		pulseCount := result.OTX.PulseInfo.Count
		switch {
		case pulseCount == 0:
			otxScore = 0
		case pulseCount <= 2:
			otxScore = 30
		case pulseCount <= 5:
			otxScore = 50
		case pulseCount <= 10:
			otxScore = 70
		default:
			otxScore = 100
		}
		totalScore += otxScore * 0.3
		totalWeight += 0.3
	}

	// Normalize score if not all services responded
	var finalScore int
	if totalWeight > 0 {
		finalScore = int(totalScore / totalWeight)
	}

	return finalScore, GetRiskLevel(finalScore)
}

// generateThreatSummary creates a human-readable summary
func (s *ThreatIntelService) generateThreatSummary(result *ThreatIntelResult) string {
	var parts []string

	if result.AbuseIPDB != nil {
		switch {
		case result.AbuseIPDB.AbuseConfidenceScore >= 80:
			parts = append(parts, fmt.Sprintf("High abuse confidence (%d%%) with %d reports",
				result.AbuseIPDB.AbuseConfidenceScore, result.AbuseIPDB.TotalReports))
		case result.AbuseIPDB.AbuseConfidenceScore >= 50:
			parts = append(parts, fmt.Sprintf("Moderate abuse confidence (%d%%)",
				result.AbuseIPDB.AbuseConfidenceScore))
		case result.AbuseIPDB.TotalReports > 0:
			parts = append(parts, fmt.Sprintf("%d abuse reports", result.AbuseIPDB.TotalReports))
		}
	}

	if result.GreyNoise != nil {
		switch {
		case result.GreyNoise.Classification == "malicious":
			parts = append(parts, "Known malicious scanner")
			if result.GreyNoise.Name != "" {
				parts = append(parts, fmt.Sprintf("(%s)", result.GreyNoise.Name))
			}
		case result.GreyNoise.Riot:
			parts = append(parts, "Known benign service")
		case result.GreyNoise.Noise:
			parts = append(parts, "Detected as internet scanner")
		}
	}

	if result.OTX != nil && result.OTX.PulseInfo.Count > 0 {
		parts = append(parts, fmt.Sprintf("Found in %d threat feeds", result.OTX.PulseInfo.Count))
	}

	if len(parts) == 0 {
		return "No significant threats detected"
	}

	return strings.Join(parts, ". ")
}

// canQuery checks if we can query a service based on rate limits
func (s *ThreatIntelService) canQuery(service string) bool {
	s.rateMu.RLock()
	rl, exists := s.rateLimits[service]
	s.rateMu.RUnlock()

	if !exists {
		return true
	}

	// Reset if past reset time
	if time.Now().After(rl.ResetAt) {
		s.rateMu.Lock()
		rl.RequestsToday = 0
		rl.ResetAt = time.Now().Truncate(24 * time.Hour).Add(24 * time.Hour)
		s.rateMu.Unlock()
	}

	return rl.RequestsToday < rl.DailyLimit
}

// incrementRequestCount increments the request counter for a service
func (s *ThreatIntelService) incrementRequestCount(service string) {
	s.rateMu.Lock()
	defer s.rateMu.Unlock()

	if rl, exists := s.rateLimits[service]; exists {
		rl.RequestsToday++
		now := time.Now()
		rl.LastRequestAt = &now
		rl.UpdatedAt = now

		// Persist to database asynchronously
		go s.persistRateLimit(rl)
	}
}

// persistRateLimit saves rate limit to database
func (s *ThreatIntelService) persistRateLimit(rl *ThreatIntelRateLimit) {
	db := s.getDB()
	if db == nil {
		return
	}

	_, err := db.ExecContext(context.Background(), `
		UPDATE threat_intel_rate_limits
		SET requests_today = $1, last_request_at = $2, reset_at = $3, updated_at = $4
		WHERE service_name = $5
	`, rl.RequestsToday, rl.LastRequestAt, rl.ResetAt, rl.UpdatedAt, rl.ServiceName)

	if err != nil {
		logger.Error("[ThreatIntel] Failed to persist rate limit for %s: %v", rl.ServiceName, err)
	}
}

// persistCacheEntry saves cache entry to database for restart resilience
func (s *ThreatIntelService) persistCacheEntry(result *ThreatIntelResult) {
	db := s.getDB()
	if db == nil {
		return
	}

	abuseData, _ := json.Marshal(result.AbuseIPDB)
	gnData, _ := json.Marshal(result.GreyNoise)
	otxData, _ := json.Marshal(result.OTX)

	_, err := db.ExecContext(context.Background(), `
		INSERT INTO threat_intel_cache
		(ip_address, abuseipdb_data, greynoise_data, otx_data, risk_score, risk_level,
		 threat_summary, cached_at, expires_at, abuseipdb_queried, greynoise_queried, otx_queried)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (ip_address) DO UPDATE SET
		abuseipdb_data = EXCLUDED.abuseipdb_data,
		greynoise_data = EXCLUDED.greynoise_data,
		otx_data = EXCLUDED.otx_data,
		risk_score = EXCLUDED.risk_score,
		risk_level = EXCLUDED.risk_level,
		threat_summary = EXCLUDED.threat_summary,
		cached_at = EXCLUDED.cached_at,
		expires_at = EXCLUDED.expires_at,
		abuseipdb_queried = EXCLUDED.abuseipdb_queried,
		greynoise_queried = EXCLUDED.greynoise_queried,
		otx_queried = EXCLUDED.otx_queried
	`, result.IP, abuseData, gnData, otxData, result.RiskScore, result.RiskLevel,
		result.ThreatSummary, result.CachedAt, result.ExpiresAt,
		result.AbuseIPDBQueried, result.GreyNoiseQueried, result.OTXQueried)

	if err != nil {
		logger.Error("[ThreatIntel] Failed to persist cache entry for %s: %v", result.IP, err)
	}
}

// cleanupExpiredCache periodically removes expired cache entries
func (s *ThreatIntelService) cleanupExpiredCache() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now()

		// Clean in-memory cache
		s.cacheMutex.Lock()
		for ip, result := range s.cache {
			if now.After(result.ExpiresAt) {
				delete(s.cache, ip)
			}
		}
		s.cacheMutex.Unlock()

		// Clean database cache
		db := s.getDB()
		if db != nil {
			_, err := db.ExecContext(context.Background(), "DELETE FROM threat_intel_cache WHERE expires_at < $1", now)
			if err != nil {
				logger.Error("[ThreatIntel] Failed to cleanup expired cache: %v", err)
			}
		}
	}
}

// GetSettings returns current threat intel settings (with full API keys for admin verification)
func (s *ThreatIntelService) GetSettings() *ThreatIntelSettings {
	s.settingsMu.RLock()
	defer s.settingsMu.RUnlock()

	if s.settings == nil {
		return &ThreatIntelSettings{CacheTTLHours: DefaultCacheTTLHours}
	}

	// The service needs the keys; API responses use RedactedSettings.
	return s.settings
}

// UpdateSettings updates threat intel settings
func (s *ThreatIntelService) UpdateSettings(ctx context.Context, req *ThreatIntelSettingsRequest) error {
	db := s.getDB()
	if db == nil {
		return fmt.Errorf("database not available")
	}

	// Build dynamic update query
	updates := []string{}
	args := []interface{}{}
	argNum := 1

	// Keys are write-only: an empty field keeps the stored key.
	if req.AbuseIPDBApiKey != nil && *req.AbuseIPDBApiKey != "" {
		updates = append(updates, fmt.Sprintf("abuseipdb_api_key = $%d", argNum))
		args = append(args, EncryptedString(*req.AbuseIPDBApiKey))
		argNum++
	}
	if req.AbuseIPDBEnabled != nil {
		updates = append(updates, fmt.Sprintf("abuseipdb_enabled = $%d", argNum))
		args = append(args, *req.AbuseIPDBEnabled)
		argNum++
	}
	// Keys are write-only: an empty field keeps the stored key.
	if req.GreyNoiseApiKey != nil && *req.GreyNoiseApiKey != "" {
		updates = append(updates, fmt.Sprintf("greynoise_api_key = $%d", argNum))
		args = append(args, EncryptedString(*req.GreyNoiseApiKey))
		argNum++
	}
	if req.GreyNoiseEnabled != nil {
		updates = append(updates, fmt.Sprintf("greynoise_enabled = $%d", argNum))
		args = append(args, *req.GreyNoiseEnabled)
		argNum++
	}
	// Keys are write-only: an empty field keeps the stored key.
	if req.OTXApiKey != nil && *req.OTXApiKey != "" {
		updates = append(updates, fmt.Sprintf("otx_api_key = $%d", argNum))
		args = append(args, EncryptedString(*req.OTXApiKey))
		argNum++
	}
	if req.OTXEnabled != nil {
		updates = append(updates, fmt.Sprintf("otx_enabled = $%d", argNum))
		args = append(args, *req.OTXEnabled)
		argNum++
	}
	if req.CacheTTLHours != nil {
		updates = append(updates, fmt.Sprintf("cache_ttl_hours = $%d", argNum))
		args = append(args, *req.CacheTTLHours)
	}

	if len(updates) == 0 {
		return nil
	}

	// #nosec G201 -- SET clause column names are hardcoded string literals above, not user input
	query := fmt.Sprintf("UPDATE threat_intel_settings SET %s WHERE id = 1", strings.Join(updates, ", "))
	_, err := db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	// Cached answers come from the services and keys used so far.
	before := s.GetSettings().services()
	s.loadSettings()
	if s.GetSettings().services() != before {
		if err := s.ClearCache(ctx); err != nil {
			logger.Error("[ThreatIntel] Failed to clear the cache after a settings change: %v", err)
		}
	}
	return nil
}

// GetStatus returns current status of all threat intel services
func (s *ThreatIntelService) GetStatus() *ThreatIntelStatus {
	s.settingsMu.RLock()
	settings := s.settings
	s.settingsMu.RUnlock()

	s.rateMu.RLock()
	defer s.rateMu.RUnlock()

	status := &ThreatIntelStatus{
		CacheTTLHours:   DefaultCacheTTLHours,
		EnabledServices: []string{},
	}

	if settings != nil {
		status.CacheTTLHours = settings.CacheTTLHours
		status.IsConfigured = settings.AbuseIPDBEnabled || settings.GreyNoiseEnabled || settings.OTXEnabled

		// Build enabled_services array for frontend compatibility
		if settings.AbuseIPDBEnabled && settings.AbuseIPDBApiKey != "" {
			status.EnabledServices = append(status.EnabledServices, "abuseipdb")
		}
		if settings.GreyNoiseEnabled && settings.GreyNoiseApiKey != "" {
			status.EnabledServices = append(status.EnabledServices, "greynoise")
		}
		if settings.OTXEnabled && settings.OTXApiKey != "" {
			status.EnabledServices = append(status.EnabledServices, "otx")
		}
	}

	// AbuseIPDB status
	status.AbuseIPDB = s.getServiceStatus("abuseipdb", settings, AbuseIPDBDailyLimit)

	// GreyNoise status
	status.GreyNoise = s.getServiceStatus("greynoise", settings, GreyNoiseDailyLimit)

	// OTX status
	status.OTX = s.getServiceStatus("otx", settings, OTXDailyLimit)

	// Cache size
	s.cacheMutex.RLock()
	status.CacheSize = len(s.cache)
	s.cacheMutex.RUnlock()

	return status
}

// getServiceStatus returns status for a single service
func (s *ThreatIntelService) getServiceStatus(service string, settings *ThreatIntelSettings, defaultLimit int) ThreatIntelServiceStatus {
	status := ThreatIntelServiceStatus{
		DailyLimit: defaultLimit,
	}

	if settings != nil {
		switch service {
		case "abuseipdb":
			status.Enabled = settings.AbuseIPDBEnabled
			status.Configured = settings.AbuseIPDBApiKey != ""
		case "greynoise":
			status.Enabled = settings.GreyNoiseEnabled
			status.Configured = settings.GreyNoiseApiKey != ""
		case "otx":
			status.Enabled = settings.OTXEnabled
			status.Configured = settings.OTXApiKey != ""
		}
	}

	if rl, exists := s.rateLimits[service]; exists {
		status.RequestsToday = rl.RequestsToday
		status.Remaining = rl.DailyLimit - rl.RequestsToday
		if status.Remaining < 0 {
			status.Remaining = 0
		}
		status.ResetTime = rl.ResetAt.Format(time.RFC3339)
	} else {
		status.Remaining = defaultLimit
		status.ResetTime = time.Now().Truncate(24 * time.Hour).Add(24 * time.Hour).Format(time.RFC3339)
	}

	return status
}

// ClearCache clears the in-memory and database cache
func (s *ThreatIntelService) ClearCache(ctx context.Context) error {
	// Clear in-memory cache
	s.cacheMutex.Lock()
	s.cache = make(map[string]*ThreatIntelResult)
	s.cacheMutex.Unlock()

	// Clear database cache
	db := s.getDB()
	if db != nil {
		_, err := db.ExecContext(ctx, "DELETE FROM threat_intel_cache")
		if err != nil {
			return err
		}
	}

	logger.Info("[ThreatIntel] Cache cleared")
	return nil
}

// maskAPIKey masks an API key for display (shows first 4 and last 4 chars)
func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "********"
	}
	return key[:4] + strings.Repeat("*", len(key)-8) + key[len(key)-4:]
}

// BulkLookup performs threat intelligence lookup for multiple IPs
// Returns cached results immediately and fetches uncached IPs in parallel
func (s *ThreatIntelService) BulkLookup(ctx context.Context, ips []string) *BulkLookupResult {
	result := &BulkLookupResult{
		Results:     make(map[string]*ThreatIntelResult),
		FromCache:   0,
		FromAPI:     0,
		Skipped:     0,
		SkippedIPs:  []string{},
		RateLimited: false,
	}

	if len(ips) == 0 {
		return result
	}

	// Deduplicate and validate IPs
	uniqueIPs := make(map[string]bool)
	uncachedIPs := []string{}

	s.cacheMutex.RLock()
	now := time.Now()
	for _, ipStr := range ips {
		// Skip duplicates
		if uniqueIPs[ipStr] {
			continue
		}
		uniqueIPs[ipStr] = true

		// Validate IP
		ip := net.ParseIP(ipStr)
		if ip == nil {
			result.Skipped++
			result.SkippedIPs = append(result.SkippedIPs, ipStr)
			continue
		}

		// Skip private IPs
		if isPrivateIP(ip) {
			result.Skipped++
			result.SkippedIPs = append(result.SkippedIPs, ipStr)
			continue
		}

		// Check if cached and not expired
		if cached, ok := s.cache[ipStr]; ok && now.Before(cached.ExpiresAt) {
			result.Results[ipStr] = cached
			result.FromCache++
		} else {
			uncachedIPs = append(uncachedIPs, ipStr)
		}
	}
	s.cacheMutex.RUnlock()

	// Check if any service is configured
	s.settingsMu.RLock()
	settings := s.settings
	s.settingsMu.RUnlock()

	if settings == nil || (!settings.AbuseIPDBEnabled && !settings.GreyNoiseEnabled && !settings.OTXEnabled) {
		// No services configured, return cached results only
		return result
	}

	// Limit concurrent API requests to avoid rate limiting
	// Process in batches of 10 IPs at a time (increased for faster processing)
	const batchSize = 10
	for i := 0; i < len(uncachedIPs); i += batchSize {
		end := i + batchSize
		if end > len(uncachedIPs) {
			end = len(uncachedIPs)
		}
		batch := uncachedIPs[i:end]

		// Check rate limits before processing batch
		if !s.canQuery("abuseipdb") && !s.canQuery("greynoise") && !s.canQuery("otx") {
			result.RateLimited = true
			// Skip remaining IPs
			for _, ip := range uncachedIPs[i:] {
				result.Skipped++
				result.SkippedIPs = append(result.SkippedIPs, ip)
			}
			break
		}

		// Process batch in parallel
		var wg sync.WaitGroup
		var mu sync.Mutex

		for _, ip := range batch {
			wg.Add(1)
			go func(ipStr string) {
				defer wg.Done()

				lookupResult, err := s.lookupAndCache(ctx, ipStr)
				if err != nil {
					mu.Lock()
					result.Skipped++
					result.SkippedIPs = append(result.SkippedIPs, ipStr)
					mu.Unlock()
					return
				}

				mu.Lock()
				result.Results[ipStr] = lookupResult
				result.FromAPI++
				mu.Unlock()
			}(ip)
		}

		wg.Wait()

		// Small delay between batches to be nice to APIs
		if end < len(uncachedIPs) {
			time.Sleep(50 * time.Millisecond)
		}
	}

	logger.Info("[ThreatIntel] Bulk lookup completed: %d total, %d from cache, %d from API, %d skipped",
		len(result.Results), result.FromCache, result.FromAPI, result.Skipped)

	return result
}

// LoadCacheFromDatabase loads cached entries from database into memory
// Call this on startup for faster initial lookups
func (s *ThreatIntelService) LoadCacheFromDatabase() int {
	db := s.getDB()
	if db == nil {
		return 0
	}

	rows, err := db.QueryContext(context.Background(), `
		SELECT ip_address, abuseipdb_data, greynoise_data, otx_data,
		       risk_score, risk_level, threat_summary, cached_at, expires_at,
		       abuseipdb_queried, greynoise_queried, otx_queried
		FROM threat_intel_cache
		WHERE expires_at > $1
	`, time.Now())
	if err != nil {
		logger.Error("[ThreatIntel] Failed to load cache from database: %v", err)
		return 0
	}
	defer rows.Close()

	count := 0
	s.cacheMutex.Lock()
	defer s.cacheMutex.Unlock()

	for rows.Next() {
		var result ThreatIntelResult
		var abuseData, gnData, otxData []byte

		err := rows.Scan(
			&result.IP, &abuseData, &gnData, &otxData,
			&result.RiskScore, &result.RiskLevel, &result.ThreatSummary,
			&result.CachedAt, &result.ExpiresAt,
			&result.AbuseIPDBQueried, &result.GreyNoiseQueried, &result.OTXQueried,
		)
		if err != nil {
			continue
		}

		// Unmarshal JSON data
		if len(abuseData) > 0 && string(abuseData) != "null" {
			var abuse AbuseIPDBData
			if json.Unmarshal(abuseData, &abuse) == nil {
				result.AbuseIPDB = &abuse
			}
		}
		if len(gnData) > 0 && string(gnData) != "null" {
			var gn GreyNoiseResponse
			if json.Unmarshal(gnData, &gn) == nil {
				result.GreyNoise = &gn
			}
		}
		if len(otxData) > 0 && string(otxData) != "null" {
			var otx OTXResponse
			if json.Unmarshal(otxData, &otx) == nil {
				result.OTX = &otx
			}
		}

		result.Cached = true
		s.cache[result.IP] = &result
		count++
	}
	if err := rows.Err(); err != nil {
		logger.Error("[ThreatIntel] Failed to load cache from database: %v", err)
		return 0
	}

	logger.Info("[ThreatIntel] Loaded %d cached entries from database", count)
	return count
}

// threatIntelSettingsView is the API form of the settings: the keys are
// write-only, so only whether each is stored and its last characters are
// returned. GET used to return the plaintext keys to the browser.
type threatIntelSettingsView struct {
	ID               int       `json:"id"`
	AbuseIPDBEnabled bool      `json:"abuseipdb_enabled"`
	AbuseIPDBKeySet  bool      `json:"abuseipdb_api_key_set"`
	AbuseIPDBKeyHint string    `json:"abuseipdb_api_key_hint,omitempty"`
	GreyNoiseEnabled bool      `json:"greynoise_enabled"`
	GreyNoiseKeySet  bool      `json:"greynoise_api_key_set"`
	GreyNoiseKeyHint string    `json:"greynoise_api_key_hint,omitempty"`
	OTXEnabled       bool      `json:"otx_enabled"`
	OTXKeySet        bool      `json:"otx_api_key_set"`
	OTXKeyHint       string    `json:"otx_api_key_hint,omitempty"`
	CacheTTLHours    int       `json:"cache_ttl_hours"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// RedactedSettings returns the settings without the API keys.
func (s *ThreatIntelService) RedactedSettings() threatIntelSettingsView {
	st := s.GetSettings()
	return threatIntelSettingsView{
		ID:               st.ID,
		AbuseIPDBEnabled: st.AbuseIPDBEnabled,
		AbuseIPDBKeySet:  st.AbuseIPDBApiKey != "",
		AbuseIPDBKeyHint: secretHint(st.AbuseIPDBApiKey),
		GreyNoiseEnabled: st.GreyNoiseEnabled,
		GreyNoiseKeySet:  st.GreyNoiseApiKey != "",
		GreyNoiseKeyHint: secretHint(st.GreyNoiseApiKey),
		OTXEnabled:       st.OTXEnabled,
		OTXKeySet:        st.OTXApiKey != "",
		OTXKeyHint:       secretHint(st.OTXApiKey),
		CacheTTLHours:    st.CacheTTLHours,
		CreatedAt:        st.CreatedAt,
		UpdatedAt:        st.UpdatedAt,
	}
}
