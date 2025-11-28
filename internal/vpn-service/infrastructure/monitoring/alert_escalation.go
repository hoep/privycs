package monitoring

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// AlertEscalationEngine handles alert escalation policies
type AlertEscalationEngine struct {
	policies                 map[string]*EscalationPolicy
	activeEscalations        map[string]*ActiveEscalation
	escalationsMux           sync.RWMutex
	handlerRegistry          map[string]AlertHandler
	defaultPolicy            *EscalationPolicy
	maxConcurrentEscalations int
}

// EscalationPolicy defines how alerts should be escalated
type EscalationPolicy struct {
	ID                string                `json:"id"`
	Name              string                `json:"name"`
	Description       string                `json:"description"`
	Conditions        *EscalationConditions `json:"conditions"`
	Levels            []*EscalationLevel    `json:"levels"`
	MaxEscalationTime time.Duration         `json:"max_escalation_time"`
	Enabled           bool                  `json:"enabled"`
	CreatedAt         time.Time             `json:"created_at"`
	UpdatedAt         time.Time             `json:"updated_at"`
}

// EscalationConditions defines when a policy should be triggered
type EscalationConditions struct {
	AlertTypes        []AlertType   `json:"alert_types"`
	MinSeverity       AlertSeverity `json:"min_severity"`
	Interfaces        []string      `json:"interfaces"`
	TimeWindow        time.Duration `json:"time_window"`
	AlertThreshold    int           `json:"alert_threshold"`
	BusinessHoursOnly bool          `json:"business_hours_only"`
}

// EscalationLevel represents a level in the escalation chain
type EscalationLevel struct {
	Level       int              `json:"level"`
	Name        string           `json:"name"`
	Delay       time.Duration    `json:"delay"`
	Handlers    []string         `json:"handlers"`
	RequireAck  bool             `json:"require_ack"`
	AckTimeout  time.Duration    `json:"ack_timeout"`
	AutoResolve bool             `json:"auto_resolve"`
	Conditions  *LevelConditions `json:"conditions,omitempty"`
}

// LevelConditions defines conditions for specific escalation levels
type LevelConditions struct {
	MinDuration      time.Duration `json:"min_duration"`
	AlertCount       int           `json:"alert_count"`
	SeverityIncrease bool          `json:"severity_increase"`
}

// ActiveEscalation represents an ongoing escalation
type ActiveEscalation struct {
	ID                string                 `json:"id"`
	PolicyID          string                 `json:"policy_id"`
	OriginalAlert     *HandshakeAlert        `json:"original_alert"`
	CurrentLevel      int                    `json:"current_level"`
	StartTime         time.Time              `json:"start_time"`
	LastEscalation    time.Time              `json:"last_escalation"`
	AcknowledgedBy    string                 `json:"acknowledged_by,omitempty"`
	AcknowledgedAt    time.Time              `json:"acknowledged_at,omitempty"`
	ResolvedAt        time.Time              `json:"resolved_at,omitempty"`
	Status            EscalationStatus       `json:"status"`
	RelatedAlerts     []*HandshakeAlert      `json:"related_alerts"`
	EscalationHistory []*EscalationEvent     `json:"escalation_history"`
	Metadata          map[string]interface{} `json:"metadata"`
}

// EscalationStatus represents the current status of an escalation
type EscalationStatus string

const (
	EscalationStatusActive       EscalationStatus = "active"
	EscalationStatusAcknowledged EscalationStatus = "acknowledged"
	EscalationStatusResolved     EscalationStatus = "resolved"
	EscalationStatusTimeout      EscalationStatus = "timeout"
	EscalationStatusCancelled    EscalationStatus = "cancelled"
)

// EscalationEvent records events in escalation history
type EscalationEvent struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     int                    `json:"level"`
	Action    string                 `json:"action"`
	HandlerID string                 `json:"handler_id,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	Success   bool                   `json:"success"`
	Error     string                 `json:"error,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// NewAlertEscalationEngine creates a new escalation engine
func NewAlertEscalationEngine(maxConcurrent int) *AlertEscalationEngine {
	return &AlertEscalationEngine{
		policies:                 make(map[string]*EscalationPolicy),
		activeEscalations:        make(map[string]*ActiveEscalation),
		handlerRegistry:          make(map[string]AlertHandler),
		maxConcurrentEscalations: maxConcurrent,
		defaultPolicy:            createDefaultEscalationPolicy(),
	}
}

