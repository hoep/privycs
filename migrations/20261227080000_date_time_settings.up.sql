-- Date format, time format and time zone had no effect until now. What is stored
-- is the old default, which would show every user the times in UTC. "auto" stands
-- for the format of the browser; the default time zone is Europe/Vienna.
ALTER TABLE user_settings DROP CONSTRAINT IF EXISTS user_settings_date_format_check;
ALTER TABLE user_settings DROP CONSTRAINT IF EXISTS user_settings_time_format_check;
ALTER TABLE user_settings ADD CONSTRAINT user_settings_date_format_check
    CHECK (date_format IN ('auto', 'YYYY-MM-DD', 'DD.MM.YYYY', 'DD/MM/YYYY', 'MM/DD/YYYY'));
ALTER TABLE user_settings ADD CONSTRAINT user_settings_time_format_check
    CHECK (time_format IN ('auto', '24h', '12h'));

ALTER TABLE user_settings ALTER COLUMN date_format SET DEFAULT 'auto';
ALTER TABLE user_settings ALTER COLUMN time_format SET DEFAULT 'auto';
ALTER TABLE user_settings ALTER COLUMN timezone SET DEFAULT 'Europe/Vienna';

UPDATE user_settings SET date_format = 'auto' WHERE date_format = 'YYYY-MM-DD' OR date_format IS NULL;
UPDATE user_settings SET time_format = 'auto' WHERE time_format = '24h' OR time_format IS NULL;
UPDATE user_settings SET timezone = 'Europe/Vienna' WHERE timezone = 'UTC' OR timezone IS NULL;
