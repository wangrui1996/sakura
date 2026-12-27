-- Development schema: apply to a fresh database or an empty users table.
ALTER TABLE users ADD COLUMN email text NOT NULL UNIQUE CHECK(email=lower(btrim(email)) AND email<>''),
                  ADD COLUMN email_verified boolean NOT NULL DEFAULT false;

CREATE TABLE auth_challenges (
    purpose text NOT NULL,
    subject text NOT NULL,
    digest bytea NOT NULL,
    remaining smallint NOT NULL,
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (purpose,subject)
);
CREATE INDEX auth_challenges_expiry ON auth_challenges(expires_at);
CREATE TABLE auth_limits (
    bucket text PRIMARY KEY,
    hits integer NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE INDEX auth_limits_expiry ON auth_limits(expires_at);
