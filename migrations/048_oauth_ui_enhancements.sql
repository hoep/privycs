-- OAuth UI Enhancements Migration
-- Adds button_opacity and icon_dark_url fields for better customization

-- Add button_opacity column (0-100 percentage)
ALTER TABLE oauth_providers
ADD COLUMN IF NOT EXISTS button_opacity INTEGER DEFAULT 100 CHECK (button_opacity >= 0 AND button_opacity <= 100);

-- Add icon_dark_url column for dark mode icons
ALTER TABLE oauth_providers
ADD COLUMN IF NOT EXISTS icon_dark_url VARCHAR(500);

-- Add comments for documentation
COMMENT ON COLUMN oauth_providers.button_opacity IS 'Button background opacity (0-100, where 100 is fully opaque)';
COMMENT ON COLUMN oauth_providers.icon_dark_url IS 'URL to provider icon for dark mode (optional, falls back to icon_url if not set)';

-- Update existing providers to have 100% opacity (fully opaque)
UPDATE oauth_providers SET button_opacity = 100 WHERE button_opacity IS NULL;
