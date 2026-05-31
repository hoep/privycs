package repository

// NotificationRepository abstracts SQL access against the notification
// subsystem tables: notification_thresholds (DB values OVERRIDE code
// defaults -- see MEMORY.md notification section), notification_history,
// notification_subscribers, notification_cooldowns, pushover_subscribers.
//
// Phase 2.7 owns this migration. The flapping detector and per-event
// cooldown logic both read DB thresholds at runtime; methods that fetch
// thresholds MUST return a snapshot rather than a streaming row reader,
// so the caller can release the connection before the threshold check
// runs against per-event state.
//
// Empty in Phase 2.1; methods land per PR.
type NotificationRepository interface{}
