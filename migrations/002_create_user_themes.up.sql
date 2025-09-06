-- Create user_themes table for theme management
-- ULTRATHINK: Separate service for user customization

CREATE TABLE IF NOT EXISTS user_themes (
    id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    light_theme JSONB NOT NULL,
    dark_theme JSONB NOT NULL,
    current_mode VARCHAR(10) NOT NULL DEFAULT 'light' CHECK (current_mode IN ('light', 'dark')),
    version INT NOT NULL DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Foreign key to users table
    CONSTRAINT fk_user_themes_user_id 
        FOREIGN KEY (user_id) 
        REFERENCES users(id) 
        ON DELETE CASCADE,
    
    -- Ensure one theme per user
    CONSTRAINT uk_user_themes_user_id UNIQUE (user_id)
);

-- Indexes for performance
CREATE INDEX idx_user_themes_user_id ON user_themes(user_id);
CREATE INDEX idx_user_themes_updated_at ON user_themes(updated_at DESC);

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_user_themes_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger to automatically update updated_at
CREATE TRIGGER user_themes_updated_at_trigger
    BEFORE UPDATE ON user_themes
    FOR EACH ROW
    EXECUTE FUNCTION update_user_themes_updated_at();

-- Comments for documentation
COMMENT ON TABLE user_themes IS 'Stores user theme preferences for UI customization';
COMMENT ON COLUMN user_themes.id IS 'Unique identifier for the theme record';
COMMENT ON COLUMN user_themes.user_id IS 'Reference to the user who owns this theme';
COMMENT ON COLUMN user_themes.light_theme IS 'JSON configuration for light theme';
COMMENT ON COLUMN user_themes.dark_theme IS 'JSON configuration for dark theme';
COMMENT ON COLUMN user_themes.current_mode IS 'Currently active theme mode (light or dark)';
COMMENT ON COLUMN user_themes.version IS 'Version number for optimistic locking';