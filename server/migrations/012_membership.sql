CREATE TABLE membership_settings(id boolean PRIMARY KEY DEFAULT true CHECK(id),config jsonb NOT NULL DEFAULT '{}',permissions jsonb NOT NULL DEFAULT '{}');
INSERT INTO membership_settings DEFAULT VALUES;
CREATE TABLE membership_batches(id bigserial PRIMARY KEY,name text NOT NULL,channel text NOT NULL,note text NOT NULL,
 days int NOT NULL CHECK(days BETWEEN 1 AND 36500),deadline timestamptz,created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE membership_codes(id bigserial PRIMARY KEY,batch_id bigint NOT NULL REFERENCES membership_batches,
 digest bytea NOT NULL UNIQUE,suffix text NOT NULL,revoked_at timestamptz,redeemed_by bigint REFERENCES users,redeemed_at timestamptz,
 CHECK((redeemed_at IS NULL)=(redeemed_by IS NULL)),CHECK(revoked_at IS NULL OR redeemed_at IS NULL));
CREATE INDEX codes_batch ON membership_codes(batch_id);
CREATE TABLE membership_records(code_id bigint PRIMARY KEY REFERENCES membership_codes,user_id bigint NOT NULL REFERENCES users,
 previous_end timestamptz,new_end timestamptz NOT NULL,created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX records_user ON membership_records(user_id,created_at DESC);
