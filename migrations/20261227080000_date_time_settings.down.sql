-- The time zones stay: a default cannot be told from a choice any more.
UPDATE user_settings SET date_format = 'YYYY-MM-DD' WHERE date_format IN ('auto', 'DD.MM.YYYY');
UPDATE user_settings SET time_format = '24h' WHERE time_format = 'auto';

ALTER TABLE user_settings DROP CONSTRAINT IF EXISTS user_settings_date_format_check;
ALTER TABLE user_settings DROP CONSTRAINT IF EXISTS user_settings_time_format_check;
ALTER TABLE user_settings ADD CONSTRAINT user_settings_date_format_check
    CHECK (date_format IN ('YYYY-MM-DD', 'DD/MM/YYYY', 'MM/DD/YYYY'));
ALTER TABLE user_settings ADD CONSTRAINT user_settings_time_format_check
    CHECK (time_format IN ('12h', '24h'));

ALTER TABLE user_settings ALTER COLUMN date_format SET DEFAULT 'YYYY-MM-DD';
ALTER TABLE user_settings ALTER COLUMN time_format SET DEFAULT '24h';
ALTER TABLE user_settings ALTER COLUMN timezone SET DEFAULT 'UTC';
