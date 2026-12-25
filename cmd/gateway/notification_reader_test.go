package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
)

func readerEvent(reader *notificationReader) NotificationEvent {
	event := CreatePeerConnectedEvent("Laptop <1>", "wg0", "site-a", "key")
	event.Timestamp = time.Date(2026, 12, 25, 13, 5, 0, 0, time.UTC)
	event.reader = reader
	return event.translated()
}

func TestNotificationInTheLanguageOfTheReader(t *testing.T) {
	event := readerEvent(&notificationReader{language: "de", timezone: "Europe/Vienna", dateFormat: "auto", timeFormat: "auto"})
	html := renderNotificationEmailHTML(event, "https://vpn.example.com")
	for _, want := range []string{`<html lang="de">`, "ist online", "Laptop &lt;1&gt;", "25.12.2026 14:05:00 CET", "Schweregrad", "ERFOLG"} {
		if !strings.Contains(html, want) {
			t.Errorf("the e-mail lacks %q", want)
		}
	}
	if strings.Contains(html, "is online") || strings.Contains(html, "View in dashboard") {
		t.Error("English is left in the German e-mail")
	}
	if text := renderNotificationEmailText(event, ""); !strings.Contains(text, "Schweregrad: ERFOLG") {
		t.Errorf("plain text: %s", text)
	}
}

func TestNotificationWithoutReaderIsEnglish(t *testing.T) {
	event := readerEvent(nil)
	if html := renderNotificationEmailHTML(event, ""); !strings.Contains(html, "is online") || !strings.Contains(html, "Fri, 25 Dec 2026 13:05:00 UTC") {
		t.Error("the e-mail is not the English one")
	}
}

func TestNotificationTimeFollowsTheSettings(t *testing.T) {
	at := time.Date(2026, 12, 25, 13, 5, 0, 0, time.UTC)
	for want, r := range map[string]notificationReader{
		"2026-12-25 1:05:00 PM UTC":     {language: "de", timezone: "UTC", dateFormat: "YYYY-MM-DD", timeFormat: "12h"},
		"25/12/2026 13:05:00 UTC":       {language: "fr", timezone: "UTC", dateFormat: "auto", timeFormat: "24h"},
		"Fri, 25 Dec 2026 14:05:00 CET": {language: "en", timezone: "Europe/Vienna", dateFormat: "auto"},
		"12/25/2026 13:05:00 UTC":       {language: "en", timezone: "No/Where", dateFormat: "MM/DD/YYYY"},
	} {
		if got := r.time(at); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestDigestInTheLanguageOfTheReader(t *testing.T) {
	event := digestEvent("daily", []notificationDetailRow{{Label: "a", Value: "b"}}, 4, time.Now())
	event.reader = &notificationReader{language: "de"}
	event = event.translated()
	if strings.Contains(event.Title, "digest") || strings.Contains(event.Message, "notifications") || strings.Contains(event.Message, "listed here") {
		t.Errorf("not translated: %s / %s", event.Title, event.Message)
	}
}

func TestSettingsErrorNamesTheSetting(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		want   string
	}{
		{&pq.Error{Code: "23514", Constraint: "user_settings_language_check"}, http.StatusBadRequest, "'language'"},
		{&pq.Error{Code: "22001"}, http.StatusBadRequest, "invalid value"},
		{&pq.Error{Code: "57014"}, http.StatusInternalServerError, "Failed to update"},
		{errors.New("connection lost"), http.StatusInternalServerError, "Failed to update"},
	} {
		rec := httptest.NewRecorder()
		respondSettingsError(rec, tc.err)
		if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%v: %d %s", tc.err, rec.Code, rec.Body)
		}
	}
}

func TestPasswordWithACommonWordInIt(t *testing.T) {
	for password, valid := range map[string]bool{
		"kQ7#dbLw92!xRvEz":     true,  // random, "db" by chance
		"Mein-Tester7Ausflug!": true,  // a phrase with "test"
		"Password123!":         false, // little else
		"Privycs-2026!":        false,
		"Admin2026!Admin2026!": false,
		"PasswordAdmin1!":      false,
	} {
		if got := NewPasswordValidator().ValidatePassword(password); got.Valid != valid {
			t.Errorf("%s: valid = %v, errors %v", password, got.Valid, got.Errors)
		}
	}
}
