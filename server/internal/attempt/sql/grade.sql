-- A NULL item grades the entire submission. Replays cannot count a graded item twice.
WITH graded AS (
    UPDATE attempt_items i
    SET result = CASE
        WHEN i.selected_option_id IS NULL THEN 'unanswered'
        WHEN i.selected_option_id = i.correct_option_id THEN 'correct'
        ELSE 'wrong' END
    WHERE i.attempt_id = $1 AND ($2::bigint IS NULL OR i.id = $2) AND i.result IS NULL
    RETURNING i.question_id, i.result
), resolved AS (
    -- Only an immediate practice answer can resolve a previous mistake.
    UPDATE user_mistakes m SET resolved_at = now()
    FROM graded g
    WHERE $2::bigint IS NOT NULL AND g.result = 'correct'
      AND m.user_id = $3 AND m.question_id = g.question_id AND m.resolved_at IS NULL
)
INSERT INTO user_mistakes(user_id, question_id, wrong_count, last_wrong_at)
SELECT $3, question_id, count(*)::int, now()
FROM graded WHERE result = 'wrong'
GROUP BY question_id ORDER BY question_id
ON CONFLICT (user_id, question_id) DO UPDATE
SET wrong_count = user_mistakes.wrong_count + excluded.wrong_count,
    last_wrong_at = excluded.last_wrong_at,
    resolved_at = NULL
