ALTER TABLE wireguard_interfaces
    DROP COLUMN IF EXISTS custom_post_up,
    DROP COLUMN IF EXISTS custom_pre_down,
    DROP COLUMN IF EXISTS custom_post_down;
