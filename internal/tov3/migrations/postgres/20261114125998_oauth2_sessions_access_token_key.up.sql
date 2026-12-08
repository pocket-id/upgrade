ALTER TABLE oauth2_sessions RENAME COLUMN access_token_signature TO access_token_key;

-- Postgres 18 names the NOT NULL constraint after the old column, while a new install derives its name from the new one
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE connamespace = current_schema()::regnamespace AND conname = 'oauth2_sessions_access_token_signature_not_null'
    ) THEN
        ALTER TABLE oauth2_sessions RENAME CONSTRAINT oauth2_sessions_access_token_signature_not_null TO oauth2_sessions_access_token_key_not_null;
    END IF;
END $$;
