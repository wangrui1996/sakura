ALTER TABLE notices
    ADD COLUMN kind text NOT NULL DEFAULT 'info'
        CHECK (kind IN ('info', 'update', 'important', 'maintenance')),
    ADD COLUMN link_url text NOT NULL DEFAULT '',
    ADD COLUMN link_text text NOT NULL DEFAULT '';
