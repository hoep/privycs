package use_cases

import (
	"context"
	"time"

	"github.com/hoep/privycs/worker-service/domain/entities"
)

// EventPublisher defines the contract for publishing domain events
type EventPublisher interface {
	Publish(ctx context.Context, eventType string, event interface{}) error
	PublishBatch(ctx context.Context, events []Event) error
	Subscribe(ctx context.Context, eventType string, handler EventHandler) error
	Unsubscribe(ctx context.Context, eventType string, handler EventHandler) error
}

// EventHandler defines the contract for handling events
type EventHandler interface {
	Handle(ctx context.Context, event Event) error
}

// Event represents a domain event
type Event struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Source    string                 `json:"source"`
	Data      interface{}            `json:"data"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// Validator defines the contract for request validation
type Validator interface {
	Validate(v interface{}) error
	ValidateStruct(v interface{}) []ValidationError
	ValidateField(value interface{}, tag string) error
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag,omitempty"`
	Value   string `json:"value,omitempty"`
	Message string `json:"message"`
}

// ValidationWarning represents a validation warning
type ValidationWarning struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Logger defines the contract for logging
type Logger interface {
	Debug(ctx context.Context, message string, fields map[string]interface{})
	Info(ctx context.Context, message string, fields map[string]interface{})
	Warn(ctx context.Context, message string, fields map[string]interface{})
	Error(ctx context.Context, message string, fields map[string]interface{})
	Fatal(ctx context.Context, message string, fields map[string]interface{})
}

// TimeProvider defines the contract for time operations
type TimeProvider interface {
	Now() time.Time
	UTC() time.Time
	Unix(sec int64, nsec int64) time.Time
	Parse(layout, value string) (time.Time, error)
	Format(t time.Time, layout string) string
}

// CronValidator defines the contract for cron expression validation
type CronValidator interface {
	Validate(expression string) error
	Parse(expression string) (CronSchedule, error)
	IsTooFrequent(expression string, threshold time.Duration) bool
	GetNextExecutions(expression string, count int) ([]time.Time, error)
	EstimateFrequency(expression string) (time.Duration, error)
}

// CronSchedule represents a parsed cron schedule
type CronSchedule interface {
	Next(t time.Time) time.Time
	String() string
}

// Encryptor defines the contract for encryption operations
type Encryptor interface {
	Encrypt(data []byte) ([]byte, error)
	Decrypt(encryptedData []byte) ([]byte, error)
	Hash(data []byte) ([]byte, error)
	GenerateKey() ([]byte, error)
}

// Notifier defines the contract for sending notifications
type Notifier interface {
	SendEmail(ctx context.Context, to, subject, body string) error
	SendSMS(ctx context.Context, to, message string) error
	SendSlackMessage(ctx context.Context, channel, message string) error
	SendWebhook(ctx context.Context, url string, payload interface{}) error
	SendPushNotification(ctx context.Context, deviceID, title, message string) error
}

// MetricsCollector defines the contract for collecting metrics
type MetricsCollector interface {
	Counter(name string, tags map[string]string) Counter
	Gauge(name string, tags map[string]string) Gauge
	Histogram(name string, tags map[string]string) Histogram
	Timer(name string, tags map[string]string) Timer
}

// Counter represents a counter metric
type Counter interface {
	Inc()
	Add(delta float64)
	Get() float64
}

// Gauge represents a gauge metric
type Gauge interface {
	Set(value float64)
	Add(delta float64)
	Sub(delta float64)
	Get() float64
}

// Histogram represents a histogram metric
type Histogram interface {
	Observe(value float64)
	GetCount() uint64
	GetSum() float64
	GetQuantile(q float64) float64
}

// Timer represents a timer metric
type Timer interface {
	Time(fn func())
	Start() TimerStop
	Record(duration time.Duration)
	GetMean() time.Duration
	GetP95() time.Duration
	GetP99() time.Duration
}

// TimerStop defines the contract for stopping a timer
type TimerStop interface {
	Stop()
}

// CircuitBreaker defines the contract for circuit breaker pattern
type CircuitBreaker interface {
	Execute(fn func() (interface{}, error)) (interface{}, error)
	IsOpen() bool
	IsHalfOpen() bool
	IsClosed() bool
	GetState() CircuitBreakerState
	GetMetrics() CircuitBreakerMetrics
}

// CircuitBreakerState represents the state of a circuit breaker
type CircuitBreakerState int