// RegisterHandler registers an alert handler for escalations
func (e *AlertEscalationEngine) RegisterHandler(id string, handler AlertHandler) {
	e.handlerRegistry[id] = handler
	log.Printf("Registered escalation handler: %s", id)
}

// AddPolicy adds an escalation policy
func (e *AlertEscalationEngine) AddPolicy(policy *EscalationPolicy) error {
	if policy.ID == "" {
		return fmt.Errorf("policy ID cannot be empty")
	}

	if err := e.validatePolicy(policy); err != nil {
		return fmt.Errorf("invalid policy: %w", err)
	}

	e.escalationsMux.Lock()
	e.policies[policy.ID] = policy
	e.escalationsMux.Unlock()

	log.Printf("Added escalation policy: %s", policy.Name)
	return nil
}

// ProcessAlert processes an alert for escalation
func (e *AlertEscalationEngine) ProcessAlert(ctx context.Context, alert *HandshakeAlert) error {
	policy := e.findMatchingPolicy(alert)
	if policy == nil || !policy.Enabled {
		return nil // No escalation needed
	}

	// Check if we should escalate based on conditions
	if !e.shouldEscalate(alert, policy) {
		return nil
	}

	// Check concurrent escalation limit
	if len(e.activeEscalations) >= e.maxConcurrentEscalations {
		log.Printf("Max concurrent escalations reached, queuing alert")
		return nil
	}

	return e.startEscalation(ctx, alert, policy)
}

// startEscalation starts a new escalation
func (e *AlertEscalationEngine) startEscalation(ctx context.Context, alert *HandshakeAlert, policy *EscalationPolicy) error {
	escalation := &ActiveEscalation{
		ID:                e.generateEscalationID(),
		PolicyID:          policy.ID,
		OriginalAlert:     alert,
		CurrentLevel:      0,
		StartTime:         time.Now(),
		Status:            EscalationStatusActive,
		RelatedAlerts:     []*HandshakeAlert{alert},
		EscalationHistory: []*EscalationEvent{},
		Metadata:          make(map[string]interface{}),
	}

	e.escalationsMux.Lock()
	e.activeEscalations[escalation.ID] = escalation
	e.escalationsMux.Unlock()

	log.Printf("Started escalation %s for alert %s", escalation.ID, alert.Type)

	// Start escalation goroutine
	go e.runEscalation(ctx, escalation, policy)

	return nil
}

// runEscalation runs the escalation process
func (e *AlertEscalationEngine) runEscalation(ctx context.Context, escalation *ActiveEscalation, policy *EscalationPolicy) {
	defer e.cleanupEscalation(escalation.ID)

	for level := 0; level < len(policy.Levels); level++ {
		select {
		case <-ctx.Done():
			return
		default:
		}

		escalationLevel := policy.Levels[level]

		// Wait for delay before escalating to this level
		if escalationLevel.Delay > 0 && level > 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(escalationLevel.Delay):
			}
		}

		// Check if escalation was acknowledged or resolved
		if e.isEscalationComplete(escalation.ID) {
			return
		}

		// Update current level
		e.updateEscalationLevel(escalation.ID, level)

		// Execute handlers for this level
		if err := e.executeEscalationLevel(ctx, escalation, escalationLevel); err != nil {
			log.Printf("Failed to execute escalation level %d: %v", level, err)
			e.recordEscalationEvent(escalation.ID, level, "execution_failed", "", "", false, err.Error())
		}

		// If acknowledgment is required, wait for it
		if escalationLevel.RequireAck {
			if e.waitForAcknowledgment(ctx, escalation.ID, escalationLevel.AckTimeout) {
				log.Printf("Escalation %s acknowledged, stopping escalation", escalation.ID)
				return
			}
		}

		// Check for auto-resolution
		if escalationLevel.AutoResolve && e.shouldAutoResolve(escalation, escalationLevel) {
			e.resolveEscalation(escalation.ID, "auto-resolve")
			return
		}
	}

	// Max escalation reached
	e.recordEscalationEvent(escalation.ID, len(policy.Levels)-1, "max_escalation_reached", "", "", true, "")
	log.Printf("Max escalation reached for %s", escalation.ID)
}

