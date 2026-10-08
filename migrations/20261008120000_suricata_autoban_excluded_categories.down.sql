-- Removes the auto-ban category deny list. Every category is eligible for
-- auto-ban again, as it was before.

ALTER TABLE suricata_config
    DROP COLUMN IF EXISTS auto_ban_excluded_categories;
