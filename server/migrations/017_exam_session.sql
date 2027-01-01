ALTER TABLE attempts
    ADD COLUMN session_version bigint NOT NULL DEFAULT 0,
    ADD COLUMN exam_key_hash bytea;
