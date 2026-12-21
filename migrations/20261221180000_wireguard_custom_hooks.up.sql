-- Operator-supplied WireGuard hook commands, kept apart from the generated ones
-- (v0.9.6.50).
--
-- wireguard_interfaces.post_up / pre_down / post_down hold the hooks the agent
-- read back from the conf: the role-generated NAT/forwarding rules mixed with
-- anything the operator added. The two could not be told apart, so the
-- operator's own commands were dropped on every save. These columns hold only
-- the operator's commands; the generator appends them to its own.

ALTER TABLE wireguard_interfaces
    ADD COLUMN IF NOT EXISTS custom_post_up text,
    ADD COLUMN IF NOT EXISTS custom_pre_down text,
    ADD COLUMN IF NOT EXISTS custom_post_down text;
