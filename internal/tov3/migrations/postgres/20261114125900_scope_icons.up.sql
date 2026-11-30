ALTER TABLE api_permissions ADD COLUMN icon text DEFAULT '' NOT NULL;
ALTER TABLE oidc_custom_scopes ADD COLUMN icon text DEFAULT '' NOT NULL;
