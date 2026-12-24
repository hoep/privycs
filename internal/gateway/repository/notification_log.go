package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// NotificationLogSQL reads and writes the delivery log of the notifications.
type NotificationLogSQL struct{ db *sql.DB }

// NewNotificationLogSQL creates the repository.
func NewNotificationLogSQL(db *sql.DB) *NotificationLogSQL { return &NotificationLogSQL{db: db} }

// NotificationDelivery is one attempt to send a notification to a user.
type NotificationDelivery struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	UserEmail string     `json:"user_email"`
	Channel   string     `json:"channel"`
	Title     string     `json:"title"`
	Message   string     `json:"message"`
	Status    string     `json:"status"`
	Error     string     `json:"error,omitempty"`
	CreatedAt *time.Time `json:"created_at"`
}

// NotificationDeliveryFilter selects deliveries; an empty text selects all.
type NotificationDeliveryFilter struct {
	Hours         int
	Channel       string
	Status        string
	Limit, Offset int
}

// Insert records the outcome of a delivery. An empty reason means it was sent.
func (r *NotificationLogSQL) Insert(ctx context.Context, userID, channel, title, message, reason string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO notification_logs (user_id, notification_type, channel, title, message, status, error_message, sent_at)
		VALUES ($1, 'push', $2, $3, $4,
		        CASE WHEN $5 = '' THEN 'sent' ELSE 'failed' END, NULLIF($5, ''), NOW())
	`, userID, channel, title, message, reason)
	return err
}

// List returns one page of the deliveries, newest first, and how many there are.
func (r *NotificationLogSQL) List(ctx context.Context, f NotificationDeliveryFilter) ([]NotificationDelivery, int, error) {
	const where = `
		FROM notification_logs l
		LEFT JOIN users u ON u.id = l.user_id
		WHERE l.created_at > NOW() - make_interval(hours => $1)
		  AND ($2 = '' OR l.channel = $2)
		  AND ($3 = '' OR l.status = $3)`
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*)`+where, f.Hours, f.Channel, f.Status).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count deliveries: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT l.id, l.user_id, COALESCE(u.email, ''), l.channel, l.title, l.message,
		       COALESCE(l.status, ''), COALESCE(l.error_message, ''), l.created_at`+where+`
		ORDER BY l.created_at DESC, l.id
		LIMIT $4 OFFSET $5`, f.Hours, f.Channel, f.Status, f.Limit, f.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list deliveries: %w", err)
	}
	defer func() { _ = rows.Close() }()

	deliveries := []NotificationDelivery{}
	for rows.Next() {
		var d NotificationDelivery
		var created sql.NullTime
		if err := rows.Scan(&d.ID, &d.UserID, &d.UserEmail, &d.Channel, &d.Title, &d.Message, &d.Status, &d.Error, &created); err != nil {
			return nil, 0, fmt.Errorf("failed to read a delivery: %w", err)
		}
		if created.Valid {
			d.CreatedAt = &created.Time
		}
		deliveries = append(deliveries, d)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("failed to list deliveries: %w", err)
	}
	return deliveries, total, nil
}
