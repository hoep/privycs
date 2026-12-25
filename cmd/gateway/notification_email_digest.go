package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// E-mail digests: a user who chose "hourly", "daily" or "weekly" gets the
// system alerts of that period in one e-mail. Critical alerts, their
// all-clears and notices about the user's own account are sent at once.

const (
	emailDigestCheckInterval = time.Minute
	emailDigestHour          = 8 // daily and weekly digests, gateway time
	emailDigestMaxEntries    = 100
	emailDigestLastRunKey    = "notifications.email_digest_last_run"
)

// inDigest reports whether the event waits for the user's next digest.
func (d *NotificationDispatcher) inDigest(user UserNotificationPrefs, event NotificationEvent) bool {
	switch user.EmailFrequency {
	case "hourly", "daily", "weekly":
	default:
		return false
	}
	if event.accountNotice() || event.Severity == SeverityCritical {
		return false
	}
	return !isPairedRecoveryEvent(event.Type) || !d.alarms.owed(d.getCooldownKey(event), user.UserID, "email")
}

// digestPeriod returns the latest completed period of the frequency.
func digestPeriod(frequency string, now time.Time) (from, to time.Time) {
	switch frequency {
	case "hourly":
		to = time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 0, 0, 0, now.Location())
		return to.Add(-time.Hour), to
	case "daily", "weekly":
		to = time.Date(now.Year(), now.Month(), now.Day(), emailDigestHour, 0, 0, 0, now.Location())
		if to.After(now) {
			to = to.AddDate(0, 0, -1)
		}
		if frequency == "daily" {
			return to.AddDate(0, 0, -1), to
		}
		for to.Weekday() != time.Monday {
			to = to.AddDate(0, 0, -1)
		}
		return to.AddDate(0, 0, -7), to
	}
	return time.Time{}, time.Time{}
}

// runEmailDigests sends the digests at the end of their period.
func (d *NotificationDispatcher) runEmailDigests() {
	defer d.wg.Done()
	ticker := time.NewTicker(emailDigestCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-d.shutdown:
			return
		case <-ticker.C:
			if err := d.sendDueEmailDigests(time.Now()); err != nil {
				logger.Error("Failed to send the e-mail digests, trying again in a minute: %v", err)
			}
		}
	}
}

// sendDueEmailDigests sends every digest whose period ended since the last run.
// The time of the last run is stored, so a restart neither skips nor repeats one.
func (d *NotificationDispatcher) sendDueEmailDigests(now time.Time) error {
	db := d.getDB()
	if db == nil {
		return errors.New("no database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	state := repository.NewSystemConfigKVSQL(db)
	var stored string
	err := state.GetValueRow(ctx, emailDigestLastRunKey).Scan(&stored)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	last, parseErr := time.Parse(time.RFC3339, stored)

	users, err := d.getUsersToNotify(NotificationEvent{})
	if err != nil {
		return err
	}
	type digest struct {
		user UserNotificationPrefs
		rows []notificationDetailRow
		more int
	}
	var due []digest
	for _, user := range users {
		from, to := digestPeriod(user.EmailFrequency, now)
		// The very first run only remembers the time.
		if parseErr != nil || !user.EmailEnabled || user.Email == "" || !to.After(last) {
			continue
		}
		rows, more, err := digestEntries(ctx, db, user, from, to)
		if err != nil {
			return err
		}
		if len(rows) > 0 {
			due = append(due, digest{user, rows, more})
		}
	}
	// Stored before sending: failing e-mail must not repeat a digest every minute.
	if err := state.UpsertValue(ctx, emailDigestLastRunKey, now.Format(time.RFC3339)); err != nil {
		return err
	}
	for _, entry := range due {
		event := digestEvent(entry.user.EmailFrequency, entry.rows, entry.more, now)
		event.reader = &entry.user.Reader
		_ = d.deliver(channelEmail, entry.user.UserID, event, func() error { return d.deliverEmail(entry.user, event) })
	}
	return nil
}

// digestEntries lists the alerts of the period in the categories the user gets
// by e-mail, oldest first, and how many did not fit.
func digestEntries(ctx context.Context, db *sql.DB, user UserNotificationPrefs, from, to time.Time) (entries []notificationDetailRow, more int, err error) {
	rows, err := db.QueryContext(ctx, `
		SELECT created_at, severity, COALESCE(category, ''), title, COALESCE(message, '')
		FROM system_alerts_history
		WHERE created_at >= $1 AND created_at < $2
		  AND resolution_method = 'notification_dispatched'
		  AND severity <> 'critical' AND metadata->'account_notice' IS NULL
		ORDER BY created_at`, from, to)
	err = readRows(rows, err, func() error {
		var at time.Time
		var severity, category, title, message string
		if err := rows.Scan(&at, &severity, &category, &title, &message); err != nil {
			return err
		}
		if !user.Categories["email_"+category] {
			return nil
		}
		if len(entries) == emailDigestMaxEntries {
			more++
			return nil
		}
		entries = append(entries, notificationDetailRow{
			Label: user.Reader.time(at) + " " + user.Reader.severity(NotificationSeverity(severity)),
			Value: user.Reader.t(title) + " - " + user.Reader.t(message),
		})
		return nil
	})
	return entries, more, err
}

// digestEvent is the digest in the form the e-mail renderer takes.
func digestEvent(frequency string, entries []notificationDetailRow, more int, now time.Time) NotificationEvent {
	message := fmt.Sprintf("%d notifications since the last digest.", len(entries)+more)
	if len(entries)+more == 1 {
		message = "One notification since the last digest."
	}
	if more > 0 {
		message = fmt.Sprintf("%s The first %d are listed here.", message, len(entries))
	}
	names := map[string]string{"hourly": "Hourly digest", "daily": "Daily digest", "weekly": "Weekly digest"}
	return NotificationEvent{Severity: SeverityInfo, Title: names[frequency], Message: message, Timestamp: now, details: entries}
}
