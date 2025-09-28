-- OAuth Provider System Migration
-- Creates tables for OAuth identity provider configuration and user account linking

-- OAuth Providers Configuration Table
CREATE TABLE oauth_providers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE, -- Display name (e.g., "Google", "Microsoft")
    provider_type VARCHAR(50) NOT NULL, -- Provider type (google, microsoft, github, gitlab, custom)
    client_id VARCHAR(255) NOT NULL,
    client_secret_encrypted TEXT NOT NULL, -- AES-256-GCM encrypted
    encryption_key_id VARCHAR(100) NOT NULL, -- Key ID for decryption
    
    -- OAuth Endpoints
    auth_url VARCHAR(500) NOT NULL, -- Authorization endpoint
    token_url VARCHAR(500) NOT NULL, -- Token endpoint
    user_info_url VARCHAR(500) NOT NULL, -- User info endpoint
    
    -- OAuth Configuration
    scopes TEXT NOT NULL, -- JSON array of requested scopes
    additional_params TEXT, -- JSON object for additional OAuth parameters
    
    -- UI Configuration
    button_text VARCHAR(100) NOT NULL, -- Button text (e.g., "Sign in with Google")
    button_color VARCHAR(7) DEFAULT '#000000', -- Hex color for button
    icon_url VARCHAR(500), -- URL to provider icon
    display_order INTEGER DEFAULT 0, -- Display order on login page
    
    -- Feature Flags
    enabled BOOLEAN DEFAULT true,
    allow_registration BOOLEAN DEFAULT true, -- Allow new user registration via this provider
    auto_link_accounts BOOLEAN DEFAULT false, -- Auto-link accounts with same email
    require_email_verification BOOLEAN DEFAULT true,
    
    -- Security Settings
    pkce_enabled BOOLEAN DEFAULT true, -- Use PKCE for security
    state_verification BOOLEAN DEFAULT true, -- Verify state parameter
    
    -- Metadata
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID REFERENCES users(id),
    updated_by UUID REFERENCES users(id)
);

-- User OAuth Accounts Linking Table
CREATE TABLE user_oauth_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider_id UUID NOT NULL REFERENCES oauth_providers(id) ON DELETE CASCADE,
    
    -- OAuth Account Information
    provider_user_id VARCHAR(255) NOT NULL, -- User ID from OAuth provider
    provider_username VARCHAR(255), -- Username from provider (if available)
    provider_email VARCHAR(255), -- Email from provider
    provider_display_name VARCHAR(255), -- Display name from provider
    provider_avatar_url VARCHAR(500), -- Avatar URL from provider
    
    -- OAuth Tokens (encrypted)
    access_token_encrypted TEXT, -- AES-256-GCM encrypted access token
    refresh_token_encrypted TEXT, -- AES-256-GCM encrypted refresh token
    token_expires_at TIMESTAMPTZ, -- Access token expiration
    encryption_key_id VARCHAR(100) NOT NULL, -- Key ID for token decryption
    
    -- Additional Provider Data
    provider_data JSONB, -- Additional data from provider (profile info, etc.)
    
    -- Account Status
    account_status VARCHAR(20) DEFAULT 'active', -- active, suspended, revoked
    last_login_at TIMESTAMPTZ,
    login_count INTEGER DEFAULT 0,
    
    -- Metadata
    linked_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Constraints
    UNIQUE(provider_id, provider_user_id), -- One account per provider per external user
    UNIQUE(user_id, provider_id) -- One link per provider per internal user
);

-- OAuth State Management Table (for CSRF protection)
CREATE TABLE oauth_states (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    state_token VARCHAR(255) NOT NULL UNIQUE,
    provider_id UUID NOT NULL REFERENCES oauth_providers(id) ON DELETE CASCADE,
    
    -- PKCE Parameters
    code_verifier VARCHAR(255), -- PKCE code verifier
    code_challenge VARCHAR(255), -- PKCE code challenge
    code_challenge_method VARCHAR(10) DEFAULT 'S256', -- PKCE challenge method
    
    -- Request Context
    original_url VARCHAR(1000), -- URL to redirect after successful auth
    user_agent TEXT, -- User agent for security verification
    ip_address INET, -- IP address for security verification
    
    -- State Management
    created_at TIMESTAMPTZ DEFAULT NOW(),
    expires_at TIMESTAMPTZ DEFAULT (NOW() + INTERVAL '10 minutes'), -- States expire after 10 minutes
    used_at TIMESTAMPTZ, -- When state was consumed
    
    -- Index for cleanup
    INDEX idx_oauth_states_expires_at (expires_at)
);

