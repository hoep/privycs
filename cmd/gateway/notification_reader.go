package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	_ "time/tzdata" // for hosts without a time zone database

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/texts"
	"github.com/hoep/privycs/pkg/logger"
)

// notificationReader is how a user reads: the language and the form of dates
// from the user settings. Without one, texts are English and times those of
// the gateway.
type notificationReader struct {
	language, timezone, dateFormat, timeFormat string
}

// loadNotificationReader returns the reader with the user ID or e-mail address,
// nil if the settings cannot be read: a notification goes out in any case.
func loadNotificationReader(ctx context.Context, db *sql.DB, userIDOrEmail string) *notificationReader {
	if db == nil {
		return nil
	}
	var r notificationReader
	err := repository.NewNotificationDispatcherSQL(db).GetReaderRow(ctx, userIDOrEmail).Scan(&r.language, &r.timezone, &r.dateFormat, &r.timeFormat)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			logger.Warning("Failed to read the language of a user, writing in English: %v", err)
		}
		return nil
	}
	return &r
}

// t translates a text of the server.
func (r *notificationReader) t(text string) string {
	if r == nil {
		return text
	}
	return texts.Translate(r.language, text)
}

func (r *notificationReader) htmlLanguage() string {
	if r == nil || r.language == "" {
		return "en"
	}
	return r.language
}

// severity returns the label of a severity in capitals.
func (r *notificationReader) severity(severity NotificationSeverity) string {
	return strings.ToUpper(r.t(strings.ToLower(notificationSeverityLabel(severity))))
}

// time writes a time the way the console shows it to the user.
func (r *notificationReader) time(at time.Time) string {
	if r == nil {
		return at.Format(time.RFC1123)
	}
	if zone, err := time.LoadLocation(r.timezone); err == nil && r.timezone != "" {
		at = at.In(zone)
	}
	date := map[string]string{
		"YYYY-MM-DD": "2006-01-02", "DD.MM.YYYY": "02.01.2006", "DD/MM/YYYY": "02/01/2006", "MM/DD/YYYY": "01/02/2006",
	}[r.dateFormat]
	if date == "" {
		switch r.htmlLanguage() {
		case "en":
			date = "Mon, 02 Jan 2006"
		case "de":
			date = "02.01.2006"
		default:
			date = "02/01/2006"
		}
	}
	clock := "15:04:05"
	if r.timeFormat == "12h" {
		clock = "3:04:05 PM"
	}
	return at.Format(date + " " + clock + " MST")
}

// translated returns the event in the language of its reader.
func (e NotificationEvent) translated() NotificationEvent {
	if e.reader != nil {
		e.Title, e.Message = e.reader.t(e.Title), e.reader.t(e.Message)
	}
	return e
}
