-- The exit regions came with the old migrations and are missing on every server
-- installed from the baseline: "nearest country" found no exit in the region of
-- the device there, and round robin had no region to choose from.
-- Regions that exist are kept. They get the countries no region has yet.
CREATE TEMP TABLE exit_region_defaults (region_code text, region_name text, country_codes text[]) ON COMMIT DROP;

INSERT INTO exit_region_defaults VALUES
    ('europe', 'Europe', ARRAY['AD','AL','AT','AX','BA','BE','BG','BY','CH','CY','CZ','DE','DK','EE','ES','FI','FO','FR','GB','GG','GI','GR','HR','HU','IE','IM','IS','IT','JE','LI','LT','LU','LV','MC','MD','ME','MK','MT','NL','NO','PL','PT','RO','RS','RU','SE','SI','SJ','SK','SM','UA','VA','XK']),
    ('americas', 'Americas', ARRAY['AG','AI','AR','AW','BB','BL','BM','BO','BQ','BR','BS','BZ','CA','CL','CO','CR','CU','CW','DM','DO','EC','FK','GD','GF','GL','GP','GT','GY','HN','HT','JM','KN','KY','LC','MF','MQ','MS','MX','NI','PA','PE','PM','PR','PY','SR','SV','SX','TC','TT','US','UY','VC','VE','VG','VI']),
    ('asia', 'Asia', ARRAY['AE','AF','AM','AZ','BD','BH','BN','BT','CN','GE','HK','ID','IL','IN','IQ','IR','JO','JP','KG','KH','KP','KR','KW','KZ','LA','LB','LK','MM','MN','MO','MV','MY','NP','OM','PH','PK','PS','QA','SA','SG','SY','TH','TJ','TL','TM','TR','TW','UZ','VN','YE']),
    ('oceania', 'Oceania', ARRAY['AS','AU','CC','CK','CX','FJ','FM','GU','KI','MH','MP','NC','NF','NR','NU','NZ','PF','PG','PN','PW','SB','TK','TO','TV','UM','VU','WF','WS']),
    ('africa', 'Africa', ARRAY['AO','BF','BI','BJ','BW','CD','CF','CG','CI','CM','CV','DJ','DZ','EG','EH','ER','ET','GA','GH','GM','GN','GQ','GW','IO','KE','KM','LR','LS','LY','MA','MG','ML','MR','MU','MW','MZ','NA','NE','NG','RE','RW','SC','SD','SH','SL','SN','SO','SS','ST','SZ','TD','TG','TN','TZ','UG','YT','ZA','ZM','ZW']);

INSERT INTO overlay_exit_regions (region_code, region_name, country_codes)
SELECT region_code, region_name, ARRAY[]::text[] FROM exit_region_defaults
ON CONFLICT (region_code) DO NOTHING;

UPDATE overlay_exit_regions r
SET country_codes = r.country_codes || missing.codes
FROM (
    SELECT d.region_code, array_agg(c.code ORDER BY c.code) AS codes
    FROM exit_region_defaults d
    CROSS JOIN LATERAL unnest(d.country_codes) AS c(code)
    WHERE NOT EXISTS (SELECT 1 FROM overlay_exit_regions known WHERE c.code = ANY(known.country_codes))
    GROUP BY d.region_code
) missing
WHERE r.region_code = missing.region_code;
