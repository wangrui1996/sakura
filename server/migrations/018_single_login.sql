-- Invalidate pre-scope cookies once. Keep learning data and saved answers.
DELETE FROM user_sessions;
DELETE FROM admin_sessions;
ALTER TABLE user_sessions ADD CONSTRAINT one_login_per_user UNIQUE (user_id),
 ADD COLUMN scope uuid NOT NULL DEFAULT gen_random_uuid(),
 ADD COLUMN absolute_expiry timestamptz NOT NULL DEFAULT (now()+interval '90 days');
ALTER TABLE admin_sessions ADD COLUMN scope uuid NOT NULL DEFAULT gen_random_uuid();
CREATE UNIQUE INDEX one_admin_login ON admin_sessions ((true));
ALTER TABLE learning_positions ADD COLUMN login_scope uuid, ADD COLUMN viewed_seq bigint NOT NULL DEFAULT 0;
ALTER TABLE attempts ADD COLUMN exam_scope uuid;
CREATE TABLE exam_claims (
 scope uuid NOT NULL, request_id bytea NOT NULL, attempt_id bigint NOT NULL REFERENCES attempts ON DELETE CASCADE,
 version bigint NOT NULL, PRIMARY KEY(scope,request_id)
);