const (
	CircuitBreakerClosed CircuitBreakerState = iota
	CircuitBreakerOpen
	CircuitBreakerHalfOpen
)

// CircuitBreakerMetrics contains metrics for a circuit breaker
type CircuitBreakerMetrics struct {
	Requests            uint64
	Successes           uint64
	Failures            uint64
	Rejections          uint64
	Timeouts            uint64
	ConsecutiveFailures uint64
	LastFailureTime     time.Time
}

// RateLimiter defines the contract for rate limiting
type RateLimiter interface {
	Allow() bool
	AllowN(n int) bool
	Reserve() Reservation
	ReserveN(n int) Reservation
	Wait(ctx context.Context) error
	WaitN(ctx context.Context, n int) error
}

// Reservation represents a rate limiter reservation
type Reservation interface {
	OK() bool
	Delay() time.Duration
	Cancel()
}

// Cache defines the contract for caching operations
type Cache interface {
	Get(ctx context.Context, key string) (interface{}, error)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) bool
	Clear(ctx context.Context) error
	GetMultiple(ctx context.Context, keys []string) (map[string]interface{}, error)
	SetMultiple(ctx context.Context, items map[string]interface{}, expiration time.Duration) error
}

// DistributedLock defines the contract for distributed locking
type DistributedLock interface {
	Acquire(ctx context.Context, key string, ttl time.Duration) (Lock, error)
	Release(ctx context.Context, lock Lock) error
	Extend(ctx context.Context, lock Lock, ttl time.Duration) error
	IsLocked(ctx context.Context, key string) bool
}

// Lock represents a distributed lock
type Lock interface {
	Key() string
	Token() string
	TTL() time.Duration
	AcquiredAt() time.Time
	IsExpired() bool
}

// MessageQueue defines the contract for message queue operations
type MessageQueue interface {
	Publish(ctx context.Context, topic string, message interface{}) error
	Subscribe(ctx context.Context, topic string, handler MessageHandler) error
	Unsubscribe(ctx context.Context, topic string, handler MessageHandler) error
	CreateTopic(ctx context.Context, topic string) error
	DeleteTopic(ctx context.Context, topic string) error
	ListTopics(ctx context.Context) ([]string, error)
}

// MessageHandler defines the contract for handling messages
type MessageHandler interface {
	Handle(ctx context.Context, message Message) error
}

