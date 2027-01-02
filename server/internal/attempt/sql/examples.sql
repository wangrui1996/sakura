INSERT INTO attempt_items
(attempt_id,question_id,correct_option_id,position,option_order)
SELECT $2,q.id,(SELECT id FROM question_options WHERE question_id=q.id AND is_correct),
    l.position,ARRAY(SELECT id FROM question_options WHERE question_id=q.id ORDER BY source_no)
