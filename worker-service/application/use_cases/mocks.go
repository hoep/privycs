package use_cases

import (
	"context"
	"fmt"
	"time"
)

// Mock Implementations for Testing

// MockEventPublisher provides a mock implementation of EventPublisher
type MockEventPublisher struct {
	events []Event
}

func NewMockEventPublisher() *MockEventPublisher {
	return &MockEventPublisher{
		events: make([]Event, 0),
	}
}

func (m *MockEventPublisher) Publish(ctx context.Context, eventType string, event interface{}) error {
	m.events = append(m.events, Event{
		Type:      eventType,
		Data:      event,
		Timestamp: time.Now(),
	})
	return nil
}

func (m *MockEventPublisher) PublishBatch(ctx context.Context, events []Event) error {
	m.events = append(m.events, events...)
	return nil
}

func (m *MockEventPublisher) Subscribe(ctx context.Context, eventType string, handler EventHandler) error {
	return nil
}

func (m *MockEventPublisher) Unsubscribe(ctx context.Context, eventType string, handler EventHandler) error {
	return nil
}

func (m *MockEventPublisher) GetEvents() []Event {
	return m.events
}

func (m *MockEventPublisher) Clear() {
	m.events = make([]Event, 0)
}

// MockValidator provides a mock implementation of Validator
type MockValidator struct{}

func NewMockValidator() *MockValidator {
	return &MockValidator{}
}

func (m *MockValidator) Validate(v interface{}) error {
	return nil
}

func (m *MockValidator) ValidateStruct(v interface{}) []ValidationError {
	return nil
}

func (m *MockValidator) ValidateField(value interface{}, tag string) error {
	return nil
}

// MockLogger provides a mock implementation of Logger
type MockLogger struct {
	logs []LogEntry
}

type LogEntry struct {
	Level   string                 `json:"level"`
	Message string                 `json:"message"`
	Fields  map[string]interface{} `json:"fields"`
	Time    time.Time              `json:"time"`
}

func NewMockLogger() *MockLogger {
	return &MockLogger{
		logs: make([]LogEntry, 0),
	}
}

func (m *MockLogger) Debug(ctx context.Context, message string, fields map[string]interface{}) {
	m.logs = append(m.logs, LogEntry{
		Level:   "debug",
		Message: message,
		Fields:  fields,
		Time:    time.Now(),
	})
}

func (m *MockLogger) Info(ctx context.Context, message string, fields map[string]interface{}) {
	m.logs = append(m.logs, LogEntry{
		Level:   "info",
		Message: message,
		Fields:  fields,
		Time:    time.Now(),
	})
}

func (m *MockLogger) Warn(ctx context.Context, message string, fields map[string]interface{}) {
	m.logs = append(m.logs, LogEntry{
		Level:   "warn",
		Message: message,
		Fields:  fields,
		Time:    time.Now(),
	})
}

func (m *MockLogger) Error(ctx context.Context, message string, fields map[string]interface{}) {
	m.logs = append(m.logs, LogEntry{
		Level:   "error",
		Message: message,
		Fields:  fields,
		Time:    time.Now(),
	})
}

func (m *MockLogger) Fatal(ctx context.Context, message string, fields map[string]interface{}) {
	m.logs = append(m.logs, LogEntry{
		Level:   "fatal",
		Message: message,
		Fields:  fields,
		Time:    time.Now(),
	})
}

func (m *MockLogger) GetLogs() []LogEntry {
	return m.logs
}

func (m *MockLogger) Clear() {
	m.logs = make([]LogEntry, 0)
}

// MockTimeProvider provides a mock implementation of TimeProvider
type MockTimeProvider struct {
	currentTime time.Time
}

func NewMockTimeProvider(t time.Time) *MockTimeProvider {
	return &MockTimeProvider{
		currentTime: t,
	}
}

func (m *MockTimeProvider) Now() time.Time {
	return m.currentTime
}

func (m *MockTimeProvider) UTC() time.Time {
	return m.currentTime.UTC()
}

func (m *MockTimeProvider) Unix(sec int64, nsec int64) time.Time {
	return time.Unix(sec, nsec)
}

func (m *MockTimeProvider) Parse(layout, value string) (time.Time, error) {
	return time.Parse(layout, value)
}

func (m *MockTimeProvider) Format(t time.Time, layout string) string {
	return t.Format(layout)
}

func (m *MockTimeProvider) SetTime(t time.Time) {
	m.currentTime = t
}

func (m *MockTimeProvider) Advance(d time.Duration) {
	m.currentTime = m.currentTime.Add(d)
}

// MockCronValidator provides a mock implementation of CronValidator
type MockCronValidator struct{}

func NewMockCronValidator() *MockCronValidator {
	return &MockCronValidator{}
}

func (m *MockCronValidator) Validate(expression string) error {
	if expression == "" {
		return fmt.Errorf("empty cron expression")
	}
	return nil
}

func (m *MockCronValidator) Parse(expression string) (CronSchedule, error) {
	return nil, nil
}

func (m *MockCronValidator) IsTooFrequent(expression string, threshold time.Duration) bool {
	return false
}

func (m *MockCronValidator) GetNextExecutions(expression string, count int) ([]time.Time, error) {
	return make([]time.Time, count), nil
}

func (m *MockCronValidator) EstimateFrequency(expression string) (time.Duration, error) {
	return time.Hour, nil
}