// executeEscalationLevel executes all handlers for an escalation level
func (e *AlertEscalationEngine) executeEscalationLevel(ctx context.Context, escalation *ActiveEscalation, level *EscalationLevel) error {
	e.recordEscalationEvent(escalation.ID, level.Level, "level_started", "", "", true, "")

	var lastErr error
	successCount := 0

	for _, handlerID := range level.Handlers {
		handler, exists := e.handlerRegistry[handlerID]
		if !exists {
			err := fmt.Errorf("handler not found: %s", handlerID)
			e.recordEscalationEvent(escalation.ID, level.Level, "handler_not_found", handlerID, "", false, err.Error())
			lastErr = err
			continue
		}

		// Execute handler with timeout
		handlerCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := handler.HandleAlert(handlerCtx, escalation.OriginalAlert)
		cancel()

		if err != nil {
			e.recordEscalationEvent(escalation.ID, level.Level, "handler_failed", handlerID, "", false, err.Error())
			lastErr = err
		} else {
			e.recordEscalationEvent(escalation.ID, level.Level, "handler_success", handlerID, "", true, "")
			successCount++
		}
	}

	if successCount == 0 && lastErr != nil {
		return fmt.Errorf("all handlers failed for level %d: %w", level.Level, lastErr)
	}

	return nil
}

// AcknowledgeEscalation acknowledges an escalation
func (e *AlertEscalationEngine) AcknowledgeEscalation(escalationID, userID string) error {
	e.escalationsMux.Lock()
	defer e.escalationsMux.Unlock()

	escalation, exists := e.activeEscalations[escalationID]
	if !exists {
		return fmt.Errorf("escalation not found: %s", escalationID)
	}

	if escalation.Status != EscalationStatusActive {
		return fmt.Errorf("escalation is not active")
	}

	escalation.Status = EscalationStatusAcknowledged
	escalation.AcknowledgedBy = userID
	escalation.AcknowledgedAt = time.Now()

	e.recordEscalationEventUnsafe(escalationID, escalation.CurrentLevel, "acknowledged", "", userID, true, "")
	log.Printf("Escalation %s acknowledged by %s", escalationID, userID)

	return nil
}

// ResolveEscalation resolves an escalation
func (e *AlertEscalationEngine) resolveEscalation(escalationID, reason string) {
	e.escalationsMux.Lock()
	defer e.escalationsMux.Unlock()

	if escalation, exists := e.activeEscalations[escalationID]; exists {
		escalation.Status = EscalationStatusResolved
		escalation.ResolvedAt = time.Now()
		e.recordEscalationEventUnsafe(escalationID, escalation.CurrentLevel, "resolved", "", "", true, reason)
	}
}

// Helper methods
func (e *AlertEscalationEngine) findMatchingPolicy(alert *HandshakeAlert) *EscalationPolicy {
	e.escalationsMux.RLock()
	defer e.escalationsMux.RUnlock()

	for _, policy := range e.policies {
		if e.policyMatches(policy, alert) {
			return policy
		}
	}

	return e.defaultPolicy
}

