-- Migration: 110_domain_routing_templates_expanded.sql
-- Description: Add entry_type to template domains (domain vs ip_range), seed IP ranges
--              for existing templates, and add 15 new service templates across enterprise,
--              cloud, social media, gaming, and streaming categories.
-- Date: 2026-02-26

-- ============================================================================
-- Schema: Add entry_type column to distinguish domains from IP/CIDR ranges
-- ============================================================================

ALTER TABLE domain_service_template_domains
    ADD COLUMN IF NOT EXISTS entry_type TEXT DEFAULT 'domain';

-- Update unique constraint to include entry_type (allows same pattern as both types)
-- Drop old constraint first, then recreate
ALTER TABLE domain_service_template_domains
    DROP CONSTRAINT IF EXISTS domain_service_template_domains_template_id_domain_pattern_key;

ALTER TABLE domain_service_template_domains
    ADD CONSTRAINT domain_service_template_domains_tmpl_pattern_type_key
    UNIQUE (template_id, domain_pattern, entry_type);

-- ============================================================================
-- Seed missing domains and IP ranges for existing templates
-- ============================================================================

-- Netflix: add missing domain + CIDR ranges (AS2906 Open Connect CDN)
INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY['netflix.net']), 'domain'
FROM domain_service_templates WHERE name = 'netflix'
ON CONFLICT DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    '23.246.0.0/18',
    '37.77.184.0/21',
    '45.57.0.0/17',
    '64.120.128.0/17',
    '66.197.128.0/17',
    '69.53.224.0/19',
    '108.175.32.0/20',
    '185.2.220.0/22',
    '185.9.188.0/22',
    '192.173.64.0/18',
    '198.38.96.0/19',
    '198.45.48.0/20',
    '207.45.72.0/22',
    '208.75.76.0/22'
]), 'ip_range'
FROM domain_service_templates WHERE name = 'netflix'
ON CONFLICT DO NOTHING;

-- Disney+: add missing domains + CIDR ranges (AS397453 BAMTech/Disney Streaming)
INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY['disney.my.sentry.io', 'disneystreaming.com']), 'domain'
FROM domain_service_templates WHERE name = 'disney_plus'
ON CONFLICT DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    '45.138.164.0/22',
    '72.26.192.0/20',
    '137.83.60.0/22',
    '141.193.238.0/24',
    '143.223.240.0/21',
    '159.112.224.0/21',
    '161.38.160.0/20',
    '170.117.168.0/21',
    '199.103.16.0/22',
    '216.120.139.0/24'
]), 'ip_range'
FROM domain_service_templates WHERE name = 'disney_plus'
ON CONFLICT DO NOTHING;

-- Amazon Prime Video: add missing domains (no CIDRs - uses shared AWS infrastructure)
INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY['dmqdd6hw24ucf.cloudfront.net', 'd25xi40x97liuc.cloudfront.net']), 'domain'
FROM domain_service_templates WHERE name = 'amazon_prime'
ON CONFLICT DO NOTHING;

-- YouTube: add missing domain (no CIDRs - shares Google AS15169/AS36040)
INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY['wide-youtube.l.google.com']), 'domain'
FROM domain_service_templates WHERE name = 'youtube'
ON CONFLICT DO NOTHING;

-- Spotify: add missing domain (no CIDRs - uses Akamai/Fastly/Google CDNs)
INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY['audio4-ak-spotify-com.akamaized.net']), 'domain'
FROM domain_service_templates WHERE name = 'spotify'
ON CONFLICT DO NOTHING;

-- ============================================================================
-- NEW TEMPLATES: Enterprise / Productivity
-- ============================================================================

