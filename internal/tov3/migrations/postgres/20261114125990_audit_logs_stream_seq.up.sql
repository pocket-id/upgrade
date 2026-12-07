ALTER TABLE audit_logs ADD COLUMN stream_seq bigint DEFAULT (pg_current_xact_id())::text::bigint NOT NULL;
CREATE INDEX idx_audit_logs_stream_seq ON audit_logs USING btree (stream_seq, id);
