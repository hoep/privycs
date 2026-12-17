-- Network access grants: allow the access types the console offers and the
-- agents enforce. access_control_matrix only allowed full / restricted /
-- deny, while the grant dialog, the gateway and the agents (and the sibling
-- tables user_network_access and group_network_access) use ssh_only,
-- web_only, rdp_only and custom: granting "SSH Only", "Web Only", "RDP Only"
-- or "Custom" failed with an error. restricted stays allowed for existing
-- callers; agents now open only its listed ports for it.
ALTER TABLE access_control_matrix
    DROP CONSTRAINT IF EXISTS access_control_matrix_access_type_check;
ALTER TABLE access_control_matrix
    ADD CONSTRAINT access_control_matrix_access_type_check CHECK (
        (access_type)::text = ANY (ARRAY[
            'full', 'restricted', 'deny', 'ssh_only', 'web_only', 'rdp_only', 'custom'
        ]::text[])
    );
