ALTER TABLE oidc_clients RENAME TO clients;
ALTER TABLE oidc_clients_allowed_user_groups RENAME TO clients_allowed_user_groups;
ALTER TABLE oidc_clients_allowed_apis RENAME TO clients_allowed_apis;
ALTER TABLE oidc_clients_allowed_api_permissions RENAME TO clients_allowed_api_permissions;
ALTER TABLE user_authorized_oidc_clients RENAME TO user_authorized_clients;
ALTER TABLE oidc_claim_mapping_policies RENAME TO claim_mapping_policies;
ALTER TABLE oidc_custom_scopes RENAME TO custom_scopes;

ALTER TABLE clients_allowed_user_groups RENAME COLUMN oidc_client_id TO client_id;
ALTER TABLE clients_allowed_apis RENAME COLUMN oidc_client_id TO client_id;
ALTER TABLE clients_allowed_api_permissions RENAME COLUMN oidc_client_id TO client_id;
ALTER TABLE scim_service_providers RENAME COLUMN oidc_client_id TO client_id;

ALTER INDEX idx_oidc_clients_allowed_apis_api_id RENAME TO idx_clients_allowed_apis_api_id;
ALTER INDEX idx_oidc_claim_mapping_policies_default RENAME TO idx_claim_mapping_policies_default;

-- Constraints keep the names derived from the old table and column names, while a new install derives them from the new ones
DO $$
DECLARE
    con record;
BEGIN
    FOR con IN
        SELECT conrelid::regclass AS tbl, conname FROM pg_constraint
        WHERE connamespace = current_schema()::regnamespace AND conname LIKE '%oidc\_%'
    LOOP
        EXECUTE format(
            'ALTER TABLE %s RENAME CONSTRAINT %I TO %I',
            con.tbl,
            con.conname,
            replace(replace(replace(replace(con.conname, 'oidc_client_id', 'client_id'), 'oidc_clients', 'clients'), 'oidc_claim_mapping_policies', 'claim_mapping_policies'), 'oidc_custom_scopes', 'custom_scopes')
        );
    END LOOP;
END $$;