-- Microsoft 365 / Azure (AS8075 - dedicated Microsoft infrastructure)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('microsoft_365', 'Microsoft 365 / Azure', 'Microsoft Office 365, Teams, SharePoint, OneDrive, Azure AD and Azure cloud services', 'globe', 'enterprise', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'office.com',
    'office365.com',
    'office.net',
    'microsoft.com',
    'microsoftonline.com',
    'microsoft365.com',
    'sharepoint.com',
    'onedrive.com',
    'onedrive.live.com',
    'teams.microsoft.com',
    'outlook.office.com',
    'outlook.office365.com',
    'outlook.live.com',
    'login.microsoftonline.com',
    'login.live.com',
    'graph.microsoft.com',
    'azure.com',
    'azure.net',
    'azureedge.net',
    'msftauth.net',
    'msauth.net',
    'msftidentity.com',
    'aadcdn.msftauth.net',
    'windows.net',
    'onenote.com',
    'sway.com',
    'live.com',
    'skype.com',
    'lync.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'microsoft_365'
ON CONFLICT DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    -- Microsoft 365 dedicated ranges (from endpoints.office.com)
    -- Exchange Online (Optimize)
    '13.107.6.152/31',
    '13.107.18.10/31',
    '13.107.128.0/22',
    '23.103.160.0/20',
    '40.96.0.0/13',
    '40.104.0.0/15',
    '52.96.0.0/14',
    '131.253.33.215/32',
    '132.245.0.0/16',
    '150.171.32.0/22',
    -- Exchange Online Protection / Mail Flow
    '40.92.0.0/15',
    '40.107.0.0/16',
    '52.100.0.0/14',
    '104.47.0.0/17',
    -- SharePoint Online + OneDrive (Optimize)
    '13.107.136.0/22',
    '40.108.128.0/17',
    '52.104.0.0/14',
    '104.146.128.0/17',
    '150.171.40.0/22',
    -- Microsoft Teams Media (Optimize)
    '52.112.0.0/14',
    '52.122.0.0/15',
    -- Office Online + Azure AD + Microsoft Graph
    '52.108.0.0/14',
    '20.20.32.0/19',
    '20.190.128.0/18',
    '20.231.128.0/19',
    '40.126.0.0/18',
    '13.107.6.192/32',
    '13.107.9.192/32'
]), 'ip_range'
FROM domain_service_templates WHERE name = 'microsoft_365'
ON CONFLICT DO NOTHING;

