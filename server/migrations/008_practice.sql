CREATE TABLE practice_preferences (
    user_id bigint REFERENCES users ON DELETE CASCADE,
    level jlpt_level NOT NULL,
    skill text CHECK (skill IN ('vocabulary','grammar','reading','listening')),
    settings jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY(user_id,level,skill)
);
ALTER TABLE attempt_items ADD COLUMN practice_page integer CHECK (practice_page > 0);
CREATE INDEX practice_pages ON attempt_items(attempt_id,practice_page) WHERE practice_page IS NOT NULL;
CREATE INDEX practice_history ON attempt_items(question_id,answered_at DESC,id DESC) WHERE result IN ('correct','wrong');
CREATE UNIQUE INDEX practice_round_question ON attempt_items(attempt_id,question_id) WHERE practice_page IS NOT NULL;
CREATE TABLE practice_retries (
    id bigserial PRIMARY KEY,
    item_id bigint NOT NULL REFERENCES attempt_items ON DELETE CASCADE,
    option_id bigint NOT NULL REFERENCES question_options,
    correct boolean NOT NULL,
    answered_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX practice_retries_item ON practice_retries(item_id);
