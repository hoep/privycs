-- Migration: 108_domain_routing_templates.sql
-- Description: Add domain service templates (DB-backed domain pools) for domain routing
-- Date: 2026-02-25
--
-- Replaces hardcoded Go preset definitions with database-backed service templates.
-- Each template stores a named collection of domain patterns that can be used
-- when creating domain routing groups.

-- Service templates: named collections of domains (e.g., "Netflix", "Disney+")
CREATE TABLE IF NOT EXISTS domain_service_templates (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL,
    description TEXT DEFAULT '',
    icon TEXT DEFAULT 'globe',
    category TEXT DEFAULT 'streaming',
    is_builtin BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Template domain patterns: individual domains belonging to a template
CREATE TABLE IF NOT EXISTS domain_service_template_domains (
    id SERIAL PRIMARY KEY,
    template_id INTEGER NOT NULL REFERENCES domain_service_templates(id) ON DELETE CASCADE,
    domain_pattern TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(template_id, domain_pattern)
);

CREATE INDEX IF NOT EXISTS idx_template_domains_template ON domain_service_template_domains(template_id);

-- Link groups to the template they were created from (informational, nullable)
ALTER TABLE domain_routing_groups ADD COLUMN IF NOT EXISTS template_id INTEGER
    REFERENCES domain_service_templates(id) ON DELETE SET NULL;

-- ============================================================================
-- Seed 5 built-in streaming service templates
-- ============================================================================

INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES
    ('netflix', 'Netflix', 'Netflix streaming service domains', 'film', 'streaming', true),
    ('disney_plus', 'Disney+', 'Disney+ streaming service domains', 'film', 'streaming', true),
    ('amazon_prime', 'Amazon Prime Video', 'Amazon Prime Video streaming domains', 'film', 'streaming', true),
    ('youtube', 'YouTube', 'YouTube video streaming domains', 'play', 'streaming', true),
    ('spotify', 'Spotify', 'Spotify music streaming domains', 'musical-note', 'streaming', true)
ON CONFLICT (name) DO NOTHING;

-- Netflix domains
INSERT INTO domain_service_template_domains (template_id, domain_pattern)
SELECT id, unnest(ARRAY['netflix.com', 'nflxvideo.net', 'nflximg.net', 'nflxso.net', 'nflxext.com', 'fast.com'])
FROM domain_service_templates WHERE name = 'netflix'
ON CONFLICT (template_id, domain_pattern) DO NOTHING;

-- Disney+ domains
INSERT INTO domain_service_template_domains (template_id, domain_pattern)
SELECT id, unnest(ARRAY['disneyplus.com', 'disney-plus.net', 'bamgrid.com', 'dssott.com', 'disney.api.edge.bamgrid.com', 'cdn.registerdisney.go.com'])
FROM domain_service_templates WHERE name = 'disney_plus'
ON CONFLICT (template_id, domain_pattern) DO NOTHING;

-- Amazon Prime Video domains
INSERT INTO domain_service_template_domains (template_id, domain_pattern)
SELECT id, unnest(ARRAY['primevideo.com', 'amazonvideo.com', 'aiv-cdn.net', 'aiv-delivery.net', 'atv-ps.amazon.com', 'fls-na.amazon.com'])
FROM domain_service_templates WHERE name = 'amazon_prime'
ON CONFLICT (template_id, domain_pattern) DO NOTHING;

-- YouTube domains
INSERT INTO domain_service_template_domains (template_id, domain_pattern)
SELECT id, unnest(ARRAY['youtube.com', 'googlevideo.com', 'ytimg.com', 'youtube-nocookie.com', 'youtu.be', 'yt3.ggpht.com'])
FROM domain_service_templates WHERE name = 'youtube'
ON CONFLICT (template_id, domain_pattern) DO NOTHING;

-- Spotify domains
INSERT INTO domain_service_template_domains (template_id, domain_pattern)
SELECT id, unnest(ARRAY['spotify.com', 'scdn.co', 'spotifycdn.com', 'spotify.map.fastly.net', 'audio-ak-spotify-com.akamaized.net'])
FROM domain_service_templates WHERE name = 'spotify'
ON CONFLICT (template_id, domain_pattern) DO NOTHING;
