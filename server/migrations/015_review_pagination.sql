CREATE INDEX attempts_user_recent ON attempts(user_id, id DESC);
CREATE INDEX attempts_paper_recent ON attempts(user_id, paper_id, status, id DESC)
    WHERE paper_id IS NOT NULL;
DROP INDEX mistakes_pending;
CREATE INDEX mistakes_pending ON user_mistakes(user_id, last_wrong_at DESC, question_id DESC)
    WHERE resolved_at IS NULL;
CREATE INDEX favorites_recent ON user_favorites(user_id, created_at DESC, question_id DESC);
