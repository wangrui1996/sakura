-- Replace the old per-feature switches with config.benefits.
ALTER TABLE membership_settings DROP COLUMN permissions;
ALTER TABLE attempts ADD COLUMN without_listening boolean NOT NULL DEFAULT false;
CREATE INDEX attempts_user_submitted ON attempts(user_id,submitted_at DESC);

-- Filter by actual question type before building section lists or numbering pages.
CREATE VIEW exam_layout AS
SELECT l.*,t.skill FROM paper_layout l
JOIN questions q ON q.id=l.question_id
JOIN question_types t ON t.code=q.type_code;
