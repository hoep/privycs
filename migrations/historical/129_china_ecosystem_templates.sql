-- Migration: 129_china_ecosystem_templates.sql
-- Description: Add four new domain-routing templates for Chinese-ecosystem
--              services: Alipay (payment), Taobao (e-commerce), Weibo (social),
--              Weixin/WeChat (messaging + social). Introduces two new
--              categories: "finance" and "shopping". Each template is
--              conservatively scoped to the service's own domains; deliberately
--              shared CDN domains (alicdn.com, qpic.cn, gtimg.cn) are included
--              only where the primary service will not render without them.
-- Date: 2026-04-21

-- ============================================================================
-- ALIPAY — Payment service (Ant Group)
-- ============================================================================

INSERT INTO domain_service_templates
    (name, display_name, description, icon, category, is_builtin)
VALUES
    ('alipay',
     'Alipay',
     'Alipay payment service across all regional variants (Mainland China, Hong Kong, international). Includes Ant Group corporate domains and the alipayobjects CDN which is essential for UI rendering. Deliberately excludes aliyuncs.com and alicdn.com because those are shared with arbitrary Alibaba Cloud customers.',
     'credit-card',
     'finance',
     true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'alipay.com',
    'alipay.cn',
    'alipay.hk',
    'alipay.sg',
    'alipayhk.com',
    'alipayplus.com',
    'alipay-inc.com',
    'alipay.intl-inc.com',
    'alipayobjects.com',
    'alipayapi.com',
    'alipaydev.com',
    'antgroup.com',
    'antfin.com',
    'mybank.cn'
]), 'domain'
FROM domain_service_templates WHERE name = 'alipay'
ON CONFLICT DO NOTHING;

-- Alipay deliberately ships with NO ip_range entries. Alipay rides on dynamic
-- Alibaba Cloud CDN; there is no published Alipay-specific BGP prefix, and
-- the broader AS37963 / AS45102 prefixes would capture arbitrary Alibaba
-- Cloud customers and produce massive over-routing.

-- ============================================================================
-- TAOBAO — Alibaba e-commerce (Taobao / Tmall / 1688)
-- ============================================================================

INSERT INTO domain_service_templates
    (name, display_name, description, icon, category, is_builtin)
VALUES
    ('taobao',
     'Taobao / Tmall',
     'Taobao C2C marketplace, Tmall B2C storefront, and 1688 B2B wholesale. Includes alicdn.com for product imagery (product pages do not render without it). Aliexpress is intentionally separated into its own future template because it serves a different user segment (non-China international).',
     'shopping-bag',
     'shopping',
     true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'taobao.com',
    'tmall.com',
    'tmall.hk',
    '1688.com',
    'tb.cn',
    'tbcdn.cn',
    'taobaocdn.com',
    'alicdn.com',
    'g.alicdn.com',
    'assets.alicdn.com',
    'mmstat.com',
    'tanx.com',
    'tmjl.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'taobao'
ON CONFLICT DO NOTHING;

-- ============================================================================
-- WEIBO — Sina-owned microblogging platform
-- ============================================================================

INSERT INTO domain_service_templates
    (name, display_name, description, icon, category, is_builtin)
VALUES
    ('weibo',
     'Weibo',
     'Sina Weibo microblogging platform and its related Sina infrastructure (image CDN, JS CDN, corporate parent). Includes weibopay.com for in-app payments and miaopai.com for the Weibo-affiliated short-video service.',
     'message-circle',
     'social',
     true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'weibo.com',
    'weibo.cn',
    'weibocdn.com',
    'sinaimg.cn',
    'sinajs.cn',
    'sina.com.cn',
    'sinaapp.com',
    'miaopai.com',
    'weibopay.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'weibo'
ON CONFLICT DO NOTHING;

-- ============================================================================
-- WEIXIN / WECHAT — Tencent messaging and mini-program ecosystem
-- ============================================================================

INSERT INTO domain_service_templates
    (name, display_name, description, icon, category, is_builtin)
VALUES
    ('weixin',
     'Weixin / WeChat',
     'Tencent WeChat messaging, Mini Programs, WeChat Pay, and WeChat Work. Includes the shared Tencent image CDNs qpic.cn and gtimg.cn because chat images and sticker packs do not render without them, at the cost of sharing those CDN prefixes with other Tencent services (QQ, etc). Keep that trade-off in mind when pairing this template with policy-based exit selection.',
     'message-square',
     'social',
     true)
ON CONFLICT (name) DO NOTHING;

INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
SELECT id, unnest(ARRAY[
    'wechat.com',
    'weixin.qq.com',
    'wx.qq.com',
    'weixin.com',
    'servicewechat.com',
    'wxpay.com',
    'wechatpay.com',
    'wechatapp.com',
    'tencent-cloud.net',
    'qpic.cn',
    'gtimg.cn',
    'gtimg.com'
]), 'domain'
FROM domain_service_templates WHERE name = 'weixin'
ON CONFLICT DO NOTHING;

-- ============================================================================
-- Verification queries (read-only — commented for reference)
-- ============================================================================
-- SELECT t.name, t.category, COUNT(d.id) AS domains
-- FROM domain_service_templates t
-- LEFT JOIN domain_service_template_domains d ON d.template_id = t.id
-- WHERE t.name IN ('alipay', 'taobao', 'weibo', 'weixin')
-- GROUP BY t.id, t.name, t.category
-- ORDER BY t.category, t.name;
