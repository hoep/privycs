-- Back to the earlier set of access types. NOT VALID: grants made with the
-- added types meanwhile stay as they are instead of failing the rollback;
-- new and changed rows are checked against the earlier set again.
ALTER TABLE access_control_matrix
    DROP CONSTRAINT IF EXISTS access_control_matrix_access_type_check;
ALTER TABLE access_control_matrix
    ADD CONSTRAINT access_control_matrix_access_type_check CHECK (
        (access_type)::text = ANY (ARRAY['full', 'restricted', 'deny']::text[])
    ) NOT VALID;
