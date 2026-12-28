ALTER TABLE users ADD CONSTRAINT reserved_login CHECK(lower(btrim(login_name)) <> 'admin'),
 ADD created_at timestamptz NOT NULL DEFAULT now(),
 ADD last_login_at timestamptz, ADD last_active_at timestamptz,
 ADD membership_expires_at timestamptz;
CREATE INDEX users_active ON users(last_active_at);
CREATE TABLE admin_sessions(token_hash bytea PRIMARY KEY, expires_at timestamptz NOT NULL);
CREATE TABLE console_settings(
 id boolean PRIMARY KEY DEFAULT true CHECK(id),
 email text NOT NULL DEFAULT '', mfa boolean NOT NULL DEFAULT false,
 smtp jsonb NOT NULL DEFAULT '{}', secret bytea,
 revision bigint NOT NULL DEFAULT 0,
 import_hash bytea, suffix text NOT NULL DEFAULT '', import_enabled boolean NOT NULL DEFAULT false,
 modified timestamptz, last_used timestamptz,
 site jsonb NOT NULL DEFAULT '{}',
 CHECK(NOT mfa OR (email<>'' AND secret IS NOT NULL AND smtp->>'Enabled'='true'))
);
INSERT INTO console_settings DEFAULT VALUES;
CREATE TABLE site_images(provider text PRIMARY KEY CHECK(provider IN ('wechat','alipay')), mime text NOT NULL, storage_key text NOT NULL);
CREATE TABLE notices(id bigserial PRIMARY KEY,title text NOT NULL,content text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),published_at timestamptz,active boolean NOT NULL DEFAULT false);
CREATE UNIQUE INDEX one_notice ON notices(active) WHERE active;
CREATE TABLE notice_reads(notice_id bigint REFERENCES notices ON DELETE CASCADE,user_id bigint REFERENCES users ON DELETE CASCADE,read_at timestamptz NOT NULL DEFAULT now(),PRIMARY KEY(notice_id,user_id));