-- Google Workspace (no CIDRs - shares AS15169 with all Google services)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('google_workspace', 'Google Workspace', 'Gmail, Google Drive, Meet, Calendar, Docs and other Google Workspace productivity services', 'globe', 'enterprise', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'google.com',
    'googleapis.com',
    'gmail.com',
    'googlemail.com',
    'google-analytics.com',
    'googleusercontent.com',
    'googledrive.com',
    'drive.google.com',
    'docs.google.com',
    'sheets.google.com',
    'slides.google.com',
    'meet.google.com',
    'calendar.google.com',
    'chat.google.com',
    'mail.google.com',
    'accounts.google.com',
    'gstatic.com',
    'ggpht.com',
    'googletagmanager.com',
    'google.co',
    'appspot.com',
    'firebaseio.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'google_workspace'
ON CONFLICT DO NOTHING;

-- Slack (no CIDRs - uses AWS/Cloudflare infrastructure)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('slack', 'Slack', 'Slack enterprise messaging, file sharing and collaboration platform', 'globe', 'enterprise', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'slack.com',
    'slack-edge.com',
    'slack-msgs.com',
    'slack-files.com',
    'slack-imgs.com',
    'slack-redir.net',
    'slack-core.com',
    'slackb.com',
    'api.slack.com',
    'wss-primary.slack.com',
    'wss-backup.slack.com',
    'edgeapi.slack.com',
    'files.slack.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'slack'
ON CONFLICT DO NOTHING;

-- Zoom (AS30103 - dedicated Zoom infrastructure)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('zoom', 'Zoom', 'Zoom video conferencing, webinars and phone services', 'globe', 'enterprise', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'zoom.us',
    'zoom.com',
    'zoomgov.com',
    'cloudflare.com',
    'zoomcdn.com',
    'zoomapps.com',
    'zoommtg.com',
    'zoomvideo.com',
    'zoom-client.com',
    'zoomcrc.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'zoom'
ON CONFLICT DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    -- Zoom official ranges from assets.zoom.us/docs/ipranges/Zoom.txt
    -- AWS-hosted but Zoom-listed
    '3.7.35.0/25',
    '3.235.82.0/23',
    '3.235.96.0/23',
    '4.34.125.128/25',
    '4.35.64.128/25',
    '52.61.100.128/25',
    -- Zoom-dedicated infrastructure (AS30103)
    '8.5.128.0/23',
    '50.239.202.0/23',
    '50.239.204.0/24',
    '64.125.62.0/24',
    '64.211.144.0/24',
    '64.224.32.0/19',
    '65.39.152.0/24',
    '69.174.57.0/24',
    '69.174.108.0/22',
    '101.36.167.0/24',
    '103.122.166.0/23',
    '111.33.115.0/25',
    '111.33.181.0/25',
    '115.110.154.192/26',
    '115.114.56.192/26',
    '120.29.148.0/24',
    '147.124.96.0/19',
    '149.137.0.0/17',
    '160.1.56.128/25',
    '161.199.136.0/22',
    '162.12.232.0/22',
    '162.255.36.0/22',
    '165.254.88.0/23',
    '170.114.0.0/16',
    '173.231.80.0/20',
    '192.204.12.0/22',
    '198.251.128.0/17',
    '202.177.207.128/27',
    '204.80.104.0/21',
    '204.141.28.0/22',
    '207.226.132.0/24',
    '209.9.211.0/24',
    '209.9.215.0/24',
    '213.19.144.0/24',
    '213.19.153.0/24',
    '213.244.140.0/24'
]), 'ip_range'
FROM domain_service_templates WHERE name = 'zoom'
ON CONFLICT DO NOTHING;

-- ============================================================================
-- NEW TEMPLATES: Cloud Provider
-- ============================================================================

-- AWS (no CIDRs - AS16509 is enormous and shared with millions of services)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('aws', 'Amazon Web Services', 'AWS Management Console, S3, EC2 and core AWS cloud service endpoints', 'globe', 'cloud', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'aws.amazon.com',
    'console.aws.amazon.com',
    'amazonaws.com',
    'elasticbeanstalk.com',
    'awsstatic.com',
    's3.amazonaws.com',
    'cloudfront.net',
    'awsapps.com',
    'awsglobalaccelerator.com',
    'elasticloadbalancing.com',
    'amazonses.com',
    'awscloud.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'aws'
ON CONFLICT DO NOTHING;

-- Cloudflare (AS13335 - dedicated Cloudflare infrastructure)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('cloudflare', 'Cloudflare', 'Cloudflare CDN, DNS, security and zero-trust network services', 'globe', 'cloud', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'cloudflare.com',
    'cloudflare-dns.com',
    'cloudflareinsights.com',
    'cloudflarestream.com',
    'cloudflareresolve.com',
    'one.one.one.one',
    'warp.plus',
    'every1dns.net',
    'workers.dev',
    'pages.dev',
    'r2.cloudflarestorage.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'cloudflare'
ON CONFLICT DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    -- Cloudflare AS13335 core anycast ranges
    '1.0.0.0/24',
    '1.1.1.0/24',
    '103.21.244.0/22',
    '103.22.200.0/22',
    '103.31.4.0/22',
    '104.16.0.0/13',
    '104.24.0.0/14',
    '108.162.192.0/18',
    '131.0.72.0/22',
    '141.101.64.0/18',
    '162.158.0.0/15',
    '172.64.0.0/13',
    '173.245.48.0/20',
    '188.114.96.0/20',
    '190.93.240.0/20',
    '197.234.240.0/22',
    '198.41.128.0/17'
]), 'ip_range'
FROM domain_service_templates WHERE name = 'cloudflare'
ON CONFLICT DO NOTHING;

-- ============================================================================
-- NEW TEMPLATES: Social Media / Communication
-- ============================================================================

-- Meta / Facebook / Instagram / WhatsApp (AS32934 - dedicated Meta infrastructure)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('meta', 'Meta (Facebook / Instagram / WhatsApp)', 'Facebook, Instagram, WhatsApp, Messenger and Meta platform services', 'globe', 'social', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'facebook.com',
    'facebook.net',
    'fbcdn.net',
    'fb.com',
    'fb.me',
    'fbsbx.com',
    'facebookcorewwwi.onion',
    'instagram.com',
    'cdninstagram.com',
    'whatsapp.com',
    'whatsapp.net',
    'wa.me',
    'messenger.com',
    'meta.com',
    'threads.net',
    'oculus.com',
    'oculuscdn.com',
    'accountkit.com',
    'facebookblueprint.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'meta'
ON CONFLICT DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    -- Meta AS32934 core ranges
    '31.13.24.0/21',
    '31.13.64.0/18',
    '45.64.40.0/22',
    '66.220.144.0/20',
    '69.63.176.0/20',
    '69.171.224.0/19',
    '74.119.76.0/22',
    '102.132.96.0/20',
    '103.4.96.0/22',
    '129.134.0.0/17',
    '147.75.208.0/20',
    '157.240.0.0/17',
    '163.70.128.0/17',
    '179.60.192.0/22',
    '185.60.216.0/22',
    '185.89.218.0/23',
    '204.15.20.0/22'
]), 'ip_range'
FROM domain_service_templates WHERE name = 'meta'
ON CONFLICT DO NOTHING;

