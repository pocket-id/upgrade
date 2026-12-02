CREATE TABLE user_preferences (
    user_id TEXT NOT NULL PRIMARY KEY REFERENCES users ON DELETE CASCADE,
    sign_in_notifications TEXT NOT NULL DEFAULT 'unrecognizedBrowser',
    api_key_expiry_emails BOOLEAN NOT NULL DEFAULT TRUE,
    email_login_codes BOOLEAN NOT NULL DEFAULT TRUE
);