// Message represents a message in the queue
type Message struct {
	ID        string            `json:"id"`
	Topic     string            `json:"topic"`
	Data      []byte            `json:"data"`
	Headers   map[string]string `json:"headers,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}

// HealthChecker defines the contract for health checking
type HealthChecker interface {
	CheckHealth(ctx context.Context) HealthStatus
	RegisterCheck(name string, check HealthCheck)
	UnregisterCheck(name string)
	GetChecks() map[string]HealthCheck
}

// HealthCheck defines a single health check
type HealthCheck interface {
	Check(ctx context.Context) HealthCheckResult
	Name() string
	Timeout() time.Duration
}

// HealthStatus represents the overall health status
type HealthStatus struct {
	Status  string                       `json:"status"`
	Checks  map[string]HealthCheckResult `json:"checks"`
	Details map[string]interface{}       `json:"details,omitempty"`
}

// HealthCheckResult represents the result of a health check
type HealthCheckResult struct {
	Status  string                 `json:"status"`
	Message string                 `json:"message,omitempty"`
	Details map[string]interface{} `json:"details,omitempty"`
	Error   error                  `json:"error,omitempty"`
	Latency time.Duration          `json:"latency"`
}

// ConfigManager defines the contract for configuration management
type ConfigManager interface {
	Get(key string) interface{}
	GetString(key string) string
	GetInt(key string) int
	GetBool(key string) bool
	GetDuration(key string) time.Duration
	Set(key string, value interface{})
	Watch(key string, callback func(interface{}))
	Reload() error
}

// SecretManager defines the contract for secret management
type SecretManager interface {
	GetSecret(ctx context.Context, name string) ([]byte, error)
	SetSecret(ctx context.Context, name string, value []byte) error
	DeleteSecret(ctx context.Context, name string) error
	ListSecrets(ctx context.Context) ([]string, error)
	RotateSecret(ctx context.Context, name string) error
}

// Tracer defines the contract for distributed tracing
type Tracer interface {
	StartSpan(ctx context.Context, operationName string) (Span, context.Context)
	InjectHeaders(span Span, headers map[string]string)
	ExtractHeaders(headers map[string]string) (SpanContext, error)
}

// Span represents a tracing span
type Span interface {
	SetTag(key string, value interface{})
	SetBaggageItem(key string, value string)
	GetBaggageItem(key string) string
	LogFields(fields ...LogField)
	Finish()
	Context() SpanContext
}

// SpanContext represents a span context
type SpanContext interface {
	TraceID() string
	SpanID() string
}

// LogField represents a log field in tracing
type LogField struct {
	Key   string
	Value interface{}
}

// Serializer defines the contract for serialization
type Serializer interface {
	Serialize(v interface{}) ([]byte, error)
	Deserialize(data []byte, v interface{}) error
	ContentType() string
}

// Compressor defines the contract for compression
type Compressor interface {
	Compress(data []byte) ([]byte, error)
	Decompress(data []byte) ([]byte, error)
	Algorithm() string
}

// Domain Events

// JobCreatedEvent represents a job created event
type JobCreatedEvent struct {
	JobID     entities.JobID       `json:"job_id"`
	Type      entities.JobType     `json:"type"`
	QueueName string               `json:"queue_name"`
	Priority  entities.JobPriority `json:"priority"`
	CreatedBy string               `json:"created_by"`
	CreatedAt time.Time            `json:"created_at"`
}

// JobStartedEvent represents a job started event
type JobStartedEvent struct {
	JobID     entities.JobID `json:"job_id"`
	WorkerID  string         `json:"worker_id"`
	StartedAt time.Time      `json:"started_at"`
	Attempt   int            `json:"attempt"`
}

// JobCompletedEvent represents a job completed event
type JobCompletedEvent struct {
	JobID       entities.JobID        `json:"job_id"`
	WorkerID    string                `json:"worker_id"`
	CompletedAt time.Time             `json:"completed_at"`
	Duration    time.Duration         `json:"duration"`
	Success     bool                  `json:"success"`
	ResultID    *entities.JobResultID `json:"result_id,omitempty"`
}

// JobFailedEvent represents a job failed event
type JobFailedEvent struct {
	JobID        entities.JobID        `json:"job_id"`
	WorkerID     string                `json:"worker_id"`
	FailedAt     time.Time             `json:"failed_at"`
	Duration     time.Duration         `json:"duration"`
	ErrorMessage string                `json:"error_message"`
	ErrorCode    string                `json:"error_code"`
	WillRetry    bool                  `json:"will_retry"`
	Attempt      int                   `json:"attempt"`
	ResultID     *entities.JobResultID `json:"result_id,omitempty"`
}

// JobRetryEvent represents a job retry event
type JobRetryEvent struct {
	JobID      entities.JobID `json:"job_id"`
	Attempt    int            `json:"attempt"`
	DelayUntil *time.Time     `json:"delay_until,omitempty"`
}

// JobUpdatedEvent represents a job updated event
type JobUpdatedEvent struct {
	JobID     entities.JobID         `json:"job_id"`
	UpdatedBy string                 `json:"updated_by"`
	UpdatedAt time.Time              `json:"updated_at"`
	Changes   map[string]interface{} `json:"changes"`
}

// ScheduleCreatedEvent represents a schedule created event
type ScheduleCreatedEvent struct {
	ScheduleID entities.ScheduleID   `json:"schedule_id"`
	Name       string                `json:"name"`
	Type       entities.ScheduleType `json:"type"`
	JobType    entities.JobType      `json:"job_type"`
	CreatedBy  string                `json:"created_by"`
	CreatedAt  time.Time             `json:"created_at"`
	NextRun    *time.Time            `json:"next_run,omitempty"`
}

// ScheduleActivatedEvent represents a schedule activated event
type ScheduleActivatedEvent struct {
	ScheduleID  entities.ScheduleID `json:"schedule_id"`
	ActivatedBy string              `json:"activated_by"`
	ActivatedAt time.Time           `json:"activated_at"`
	NextRun     *time.Time          `json:"next_run,omitempty"`
}

// ScheduleExecutedEvent represents a schedule executed event
type ScheduleExecutedEvent struct {
	ScheduleID entities.ScheduleID `json:"schedule_id"`
	JobID      entities.JobID      `json:"job_id"`
	ExecutedAt time.Time           `json:"executed_at"`
	ExecutedBy string              `json:"executed_by"`
	Success    bool                `json:"success"`
	NextRun    *time.Time          `json:"next_run,omitempty"`
}