-- TikTok (no CIDRs - uses third-party CDNs: Akamai, Fastly, Cloudflare, own edge)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('tiktok', 'TikTok', 'TikTok short video platform and ByteDance content delivery', 'globe', 'social', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'tiktok.com',
    'tiktokv.com',
    'tiktokcdn.com',
    'tiktokcdn-us.com',
    'musical.ly',
    'muscdn.com',
    'byteoversea.com',
    'bytecdn.cn',
    'byteimg.com',
    'ibytedtos.com',
    'ibyteimg.com',
    'pstatp.com',
    'tiktokd.org',
    'sgsnssdk.com',
    'lf16-tiktok-common.ibytedtos.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'tiktok'
ON CONFLICT DO NOTHING;

-- Twitter / X (AS13414 - dedicated X/Twitter infrastructure)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('twitter_x', 'Twitter / X', 'Twitter/X social media platform, API and media delivery', 'globe', 'social', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'twitter.com',
    'x.com',
    't.co',
    'twimg.com',
    'twitpic.com',
    'twittercommunity.com',
    'twitterinc.com',
    'twitteroauth.com',
    'twitterstat.us',
    'abs.twimg.com',
    'pbs.twimg.com',
    'video.twimg.com',
    'api.twitter.com',
    'api.x.com',
    'periscope.tv',
    'pscp.tv'
]), 'domain'
FROM domain_service_templates WHERE name = 'twitter_x'
ON CONFLICT DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    -- Twitter/X AS13414 core ranges
    '69.195.160.0/19',
    '104.244.40.0/21',
    '185.45.5.0/24',
    '192.133.77.0/24',
    '199.16.156.0/22',
    '199.59.148.0/22',
    '199.96.56.0/21'
]), 'ip_range'
FROM domain_service_templates WHERE name = 'twitter_x'
ON CONFLICT DO NOTHING;

-- ============================================================================
-- NEW TEMPLATES: Gaming
-- ============================================================================

-- Steam / Valve (AS32590 - dedicated Valve infrastructure)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('steam', 'Steam / Valve', 'Steam game platform, store, community, downloads and multiplayer', 'globe', 'gaming', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'steampowered.com',
    'steamcommunity.com',
    'steamstatic.com',
    'steamgames.com',
    'steamusercontent.com',
    'steamcontent.com',
    'steamcdn-a.akamaihd.net',
    'steam-chat.com',
    'valvesoftware.com',
    'store.steampowered.com',
    'api.steampowered.com',
    'cdn.akamai.steamstatic.com',
    'media.steampowered.com',
    'client-download.steampowered.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'steam'
ON CONFLICT DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    -- Valve AS32590 dedicated game server and content ranges
    '103.10.124.0/23',
    '103.28.54.0/23',
    '146.66.152.0/21',
    '155.133.224.0/19',
    '162.254.192.0/21',
    '185.25.180.0/22',
    '190.217.32.0/22',
    '192.69.96.0/22',
    '205.196.6.0/24',
    '208.64.200.0/22',
    '208.78.164.0/22'
]), 'ip_range'
FROM domain_service_templates WHERE name = 'steam'
ON CONFLICT DO NOTHING;

