package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestDeliverRecordsEveryOutcome(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	d := &NotificationDispatcher{getDB: func() *sql.DB { return db }}
	event := NotificationEvent{Title: strings.Repeat("ä", 300), Message: "text"}
	title := strings.Repeat("ä", 255)

	mock.ExpectExec("INSERT INTO notification_logs").WithArgs("u1", "email", title, "text", "").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := d.deliver(channelEmail, "u1", event, func() error { return nil }); err != nil {
		t.Error(err)
	}
	mock.ExpectExec("INSERT INTO notification_logs").WithArgs("u1", "webhook", title, "text", "refused").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := d.deliver(channelWebhook, "u1", event, func() error { return errors.New("refused") }); err == nil {
		t.Error("the failure was lost")
	}
	// The Pushover service keeps the record itself.
	_ = d.deliver(channelPushover, "u1", event, func() error { return nil })
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestDeliveryErrorTextHidesTheAddress(t *testing.T) {
	err := fmt.Errorf("Telegram API request failed: %w",
		&url.Error{Op: "Post", URL: "https://api.example.org/botTOKEN/sendMessage", Err: errors.New("timeout")})
	if text := deliveryErrorText(err); strings.Contains(text, "TOKEN") || !strings.Contains(text, "timeout") {
		t.Errorf("text %q", text)
	}
}
