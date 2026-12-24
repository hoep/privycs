-- A web service whose network has no access rule used to be open to everyone who
-- reaches the gateway, also after the last rule of the network was removed. It is
-- closed from now on, unless this says otherwise.
ALTER TABLE services ADD COLUMN IF NOT EXISTS open_without_rules boolean NOT NULL DEFAULT false;

COMMENT ON COLUMN services.open_without_rules IS
    'Everyone may open the service as long as its network has no active access rule.';

-- What is open without a rule today stays open.
UPDATE services s SET open_without_rules = true
WHERE s.is_active
  AND NOT EXISTS (
      SELECT 1 FROM access_control_matrix a WHERE a.is_active AND a.network_id = s.network_id)
  AND NOT EXISTS (
      SELECT 1 FROM access_control_matrix a
      JOIN network_group_members m ON m.network_group_id = a.network_group_id
      WHERE a.is_active AND m.network_id = s.network_id);
