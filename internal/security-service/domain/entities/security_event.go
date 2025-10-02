package entities

// This file has been refactored into multiple focused modules:
// - security_event_types.go: All type definitions (ThreatLevel, EventSource, EventTarget, EventContext, ThreatIndicators, SecurityEvent, AuditEntry, ExternalReference, NotificationLog)
// - security_event_constructor.go: NewSecurityEvent constructor function
// - security_event_lifecycle.go: Event lifecycle methods (Acknowledge, Assign, Resolve, Close, MarkFalsePositive)
// - security_event_operations.go: Event operations (SetTarget, SetContext, SetThreatIndicators, Add/Set methods, Validate, helpers)
// - security_event_utils.go: Validation and utility functions (validators, determiners, generators)
//
// All functionality has been preserved with 100% compatibility.
