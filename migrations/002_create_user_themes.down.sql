-- Drop user_themes table and related objects
DROP TRIGGER IF EXISTS user_themes_updated_at_trigger ON user_themes;
DROP FUNCTION IF EXISTS update_user_themes_updated_at();
DROP TABLE IF EXISTS user_themes;