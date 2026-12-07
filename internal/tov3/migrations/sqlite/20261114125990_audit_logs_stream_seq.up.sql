PRAGMA foreign_keys=OFF;
BEGIN;

CREATE TABLE audit_logs_new
(
    id         TEXT NOT NULL UNIQUE,
    created_at DATETIME NOT NULL,
    event      TEXT NOT NULL,
    ip_address TEXT,
    user_agent TEXT NOT NULL,
    data       BLOB NOT NULL,
    user_id    TEXT REFERENCES users ON DELETE SET NULL,
    country    TEXT,
    city       TEXT,
    actor_type TEXT,
    actor_id   TEXT,
    actor_name TEXT,
    stream_seq INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT
);

-- Existing entries are numbered in the order they were created
INSERT INTO audit_logs_new (id, created_at, event, ip_address, user_agent, data, user_id, country, city, actor_type, actor_id, actor_name)
SELECT id, created_at, event, ip_address, user_agent, data, user_id, country, city, actor_type, actor_id, actor_name
FROM audit_logs
ORDER BY created_at, id;

DROP TABLE audit_logs;
ALTER TABLE audit_logs_new RENAME TO audit_logs;

CREATE INDEX idx_audit_logs_client_name ON audit_logs((json_extract(data, '$.clientName')));
CREATE INDEX idx_audit_logs_country ON audit_logs (country);
CREATE INDEX idx_audit_logs_created_at ON audit_logs (created_at);
CREATE INDEX idx_audit_logs_event ON audit_logs (event);
CREATE INDEX idx_audit_logs_user_agent ON audit_logs (user_agent);
CREATE INDEX idx_audit_logs_user_id ON audit_logs (user_id);
CREATE INDEX idx_audit_logs_actor_id ON audit_logs (actor_id);

COMMIT;
PRAGMA foreign_keys=ON;