-- Default OAuth Providers (Popular Providers)
INSERT INTO oauth_providers (
    name, provider_type, client_id, client_secret_encrypted, encryption_key_id,
    auth_url, token_url, user_info_url, scopes, button_text, button_color, enabled
) VALUES 
-- Google OAuth 2.0
('Google', 'google', 'CONFIGURE_IN_SETTINGS', 'ENCRYPTED_PLACEHOLDER', 'default',
 'https://accounts.google.com/o/oauth2/v2/auth',
 'https://oauth2.googleapis.com/token',
 'https://www.googleapis.com/oauth2/v2/userinfo',
 '["openid", "email", "profile"]',
 'Sign in with Google', '#4285F4', false),

-- Microsoft OAuth 2.0 (Azure AD)
('Microsoft', 'microsoft', 'CONFIGURE_IN_SETTINGS', 'ENCRYPTED_PLACEHOLDER', 'default',
 'https://login.microsoftonline.com/common/oauth2/v2.0/authorize',
 'https://login.microsoftonline.com/common/oauth2/v2.0/token',
 'https://graph.microsoft.com/v1.0/me',
 '["openid", "email", "profile"]',
 'Sign in with Microsoft', '#0078D4', false),

-- GitHub OAuth 2.0
('GitHub', 'github', 'CONFIGURE_IN_SETTINGS', 'ENCRYPTED_PLACEHOLDER', 'default',
 'https://github.com/login/oauth/authorize',
 'https://github.com/login/oauth/access_token',
 'https://api.github.com/user',
 '["user:email", "read:user"]',
 'Sign in with GitHub', '#24292e', false),

-- GitLab OAuth 2.0
('GitLab', 'gitlab', 'CONFIGURE_IN_SETTINGS', 'ENCRYPTED_PLACEHOLDER', 'default',
 'https://gitlab.com/oauth/authorize',
 'https://gitlab.com/oauth/token',
 'https://gitlab.com/api/v4/user',
 '["read_user", "email"]',
 'Sign in with GitLab', '#FC6D26', false),

-- Discord OAuth 2.0
('Discord', 'discord', 'CONFIGURE_IN_SETTINGS', 'ENCRYPTED_PLACEHOLDER', 'default',
 'https://discord.com/api/oauth2/authorize',
 'https://discord.com/api/oauth2/token',
 'https://discord.com/api/users/@me',
 '["identify", "email"]',
 'Sign in with Discord', '#5865F2', false);

-- Indexes for Performance
CREATE INDEX idx_oauth_providers_enabled ON oauth_providers(enabled);
CREATE INDEX idx_oauth_providers_type ON oauth_providers(provider_type);
CREATE INDEX idx_oauth_providers_display_order ON oauth_providers(display_order);

CREATE INDEX idx_user_oauth_accounts_user_id ON user_oauth_accounts(user_id);
CREATE INDEX idx_user_oauth_accounts_provider_id ON user_oauth_accounts(provider_id);
CREATE INDEX idx_user_oauth_accounts_provider_user_id ON user_oauth_accounts(provider_user_id);
CREATE INDEX idx_user_oauth_accounts_status ON user_oauth_accounts(account_status);

CREATE INDEX idx_oauth_states_token ON oauth_states(state_token);
CREATE INDEX idx_oauth_states_provider_id ON oauth_states(provider_id);

-- Trigger for updated_at timestamp
CREATE OR REPLACE FUNCTION update_oauth_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER oauth_providers_updated_at
    BEFORE UPDATE ON oauth_providers
    FOR EACH ROW EXECUTE FUNCTION update_oauth_updated_at();

CREATE TRIGGER user_oauth_accounts_updated_at
    BEFORE UPDATE ON user_oauth_accounts
    FOR EACH ROW EXECUTE FUNCTION update_oauth_updated_at();

-- Cleanup function for expired OAuth states
CREATE OR REPLACE FUNCTION cleanup_expired_oauth_states()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM oauth_states 
    WHERE expires_at < NOW() 
    AND used_at IS NULL;
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Comments for documentation
COMMENT ON TABLE oauth_providers IS 'Configuration for OAuth identity providers (Google, Microsoft, GitHub, etc.)';
COMMENT ON TABLE user_oauth_accounts IS 'Links users to their OAuth provider accounts';
COMMENT ON TABLE oauth_states IS 'Temporary state storage for OAuth CSRF protection and PKCE';

COMMENT ON COLUMN oauth_providers.client_secret_encrypted IS 'AES-256-GCM encrypted OAuth client secret';
COMMENT ON COLUMN oauth_providers.scopes IS 'JSON array of OAuth scopes to request';
COMMENT ON COLUMN oauth_providers.additional_params IS 'JSON object for provider-specific OAuth parameters';

COMMENT ON COLUMN user_oauth_accounts.access_token_encrypted IS 'Encrypted OAuth access token for API calls';
COMMENT ON COLUMN user_oauth_accounts.refresh_token_encrypted IS 'Encrypted OAuth refresh token for token renewal';
COMMENT ON COLUMN user_oauth_accounts.provider_data IS 'Additional profile data from OAuth provider';

COMMENT ON FUNCTION cleanup_expired_oauth_states() IS 'Removes expired OAuth state entries for security and performance';