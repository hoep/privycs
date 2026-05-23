-- Create overlay_routing_policies table for provider selection strategies
-- CLAUDE.md Compliance: Gateway-only database access, intelligent provider routing

-- Main overlay_routing_policies table (one policy per interface)
CREATE TABLE IF NOT EXISTS overlay_routing_policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    interface_id INTEGER NOT NULL UNIQUE,

    -- Selection Strategy
    selection_strategy VARCHAR(50) NOT NULL DEFAULT 'manual'
        CHECK (selection_strategy IN ('manual', 'lowest_latency', 'country_preference', 'round_robin', 'random')),

    -- Country Preferences (for country_preference strategy)
    preferred_countries TEXT[],
    exclude_countries TEXT[],

    -- Rotation Settings (for round_robin/random strategies)
    enable_rotation BOOLEAN DEFAULT FALSE,
    rotation_interval_minutes INTEGER DEFAULT 60 CHECK (rotation_interval_minutes >= 1),
    last_rotation TIMESTAMPTZ,

    -- Fallback Configuration
    fallback_provider_id UUID,
    fallback_enabled BOOLEAN DEFAULT TRUE,

    -- Latency Thresholds (for lowest_latency strategy)
    max_acceptable_latency_ms INTEGER DEFAULT 300 CHECK (max_acceptable_latency_ms > 0),
    latency_check_interval_minutes INTEGER DEFAULT 5 CHECK (latency_check_interval_minutes >= 1),

    -- Timestamps
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    -- Foreign Keys
    CONSTRAINT fk_overlay_routing_policy_interface FOREIGN KEY (interface_id)
        REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    CONSTRAINT fk_overlay_routing_policy_fallback FOREIGN KEY (fallback_provider_id)
        REFERENCES overlay_providers(id) ON DELETE SET NULL
);

-- Indexes for query performance
CREATE INDEX IF NOT EXISTS idx_overlay_routing_policy_interface
    ON overlay_routing_policies(interface_id);

CREATE INDEX IF NOT EXISTS idx_overlay_routing_policy_strategy
    ON overlay_routing_policies(selection_strategy);

CREATE INDEX IF NOT EXISTS idx_overlay_routing_policy_rotation
    ON overlay_routing_policies(enable_rotation, last_rotation)
    WHERE enable_rotation = TRUE;

-- Function to validate country codes in arrays
CREATE OR REPLACE FUNCTION validate_country_codes_in_policy()
RETURNS TRIGGER AS $$
DECLARE
    country_code TEXT;
BEGIN
    -- Validate preferred_countries
    IF NEW.preferred_countries IS NOT NULL THEN
        FOREACH country_code IN ARRAY NEW.preferred_countries
        LOOP
            IF country_code !~ '^[A-Z]{2}$' THEN
                RAISE EXCEPTION 'Invalid country code in preferred_countries: %. Must be 2 uppercase letters.', country_code;
            END IF;
        END LOOP;
    END IF;

    -- Validate exclude_countries
    IF NEW.exclude_countries IS NOT NULL THEN
        FOREACH country_code IN ARRAY NEW.exclude_countries
        LOOP
            IF country_code !~ '^[A-Z]{2}$' THEN
                RAISE EXCEPTION 'Invalid country code in exclude_countries: %. Must be 2 uppercase letters.', country_code;
            END IF;
        END LOOP;
    END IF;

    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_validate_country_codes_policy
    BEFORE INSERT OR UPDATE ON overlay_routing_policies
    FOR EACH ROW
    EXECUTE FUNCTION validate_country_codes_in_policy();

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_overlay_routing_policies_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_overlay_routing_policies_timestamp
    BEFORE UPDATE ON overlay_routing_policies
    FOR EACH ROW
    EXECUTE FUNCTION update_overlay_routing_policies_updated_at();

-- Grant permissions
GRANT SELECT, INSERT, UPDATE, DELETE ON overlay_routing_policies TO privycs;
