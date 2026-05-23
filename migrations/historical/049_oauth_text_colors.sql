-- Migration 049: Add OAuth Provider Text Colors for Light/Dark Mode
-- This migration adds button_text_color and button_text_color_dark fields
-- to allow customization of text color for both light and dark themes

-- Add text color columns
ALTER TABLE oauth_providers
ADD COLUMN IF NOT EXISTS button_text_color VARCHAR(7) DEFAULT '#000000';

ALTER TABLE oauth_providers
ADD COLUMN IF NOT EXISTS button_text_color_dark VARCHAR(7) DEFAULT '#FFFFFF';

-- Add comments for documentation
COMMENT ON COLUMN oauth_providers.button_text_color IS 'Button text color for light mode (hex format, e.g., #000000)';
COMMENT ON COLUMN oauth_providers.button_text_color_dark IS 'Button text color for dark mode (hex format, e.g., #FFFFFF)';

-- Set default values for existing providers based on their button colors
-- Light backgrounds get dark text, dark backgrounds get light text
UPDATE oauth_providers
SET button_text_color = '#FFFFFF',
    button_text_color_dark = '#FFFFFF'
WHERE button_color IN ('#24292e', '#000000', '#5865F2', '#333333'); -- Dark backgrounds

UPDATE oauth_providers
SET button_text_color = '#000000',
    button_text_color_dark = '#000000'
WHERE button_color IN ('#FFFFFF', '#4285F4', '#FC6D26', '#fd4b2d'); -- Light backgrounds

-- Handle NULL or default black buttons
UPDATE oauth_providers
SET button_text_color = '#FFFFFF',
    button_text_color_dark = '#FFFFFF'
WHERE button_text_color IS NULL;
