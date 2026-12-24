package main

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// The channels as the delivery log stores them.
const (
	channelPushover = "pushover"
	channelEmail    = "email"
	channelTelegram = "telegram"
	channelWebhook  = "webhook"
)

const maxNotificationTitle = 255 // characters, width of the column

// deliver sends a notification and records the outcome. Pushover keeps the
// record itself, with the request number of its answer.
func (d *NotificationDispatcher) deliver(channel, userID string, event NotificationEvent, send func() error) error {
	err := send()
	reason := deliveryErrorText(err)
	if err != nil {
		logger.Error("Failed to send %s notification %q to user %s: %s", channel, event.Title, userID, reason)
	} else {
		logger.Info("%s notification sent to user %s: %s", channel, userID, event.Title)
	}
	if channel != channelPushover {
		d.recordDelivery(channel, userID, event, reason)
	}
	return err
}

func (d *NotificationDispatcher) recordDelivery(channel, userID string, event NotificationEvent, reason string) {
	if d.getDB == nil {
		return
	}
	db := d.getDB()
	if db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	title := event.Title
	if runes := []rune(title); len(runes) > maxNotificationTitle {
		title = string(runes[:maxNotificationTitle])
	}
	if err := repository.NewNotificationLogSQL(db).Insert(ctx, userID, channel, title, event.Message, reason); err != nil {
		logger.Warning("Failed to record the %s notification to user %s: %v", channel, userID, err)
	}
}

// deliveryErrorText is the reason of a failure without the address that was
// called: the one of Telegram holds the bot token, and that of a webhook is
// often a secret itself.
func deliveryErrorText(err error) string {
	if err == nil {
		return ""
	}
	text := err.Error()
	var urlErr *url.Error
	if errors.As(err, &urlErr) && urlErr.URL != "" {
		text = strings.ReplaceAll(text, urlErr.URL, "the address")
	}
	return text
}
