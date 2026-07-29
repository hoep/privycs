ALTER TABLE connect_enrollment_tokens
    DROP COLUMN IF EXISTS router_mode,
    DROP COLUMN IF EXISTS advertised_routes,
    DROP COLUMN IF EXISTS router_nat;
