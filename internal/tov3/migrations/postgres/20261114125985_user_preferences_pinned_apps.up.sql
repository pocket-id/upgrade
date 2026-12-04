ALTER TABLE user_preferences ADD COLUMN pinned_apps jsonb DEFAULT '[]'::jsonb NOT NULL;
