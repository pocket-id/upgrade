CREATE TABLE user_preferences (
    user_id uuid NOT NULL,
    sign_in_notifications text DEFAULT 'unrecognizedBrowser'::text NOT NULL,
    api_key_expiry_emails boolean DEFAULT true NOT NULL,
    email_login_codes boolean DEFAULT true NOT NULL
);

ALTER TABLE ONLY user_preferences
    ADD CONSTRAINT user_preferences_pkey PRIMARY KEY (user_id);

ALTER TABLE ONLY user_preferences
    ADD CONSTRAINT user_preferences_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
