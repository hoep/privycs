package entities

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// EventType defines the type of endpoint history event
type EventType string

const (
	// EventActivated - Provider was activated
	EventActivated EventType = "activated"

	// EventDeactivated - Provider was deactivated
	EventDeactivated EventType = "deactivated"

	// EventHealthCheckFailed - Provider failed health check
	EventHealthCheckFailed EventType = "health_check_failed"

	// EventRotated - Provider was switched via automatic rotation
	EventRotated EventType = "rotated"

	// EventManualSwitch - Provider was manually switched
	EventManualSwitch EventType = "manual_switch"
)

// TriggerType defines what triggered the endpoint event
type TriggerType string

const (
	// TriggerManual - User-initiated action
	TriggerManual TriggerType = "manual"

	// TriggerAutomatic - Automatic system action
	TriggerAutomatic TriggerType = "automatic"

	// TriggerHealthCheck - Health check failure triggered action
	TriggerHealthCheck TriggerType = "health_check"

	// TriggerRotationSchedule - Scheduled rotation triggered action
	TriggerRotationSchedule TriggerType = "rotation_schedule"

	// TriggerAPI - API call triggered action
	TriggerAPI TriggerType = "api"
)

// EndpointHistory represents an audit trail entry for provider switches
type EndpointHistory struct {
	ID          uuid.UUID
	InterfaceID int
	ProviderID  *uuid.UUID

	// Event Information
	EventType   EventType
	TriggerType TriggerType

	// Provider Details (snapshot at time of event)
	ProviderName *string
	CountryCode  *string
	Endpoint     *string
	LatencyMs    *int

	// Event Timestamps
	ActivatedAt   *time.Time
	DeactivatedAt *time.Time
	CreatedAt     time.Time

	// Additional Context
	Metadata map[string]interface{}
}

// NewEndpointHistory creates a new endpoint history entry
func NewEndpointHistory(
	interfaceID int,
	providerID *uuid.UUID,
	eventType EventType,
	triggerType TriggerType,
) (*EndpointHistory, error) {
	if interfaceID <= 0 {
		return nil, fmt.Errorf("invalid interface_id")
	}
	if err := validateEventType(eventType); err != nil {
		return nil, err
	}
	if err := validateTriggerType(triggerType); err != nil {
		return nil, err
	}

	history := &EndpointHistory{
		ID:          uuid.New(),
		InterfaceID: interfaceID,
		ProviderID:  providerID,
		EventType:   eventType,
		TriggerType: triggerType,
		CreatedAt:   time.Now(),
		Metadata:    make(map[string]interface{}),
	}

	return history, nil
}

// Validate performs validation of the history entry
func (eh *EndpointHistory) Validate() error {
	if eh.InterfaceID <= 0 {
		return fmt.Errorf("invalid interface_id")
	}
	if err := validateEventType(eh.EventType); err != nil {
		return err
	}
	if err := validateTriggerType(eh.TriggerType); err != nil {
		return err
	}
	return nil
}

// SetProviderSnapshot captures provider details at time of event
func (eh *EndpointHistory) SetProviderSnapshot(
	name, countryCode, endpoint string,
	latencyMs int,
) {
	eh.ProviderName = &name
	eh.CountryCode = &countryCode
	eh.Endpoint = &endpoint
	eh.LatencyMs = &latencyMs
}

// SetProviderInfo sets provider info from pointers (convenience method)
func (eh *EndpointHistory) SetProviderInfo(
	name string,
	countryCode *string,
	endpoint string,
	latencyMs *int,
) {
	eh.ProviderName = &name
	eh.CountryCode = countryCode
	eh.Endpoint = &endpoint
	eh.LatencyMs = latencyMs
}

// MarkActivated sets activation timestamp
func (eh *EndpointHistory) MarkActivated() {
	now := time.Now()
	eh.ActivatedAt = &now
}

// MarkDeactivated sets deactivation timestamp
func (eh *EndpointHistory) MarkDeactivated() {
	now := time.Now()
	eh.DeactivatedAt = &now
}

// GetActiveDuration calculates how long provider was active
func (eh *EndpointHistory) GetActiveDuration() *time.Duration {
	if eh.ActivatedAt == nil || eh.DeactivatedAt == nil {
		return nil
	}
	duration := eh.DeactivatedAt.Sub(*eh.ActivatedAt)
	return &duration
}

// AddMetadata adds contextual information to the history entry
func (eh *EndpointHistory) AddMetadata(key string, value interface{}) {
	if eh.Metadata == nil {
		eh.Metadata = make(map[string]interface{})
	}
	eh.Metadata[key] = value
}

// validateEventType validates event type values
func validateEventType(et EventType) error {
	switch et {
	case EventActivated, EventDeactivated, EventHealthCheckFailed,
		EventRotated, EventManualSwitch:
		return nil
	default:
		return fmt.Errorf("invalid event_type: %s", et)
	}
}

// validateTriggerType validates trigger type values
func validateTriggerType(tt TriggerType) error {
	switch tt {
	case TriggerManual, TriggerAutomatic, TriggerHealthCheck,
		TriggerRotationSchedule, TriggerAPI:
		return nil
	default:
		return fmt.Errorf("invalid trigger_type: %s", tt)
	}
}
