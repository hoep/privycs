-- The delivery log knew every channel except Telegram.
ALTER TABLE notification_logs DROP CONSTRAINT IF EXISTS notification_logs_channel_check;
ALTER TABLE notification_logs ADD CONSTRAINT notification_logs_channel_check
    CHECK (channel IN ('pushover', 'email', 'webhook', 'sms', 'telegram'));