-- PlayStation Network (AS54113 - Sony Interactive Entertainment)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('playstation', 'PlayStation Network', 'PlayStation Network, PS Store, remote play and Sony game services', 'globe', 'gaming', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'playstation.com',
    'playstation.net',
    'sonyentertainmentnetwork.com',
    'sony.com',
    'sony.net',
    'scea.com',
    'psn.net',
    'psnprofiles.com',
    'pushsquare.com',
    'prodg.com',
    'mgcm.sonyentertainmentnetwork.com',
    'store.playstation.com',
    'transact.playstation.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'playstation'
ON CONFLICT DO NOTHING;

-- PlayStation: No CIDRs. Previous blocks were incorrectly attributed:
-- 35.158/52.29/54.93 = shared AWS Frankfurt (AS16509)
-- 103.1.168.0 = Hebei Broadcasting China (AS63590)
-- 110.173.48.0 = Netsec Ltd Hong Kong (AS45753)
-- PSN traffic best captured via DNS-based routing.

-- Xbox Live (AS8075 - Microsoft, separate template for gaming-specific routing)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('xbox_live', 'Xbox Live', 'Xbox Live, Game Pass, Xbox Cloud Gaming and Microsoft gaming services', 'globe', 'gaming', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'xbox.com',
    'xboxlive.com',
    'xbox.org',
    'xboxab.com',
    'xboxservices.com',
    'xbl.io',
    'gamepass.com',
    'gssv-play-prod.xboxlive.com',
    'xhome.xboxlive.com',
    'xcloud.xboxlive.com',
    'assets.xboxlive.com',
    'xnotify.xboxlive.com',
    'images-eds.xboxlive.com',
    'rta.xboxlive.com',
    'peoplehub.xboxlive.com',
    'xsts.auth.xboxlive.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'xbox_live'
ON CONFLICT DO NOTHING;

-- Xbox shares Microsoft AS8075 CIDRs (already covered in microsoft_365 template)
-- Game-specific server ranges overlap with Azure. DNS-based routing is preferred.

-- ============================================================================
-- NEW TEMPLATES: Streaming (additional)
-- ============================================================================

-- Apple TV+ (AS714 / AS6185 - dedicated Apple infrastructure)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('apple_tv', 'Apple TV+', 'Apple TV+ streaming, iTunes and Apple media services', 'globe', 'streaming', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'tv.apple.com',
    'trailers.apple.com',
    'itunesconnect.apple.com',
    'itunes.apple.com',
    'apple.com',
    'mzstatic.com',
    'apple-cloudkit.com',
    'aaplimg.com',
    'apple-dns.net',
    'cdn-apple.com',
    'hls.itunes.apple.com',
    'play.itunes.apple.com',
    'play-edge.itunes.apple.com',
    'hls-svod.itunes.apple.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'apple_tv'
ON CONFLICT DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    -- Apple AS714 + AS6185 - entire /8 is 100% Apple-owned (ARIN since 1990)
    -- Safe: no non-Apple IPs exist. Apple TV+ also uses Akamai/AWS CDNs
    -- outside 17.0.0.0/8, handled by domain-based routing via dnsmasq.
    '17.0.0.0/8'
]), 'ip_range'
FROM domain_service_templates WHERE name = 'apple_tv'
ON CONFLICT DO NOTHING;

-- Twitch (no CIDRs - uses Amazon CloudFront / AWS infrastructure)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('twitch', 'Twitch', 'Twitch live streaming, VODs and gaming community platform', 'play', 'streaming', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'twitch.tv',
    'twitchcdn.net',
    'twitchsvc.net',
    'ttvnw.net',
    'jtvnw.net',
    'ext-twitch.tv',
    'live-video.net',
    'abs.hls.ttvnw.net',
    'vod-secure.twitch.tv',
    'static-cdn.jtvnw.net',
    'usher.ttvnw.net',
    'irc-ws.chat.twitch.tv',
    'pubsub-edge.twitch.tv',
    'api.twitch.tv',
    'gql.twitch.tv'
]), 'domain'
FROM domain_service_templates WHERE name = 'twitch'
ON CONFLICT DO NOTHING;

-- DAZN (no CIDRs - uses Akamai/AWS CDN infrastructure)
INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
VALUES ('dazn', 'DAZN', 'DAZN live and on-demand sports streaming service', 'film', 'streaming', true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'dazn.com',
    'dazn-api.com',
    'daznservices.com',
    'indazn.com',
    'indaznlab.com',
    'dcblivedazn.akamaized.net',
    'dznchls.akamaized.net',
    'd151l6v8er5bdq.cloudfront.net',
    'dazn-msl-lowlatency.akamaized.net',
    'startott.com',
    'ottapp.com',
    'perfrumern.com',
    'sentry.io'
]), 'domain'
FROM domain_service_templates WHERE name = 'dazn'
ON CONFLICT DO NOTHING;