func (e *AlertEscalationEngine) policyMatches(policy *EscalationPolicy, alert *HandshakeAlert) bool {
	conditions := policy.Conditions

	// Check alert types
	if len(conditions.AlertTypes) > 0 {
		found := false
		for _, alertType := range conditions.AlertTypes {
			if alertType == alert.Type {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check severity
	if !e.severityMeetsThreshold(alert.Severity, conditions.MinSeverity) {
		return false
	}

	// Check interfaces
	if len(conditions.Interfaces) > 0 {
		found := false
		for _, iface := range conditions.Interfaces {
			if iface == alert.InterfaceID || iface == "*" {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

func (e *AlertEscalationEngine) shouldEscalate(alert *HandshakeAlert, policy *EscalationPolicy) bool {
	// Check business hours if required
	if policy.Conditions.BusinessHoursOnly && !e.isBusinessHours() {
		return false
	}

	// Additional escalation logic would go here
	return true
}

func (e *AlertEscalationEngine) severityMeetsThreshold(alertSeverity, minSeverity AlertSeverity) bool {
	severityOrder := map[AlertSeverity]int{
		AlertSeverityInfo:     1,
		AlertSeverityWarning:  2,
		AlertSeverityCritical: 3,
	}

	return severityOrder[alertSeverity] >= severityOrder[minSeverity]
}

func (e *AlertEscalationEngine) isBusinessHours() bool {
	now := time.Now()
	hour := now.Hour()
	weekday := now.Weekday()

	// Business hours: 9 AM - 5 PM, Monday - Friday
	return weekday >= time.Monday && weekday <= time.Friday && hour >= 9 && hour < 17
}

func (e *AlertEscalationEngine) generateEscalationID() string {
	return fmt.Sprintf("esc_%d", time.Now().UnixNano())
}

func (e *AlertEscalationEngine) validatePolicy(policy *EscalationPolicy) error {
	if len(policy.Levels) == 0 {
		return fmt.Errorf("policy must have at least one escalation level")
	}

	for i, level := range policy.Levels {
		if level.Level != i {
			return fmt.Errorf("escalation level %d has incorrect level number", i)
		}
		if len(level.Handlers) == 0 {
			return fmt.Errorf("escalation level %d must have at least one handler", i)
		}
	}

	return nil
}

func (e *AlertEscalationEngine) isEscalationComplete(escalationID string) bool {
	e.escalationsMux.RLock()
	defer e.escalationsMux.RUnlock()

	if escalation, exists := e.activeEscalations[escalationID]; exists {
		return escalation.Status != EscalationStatusActive
	}
	return true
}

func (e *AlertEscalationEngine) updateEscalationLevel(escalationID string, level int) {
	e.escalationsMux.Lock()
	defer e.escalationsMux.Unlock()

	if escalation, exists := e.activeEscalations[escalationID]; exists {
		escalation.CurrentLevel = level
		escalation.LastEscalation = time.Now()
	}
}

func (e *AlertEscalationEngine) waitForAcknowledgment(ctx context.Context, escalationID string, timeout time.Duration) bool {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	deadline := time.Now().Add(timeout)

	for {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
			if time.Now().After(deadline) {
				return false
			}

			e.escalationsMux.RLock()
			escalation, exists := e.activeEscalations[escalationID]
			e.escalationsMux.RUnlock()

			if exists && escalation.Status == EscalationStatusAcknowledged {
				return true
			}
		}
	}
}

func (e *AlertEscalationEngine) shouldAutoResolve(escalation *ActiveEscalation, level *EscalationLevel) bool {
	// Implementation for auto-resolve logic
	return false
}

func (e *AlertEscalationEngine) recordEscalationEvent(escalationID string, level int, action, handlerID, userID string, success bool, errorMsg string) {
	e.escalationsMux.Lock()
	defer e.escalationsMux.Unlock()
	e.recordEscalationEventUnsafe(escalationID, level, action, handlerID, userID, success, errorMsg)
}

// recordEscalationEventUnsafe records an escalation event without acquiring the lock
// The caller MUST hold the escalationsMux lock when calling this method
func (e *AlertEscalationEngine) recordEscalationEventUnsafe(escalationID string, level int, action, handlerID, userID string, success bool, errorMsg string) {
	if escalation, exists := e.activeEscalations[escalationID]; exists {
		event := &EscalationEvent{
			Timestamp: time.Now(),
			Level:     level,
			Action:    action,
			HandlerID: handlerID,
			UserID:    userID,
			Success:   success,
			Error:     errorMsg,
		}
		escalation.EscalationHistory = append(escalation.EscalationHistory, event)
	}
}

func (e *AlertEscalationEngine) cleanupEscalation(escalationID string) {
	e.escalationsMux.Lock()
	delete(e.activeEscalations, escalationID)
	e.escalationsMux.Unlock()

	log.Printf("Cleaned up escalation: %s", escalationID)
}

func createDefaultEscalationPolicy() *EscalationPolicy {
	return &EscalationPolicy{
		ID:          "default",
		Name:        "Default Escalation Policy",
		Description: "Default escalation for critical alerts",
		Conditions: &EscalationConditions{
			MinSeverity: AlertSeverityCritical,
			AlertTypes:  []AlertType{AlertTypePeerDisconnected},
		},
		Levels: []*EscalationLevel{
			{
				Level:    0,
				Name:     "Immediate Notification",
				Delay:    0,
				Handlers: []string{"email", "slack"},
			},
			{
				Level:      1,
				Name:       "Escalation to Operations",
				Delay:      5 * time.Minute,
				Handlers:   []string{"webhook", "email"},
				RequireAck: true,
				AckTimeout: 15 * time.Minute,
			},
		},
		MaxEscalationTime: 1 * time.Hour,
		Enabled:           true,
	}
}
