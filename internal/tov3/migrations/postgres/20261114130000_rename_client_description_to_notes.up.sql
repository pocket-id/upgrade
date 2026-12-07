ALTER TABLE clients RENAME COLUMN description TO notes;

-- Postgres 18 and later name NOT NULL constraints after their column, which a new install derives from the new name
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'clients'::regclass AND conname = 'clients_description_not_null') THEN
        ALTER TABLE clients RENAME CONSTRAINT clients_description_not_null TO clients_notes_not_null;
    END IF;
END $$;
