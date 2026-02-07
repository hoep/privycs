package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// NotificationThresholdPreset defines available presets
type NotificationThresholdPreset string

const (
	PresetRelaxed    NotificationThresholdPreset = "relaxed"
	PresetBalanced   NotificationThresholdPreset = "balanced"
	PresetAggressive NotificationThresholdPreset = "aggressive"
	PresetCustom     NotificationThresholdPreset = "custom"
)

// NotificationThresholds represents user-configurable notification thresholds
type NotificationThresholds struct {
	ID     int    `json:"id"`
	UserID string `json:"user_id"`

	// Preset
	PresetName string `json:"preset_name"`

	// Agent thresholds
	AgentDisconnectThresholdSeconds int  `json:"agent_disconnect_threshold_seconds"`
	AgentReconnectCooldownSeconds   int  `json:"agent_reconnect_cooldown_seconds"`
	AgentFlapProtectionEnabled      bool `json:"agent_flap_protection_enabled"`
	AgentFlapWindowSeconds          int  `json:"agent_flap_window_seconds"`
	AgentFlapThresholdCount         int  `json:"agent_flap_threshold_count"`

	// VPN thresholds
	VPNMetricsStaleThresholdSeconds int `json:"vpn_metrics_stale_threshold_seconds"`
	VPNMetricsFailureCount          int `json:"vpn_metrics_failure_count"`
	VPNHighLatencyThresholdMs       int `json:"vpn_high_latency_threshold_ms"`
	VPNPacketLossThresholdPercent   int `json:"vpn_packet_loss_threshold_percent"`

	// Certificate thresholds
	CertWarningDays       int `json:"cert_warning_days"`
	CertCriticalDays      int `json:"cert_critical_days"`
	CertCheckIntervalHours int `json:"cert_check_interval_hours"`

	// System resource thresholds
	CPUWarningThresholdPercent      int `json:"cpu_warning_threshold_percent"`
	CPUCriticalThresholdPercent     int `json:"cpu_critical_threshold_percent"`
	MemoryWarningThresholdPercent   int `json:"memory_warning_threshold_percent"`
	MemoryCriticalThresholdPercent  int `json:"memory_critical_threshold_percent"`
	DiskWarningThresholdPercent     int `json:"disk_warning_threshold_percent"`
	DiskCriticalThresholdPercent    int `json:"disk_critical_threshold_percent"`

	// Security thresholds
	BruteForceAttemptThreshold int `json:"brute_force_attempt_threshold"`
	BruteForceWindowMinutes    int `json:"brute_force_window_minutes"`

	// General settings
	NotificationCooldownMinutes int    `json:"notification_cooldown_minutes"`
	MinSeverity                 string `json:"min_severity"`

	// Escalation settings
	EscalationEnabled       bool `json:"escalation_enabled"`
	EscalationTier2Count    int  `json:"escalation_tier2_count"`
	EscalationTier3Count    int  `json:"escalation_tier3_count"`
	EscalationWindowMinutes int  `json:"escalation_window_minutes"`

	// Per-event-type overrides
	EventTypeOverrides map[string]interface{} `json:"event_type_overrides"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// EventTypeOverride defines per-event-type settings
type EventTypeOverride struct {
	Enabled         *bool `json:"enabled,omitempty"`
	CooldownMinutes *int  `json:"cooldown_minutes,omitempty"`
	MinSeverity     *string `json:"min_severity,omitempty"`
}

// FlappingState tracks state changes for flapping detection
type FlappingState struct {
	SourceID             string
	SourceType           string
	EventType            string
	StateChanges         int
	FirstChangeAt        time.Time
	LastChangeAt         time.Time
	IsFlapping           bool
	FlapSuppressedUntil  *time.Time
}

// NotificationThresholdService handles threshold configuration CRUD
type NotificationThresholdService struct {
	getDB func() *sql.DB

	// Cache for threshold configs (reduces DB queries)
	cache      map[string]*NotificationThresholds
	cacheMutex sync.RWMutex
	cacheExpiry time.Duration
	lastCacheTime map[string]time.Time
}

// NewNotificationThresholdService creates a new threshold service
func NewNotificationThresholdService(getDB func() *sql.DB) *NotificationThresholdService {
	return &NotificationThresholdService{
		getDB:         getDB,
		cache:         make(map[string]*NotificationThresholds),
		cacheExpiry:   5 * time.Minute,
		lastCacheTime: make(map[string]time.Time),
	}
}

// GetThresholds retrieves thresholds for a user, creating defaults if not exists
func (s *NotificationThresholdService) GetThresholds(ctx context.Context, userID string) (*NotificationThresholds, error) {
	// Check cache first
	s.cacheMutex.RLock()
	if cached, ok := s.cache[userID]; ok {
		if time.Since(s.lastCacheTime[userID]) < s.cacheExpiry {
			s.cacheMutex.RUnlock()
			return cached, nil
		}
	}
	s.cacheMutex.RUnlock()

	db := s.getDB()
	thresholds := &NotificationThresholds{}

	var eventTypeOverridesJSON []byte
	err := db.QueryRowContext(ctx, `
		SELECT
			id, user_id, preset_name,
			agent_disconnect_threshold_seconds, agent_reconnect_cooldown_seconds,
			agent_flap_protection_enabled, agent_flap_window_seconds, agent_flap_threshold_count,
			vpn_metrics_stale_threshold_seconds, vpn_metrics_failure_count,
			vpn_high_latency_threshold_ms, vpn_packet_loss_threshold_percent,
			cert_warning_days, cert_critical_days, cert_check_interval_hours,
			cpu_warning_threshold_percent, cpu_critical_threshold_percent,
			memory_warning_threshold_percent, memory_critical_threshold_percent,
			disk_warning_threshold_percent, disk_critical_threshold_percent,
			brute_force_attempt_threshold, brute_force_window_minutes,
			notification_cooldown_minutes, min_severity,
			escalation_enabled, escalation_tier2_count, escalation_tier3_count, escalation_window_minutes,
			event_type_overrides, created_at, updated_at
		FROM notification_thresholds
		WHERE user_id = $1
	`, userID).Scan(
		&thresholds.ID, &thresholds.UserID, &thresholds.PresetName,
		&thresholds.AgentDisconnectThresholdSeconds, &thresholds.AgentReconnectCooldownSeconds,
		&thresholds.AgentFlapProtectionEnabled, &thresholds.AgentFlapWindowSeconds, &thresholds.AgentFlapThresholdCount,
		&thresholds.VPNMetricsStaleThresholdSeconds, &thresholds.VPNMetricsFailureCount,
		&thresholds.VPNHighLatencyThresholdMs, &thresholds.VPNPacketLossThresholdPercent,
		&thresholds.CertWarningDays, &thresholds.CertCriticalDays, &thresholds.CertCheckIntervalHours,
		&thresholds.CPUWarningThresholdPercent, &thresholds.CPUCriticalThresholdPercent,
		&thresholds.MemoryWarningThresholdPercent, &thresholds.MemoryCriticalThresholdPercent,
		&thresholds.DiskWarningThresholdPercent, &thresholds.DiskCriticalThresholdPercent,
		&thresholds.BruteForceAttemptThreshold, &thresholds.BruteForceWindowMinutes,
		&thresholds.NotificationCooldownMinutes, &thresholds.MinSeverity,
		&thresholds.EscalationEnabled, &thresholds.EscalationTier2Count, &thresholds.EscalationTier3Count, &thresholds.EscalationWindowMinutes,
		&eventTypeOverridesJSON, &thresholds.CreatedAt, &thresholds.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		// Create default thresholds for user
		return s.CreateDefaultThresholds(ctx, userID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get thresholds: %w", err)
	}

	// Parse event type overrides
	if len(eventTypeOverridesJSON) > 0 {
		if err := json.Unmarshal(eventTypeOverridesJSON, &thresholds.EventTypeOverrides); err != nil {
			thresholds.EventTypeOverrides = make(map[string]interface{})
		}
	} else {
		thresholds.EventTypeOverrides = make(map[string]interface{})
	}

	// Update cache
	s.cacheMutex.Lock()
	s.cache[userID] = thresholds
	s.lastCacheTime[userID] = time.Now()
	s.cacheMutex.Unlock()

	return thresholds, nil
}

// CreateDefaultThresholds creates default balanced thresholds for a user
func (s *NotificationThresholdService) CreateDefaultThresholds(ctx context.Context, userID string) (*NotificationThresholds, error) {
	db := s.getDB()

	thresholds := s.getBalancedDefaults()
	thresholds.UserID = userID

	var eventTypeOverridesJSON []byte
	if thresholds.EventTypeOverrides != nil {
		eventTypeOverridesJSON, _ = json.Marshal(thresholds.EventTypeOverrides)
	} else {
		eventTypeOverridesJSON = []byte("{}")
	}

	err := db.QueryRowContext(ctx, `
		INSERT INTO notification_thresholds (
			user_id, preset_name,
			agent_disconnect_threshold_seconds, agent_reconnect_cooldown_seconds,
			agent_flap_protection_enabled, agent_flap_window_seconds, agent_flap_threshold_count,
			vpn_metrics_stale_threshold_seconds, vpn_metrics_failure_count,
			vpn_high_latency_threshold_ms, vpn_packet_loss_threshold_percent,
			cert_warning_days, cert_critical_days, cert_check_interval_hours,
			cpu_warning_threshold_percent, cpu_critical_threshold_percent,
			memory_warning_threshold_percent, memory_critical_threshold_percent,
			disk_warning_threshold_percent, disk_critical_threshold_percent,
			brute_force_attempt_threshold, brute_force_window_minutes,
			notification_cooldown_minutes, min_severity,
			escalation_enabled, escalation_tier2_count, escalation_tier3_count, escalation_window_minutes,
			event_type_overrides
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
			$21, $22, $23, $24, $25, $26, $27, $28, $29
		)
		RETURNING id, created_at, updated_at
	`,
		userID, thresholds.PresetName,
		thresholds.AgentDisconnectThresholdSeconds, thresholds.AgentReconnectCooldownSeconds,
		thresholds.AgentFlapProtectionEnabled, thresholds.AgentFlapWindowSeconds, thresholds.AgentFlapThresholdCount,
		thresholds.VPNMetricsStaleThresholdSeconds, thresholds.VPNMetricsFailureCount,
		thresholds.VPNHighLatencyThresholdMs, thresholds.VPNPacketLossThresholdPercent,
		thresholds.CertWarningDays, thresholds.CertCriticalDays, thresholds.CertCheckIntervalHours,
		thresholds.CPUWarningThresholdPercent, thresholds.CPUCriticalThresholdPercent,
		thresholds.MemoryWarningThresholdPercent, thresholds.MemoryCriticalThresholdPercent,
		thresholds.DiskWarningThresholdPercent, thresholds.DiskCriticalThresholdPercent,
		thresholds.BruteForceAttemptThreshold, thresholds.BruteForceWindowMinutes,
		thresholds.NotificationCooldownMinutes, thresholds.MinSeverity,
		thresholds.EscalationEnabled, thresholds.EscalationTier2Count, thresholds.EscalationTier3Count, thresholds.EscalationWindowMinutes,
		eventTypeOverridesJSON,
	).Scan(&thresholds.ID, &thresholds.CreatedAt, &thresholds.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create default thresholds: %w", err)
	}

	// Update cache
	s.cacheMutex.Lock()
	s.cache[userID] = thresholds
	s.lastCacheTime[userID] = time.Now()
	s.cacheMutex.Unlock()

	return thresholds, nil
}

// UpdateThresholds updates user thresholds
func (s *NotificationThresholdService) UpdateThresholds(ctx context.Context, userID string, thresholds *NotificationThresholds) error {
	db := s.getDB()

	var eventTypeOverridesJSON []byte
	if thresholds.EventTypeOverrides != nil {
		eventTypeOverridesJSON, _ = json.Marshal(thresholds.EventTypeOverrides)
	} else {
		eventTypeOverridesJSON = []byte("{}")
	}

	_, err := db.ExecContext(ctx, `
		UPDATE notification_thresholds SET
			preset_name = $2,
			agent_disconnect_threshold_seconds = $3, agent_reconnect_cooldown_seconds = $4,
			agent_flap_protection_enabled = $5, agent_flap_window_seconds = $6, agent_flap_threshold_count = $7,
			vpn_metrics_stale_threshold_seconds = $8, vpn_metrics_failure_count = $9,
			vpn_high_latency_threshold_ms = $10, vpn_packet_loss_threshold_percent = $11,
			cert_warning_days = $12, cert_critical_days = $13, cert_check_interval_hours = $14,
			cpu_warning_threshold_percent = $15, cpu_critical_threshold_percent = $16,
			memory_warning_threshold_percent = $17, memory_critical_threshold_percent = $18,
			disk_warning_threshold_percent = $19, disk_critical_threshold_percent = $20,
			brute_force_attempt_threshold = $21, brute_force_window_minutes = $22,
			notification_cooldown_minutes = $23, min_severity = $24,
			escalation_enabled = $25, escalation_tier2_count = $26, escalation_tier3_count = $27, escalation_window_minutes = $28,
			event_type_overrides = $29,
			updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $1
	`,
		userID, thresholds.PresetName,
		thresholds.AgentDisconnectThresholdSeconds, thresholds.AgentReconnectCooldownSeconds,
		thresholds.AgentFlapProtectionEnabled, thresholds.AgentFlapWindowSeconds, thresholds.AgentFlapThresholdCount,
		thresholds.VPNMetricsStaleThresholdSeconds, thresholds.VPNMetricsFailureCount,
		thresholds.VPNHighLatencyThresholdMs, thresholds.VPNPacketLossThresholdPercent,
		thresholds.CertWarningDays, thresholds.CertCriticalDays, thresholds.CertCheckIntervalHours,
		thresholds.CPUWarningThresholdPercent, thresholds.CPUCriticalThresholdPercent,
		thresholds.MemoryWarningThresholdPercent, thresholds.MemoryCriticalThresholdPercent,
		thresholds.DiskWarningThresholdPercent, thresholds.DiskCriticalThresholdPercent,
		thresholds.BruteForceAttemptThreshold, thresholds.BruteForceWindowMinutes,
		thresholds.NotificationCooldownMinutes, thresholds.MinSeverity,
		thresholds.EscalationEnabled, thresholds.EscalationTier2Count, thresholds.EscalationTier3Count, thresholds.EscalationWindowMinutes,
		eventTypeOverridesJSON,
	)

	if err != nil {
		return fmt.Errorf("failed to update thresholds: %w", err)
	}

	// Invalidate cache
	s.cacheMutex.Lock()
	delete(s.cache, userID)
	delete(s.lastCacheTime, userID)
	s.cacheMutex.Unlock()

	return nil
}

// ApplyPreset applies a preset to user thresholds
func (s *NotificationThresholdService) ApplyPreset(ctx context.Context, userID string, preset NotificationThresholdPreset) (*NotificationThresholds, error) {
	var thresholds *NotificationThresholds

	switch preset {
	case PresetRelaxed:
		thresholds = s.getRelaxedDefaults()
	case PresetAggressive:
		thresholds = s.getAggressiveDefaults()
	default:
		thresholds = s.getBalancedDefaults()
	}

	thresholds.UserID = userID
	thresholds.PresetName = string(preset)

	if err := s.UpdateThresholds(ctx, userID, thresholds); err != nil {
		return nil, err
	}

	return s.GetThresholds(ctx, userID)
}

// GetPresets returns available presets with their descriptions
func (s *NotificationThresholdService) GetPresets() []map[string]interface{} {
	return []map[string]interface{}{
		{
			"name":        "relaxed",
			"label":       "Relaxed",
			"description": "Longer thresholds, fewer notifications. Best for stable environments.",
		},
		{
			"name":        "balanced",
			"label":       "Balanced",
			"description": "Default settings with moderate thresholds. Recommended for most users.",
		},
		{
			"name":        "aggressive",
			"label":       "Aggressive",
			"description": "Shorter thresholds, more notifications. Best for critical environments.",
		},
	}
}

// getBalancedDefaults returns balanced preset defaults
func (s *NotificationThresholdService) getBalancedDefaults() *NotificationThresholds {
	return &NotificationThresholds{
		PresetName:                      string(PresetBalanced),
		AgentDisconnectThresholdSeconds: 180,
		AgentReconnectCooldownSeconds:   300,
		AgentFlapProtectionEnabled:      true,
		AgentFlapWindowSeconds:          300,
		AgentFlapThresholdCount:         3,
		VPNMetricsStaleThresholdSeconds: 180,
		VPNMetricsFailureCount:          3,
		VPNHighLatencyThresholdMs:       200,
		VPNPacketLossThresholdPercent:   10,
		CertWarningDays:                 30,
		CertCriticalDays:                7,
		CertCheckIntervalHours:          24,
		CPUWarningThresholdPercent:      90,
		CPUCriticalThresholdPercent:     95,
		MemoryWarningThresholdPercent:   90,
		MemoryCriticalThresholdPercent:  95,
		DiskWarningThresholdPercent:     85,
		DiskCriticalThresholdPercent:    95,
		BruteForceAttemptThreshold:      5,
		BruteForceWindowMinutes:         15,
		NotificationCooldownMinutes:     15,
		MinSeverity:                     "warning",
		EscalationEnabled:               true,
		EscalationTier2Count:            3,
		EscalationTier3Count:            5,
		EscalationWindowMinutes:         15,
		EventTypeOverrides:              make(map[string]interface{}),
	}
}

// getRelaxedDefaults returns relaxed preset defaults
func (s *NotificationThresholdService) getRelaxedDefaults() *NotificationThresholds {
	return &NotificationThresholds{
		PresetName:                      string(PresetRelaxed),
		AgentDisconnectThresholdSeconds: 300,
		AgentReconnectCooldownSeconds:   600,
		AgentFlapProtectionEnabled:      true,
		AgentFlapWindowSeconds:          600,
		AgentFlapThresholdCount:         5,
		VPNMetricsStaleThresholdSeconds: 300,
		VPNMetricsFailureCount:          5,
		VPNHighLatencyThresholdMs:       300,
		VPNPacketLossThresholdPercent:   15,
		CertWarningDays:                 14,
		CertCriticalDays:                3,
		CertCheckIntervalHours:          24,
		CPUWarningThresholdPercent:      95,
		CPUCriticalThresholdPercent:     98,
		MemoryWarningThresholdPercent:   95,
		MemoryCriticalThresholdPercent:  98,
		DiskWarningThresholdPercent:     90,
		DiskCriticalThresholdPercent:    98,
		BruteForceAttemptThreshold:      10,
		BruteForceWindowMinutes:         15,
		NotificationCooldownMinutes:     30,
		MinSeverity:                     "warning",
		EscalationEnabled:               true,
		EscalationTier2Count:            5,
		EscalationTier3Count:            8,
		EscalationWindowMinutes:         15,
		EventTypeOverrides:              make(map[string]interface{}),
	}
}

// getAggressiveDefaults returns aggressive preset defaults
func (s *NotificationThresholdService) getAggressiveDefaults() *NotificationThresholds {
	return &NotificationThresholds{
		PresetName:                      string(PresetAggressive),
		AgentDisconnectThresholdSeconds: 90,
		AgentReconnectCooldownSeconds:   120,
		AgentFlapProtectionEnabled:      true,
		AgentFlapWindowSeconds:          180,
		AgentFlapThresholdCount:         2,
		VPNMetricsStaleThresholdSeconds: 90,
		VPNMetricsFailureCount:          2,
		VPNHighLatencyThresholdMs:       100,
		VPNPacketLossThresholdPercent:   5,
		CertWarningDays:                 60,
		CertCriticalDays:                14,
		CertCheckIntervalHours:          12,
		CPUWarningThresholdPercent:      80,
		CPUCriticalThresholdPercent:     90,
		MemoryWarningThresholdPercent:   80,
		MemoryCriticalThresholdPercent:  90,
		DiskWarningThresholdPercent:     75,
		DiskCriticalThresholdPercent:    90,
		BruteForceAttemptThreshold:      3,
		BruteForceWindowMinutes:         10,
		NotificationCooldownMinutes:     5,
		MinSeverity:                     "info",
		EscalationEnabled:               true,
		EscalationTier2Count:            2,
		EscalationTier3Count:            3,
		EscalationWindowMinutes:         10,
		EventTypeOverrides:              make(map[string]interface{}),
	}
}

// FlappingDetector tracks state changes and detects flapping
type FlappingDetector struct {
	getDB            func() *sql.DB
	thresholdService *NotificationThresholdService
	mutex            sync.Mutex
}

// NewFlappingDetector creates a new flapping detector
func NewFlappingDetector(getDB func() *sql.DB, thresholdService *NotificationThresholdService) *FlappingDetector {
	return &FlappingDetector{
		getDB:            getDB,
		thresholdService: thresholdService,
	}
}

// RecordStateChange records a state change and returns whether notification should be suppressed
func (f *FlappingDetector) RecordStateChange(ctx context.Context, userID, sourceID, sourceType, eventType string) (suppressed bool, reason string, err error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	// Get user thresholds
	thresholds, err := f.thresholdService.GetThresholds(ctx, userID)
	if err != nil {
		return false, "", fmt.Errorf("failed to get thresholds: %w", err)
	}

	// Skip if flap protection is disabled
	if !thresholds.AgentFlapProtectionEnabled {
		return false, "", nil
	}

	db := f.getDB()
	now := time.Now()
	windowStart := now.Add(-time.Duration(thresholds.AgentFlapWindowSeconds) * time.Second)

	// Get or create flap tracker entry
	var state FlappingState
	var flapSuppressedUntil sql.NullTime

	err = db.QueryRowContext(ctx, `
		SELECT source_id, source_type, event_type, state_changes, first_change_at, last_change_at, is_flapping, flap_suppressed_until
		FROM notification_flap_tracker
		WHERE user_id = $1 AND source_id = $2 AND source_type = $3
	`, userID, sourceID, sourceType).Scan(
		&state.SourceID, &state.SourceType, &state.EventType,
		&state.StateChanges, &state.FirstChangeAt, &state.LastChangeAt,
		&state.IsFlapping, &flapSuppressedUntil,
	)

	if flapSuppressedUntil.Valid {
		state.FlapSuppressedUntil = &flapSuppressedUntil.Time
	}

	if err == sql.ErrNoRows {
		// Create new entry
		_, err = db.ExecContext(ctx, `
			INSERT INTO notification_flap_tracker (user_id, source_id, source_type, event_type, state_changes, first_change_at, last_change_at)
			VALUES ($1, $2, $3, $4, 1, $5, $5)
		`, userID, sourceID, sourceType, eventType, now)
		if err != nil {
			return false, "", fmt.Errorf("failed to create flap tracker: %w", err)
		}
		return false, "", nil
	}
	if err != nil {
		return false, "", fmt.Errorf("failed to get flap tracker: %w", err)
	}

	// Check if currently suppressed
	if state.FlapSuppressedUntil != nil && now.Before(*state.FlapSuppressedUntil) {
		return true, "flapping", nil
	}

	// Reset if outside window
	if state.FirstChangeAt.Before(windowStart) {
		_, err = db.ExecContext(ctx, `
			UPDATE notification_flap_tracker
			SET state_changes = 1, first_change_at = $3, last_change_at = $3, is_flapping = false, flap_suppressed_until = NULL
			WHERE user_id = $1 AND source_id = $2
		`, userID, sourceID, now)
		if err != nil {
			return false, "", fmt.Errorf("failed to reset flap tracker: %w", err)
		}
		return false, "", nil
	}

	// Increment state changes
	newCount := state.StateChanges + 1
	isFlapping := newCount >= thresholds.AgentFlapThresholdCount

	var suppressUntil *time.Time
	if isFlapping {
		// Suppress for the window duration
		t := now.Add(time.Duration(thresholds.AgentFlapWindowSeconds) * time.Second)
		suppressUntil = &t
	}

	_, err = db.ExecContext(ctx, `
		UPDATE notification_flap_tracker
		SET state_changes = $3, last_change_at = $4, is_flapping = $5, flap_suppressed_until = $6
		WHERE user_id = $1 AND source_id = $2
	`, userID, sourceID, newCount, now, isFlapping, suppressUntil)
	if err != nil {
		return false, "", fmt.Errorf("failed to update flap tracker: %w", err)
	}

	if isFlapping {
		return true, "flapping", nil
	}

	return false, "", nil
}

// ClearFlappingState clears the flapping state for a source
func (f *FlappingDetector) ClearFlappingState(ctx context.Context, userID, sourceID, sourceType string) error {
	db := f.getDB()
	_, err := db.ExecContext(ctx, `
		DELETE FROM notification_flap_tracker
		WHERE user_id = $1 AND source_id = $2 AND source_type = $3
	`, userID, sourceID, sourceType)
	return err
}

// ToHealthMonitorConfig converts NotificationThresholds to HealthMonitorConfig
func (t *NotificationThresholds) ToHealthMonitorConfig() HealthMonitorConfig {
	return HealthMonitorConfig{
		VPNMetricsCheckInterval:    30 * time.Second, // Fixed check interval
		VPNMetricsStaleThreshold:   time.Duration(t.VPNMetricsStaleThresholdSeconds) * time.Second,
		AgentCheckInterval:         30 * time.Second, // Fixed check interval
		AgentStaleThreshold:        time.Duration(t.AgentDisconnectThresholdSeconds) * time.Second,
		CertCheckInterval:          time.Duration(t.CertCheckIntervalHours) * time.Hour,
		CertWarningDays:            t.CertWarningDays,
		ResourceCheckInterval:      60 * time.Second, // Fixed check interval
		CPUWarningThreshold:        float64(t.CPUWarningThresholdPercent),
		MemoryWarningThreshold:     float64(t.MemoryWarningThresholdPercent),
		DiskWarningThreshold:       float64(t.DiskWarningThresholdPercent),
	}
}
