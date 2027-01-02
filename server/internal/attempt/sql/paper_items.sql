INSERT INTO attempt_items (attempt_id, paper_item_id, question_id, correct_option_id, position, option_order)
SELECT $1, i.paper_item_id, i.question_id,
       (SELECT id FROM question_options WHERE question_id = i.question_id AND is_correct),
       row_number() OVER (ORDER BY i.section_pos,i.group_pos,i.item_pos),
       ARRAY(SELECT id FROM question_options WHERE question_id = i.question_id ORDER BY source_no)
FROM exam_layout i JOIN available_papers p ON p.id=i.paper_id
WHERE i.paper_id=$2 and (not $5::boolean or i.skill<>'listening') and ($3::bigint=0 or exists(
    select from attempts src join attempt_items old on old.attempt_id=src.id
    where src.id=$3 and src.user_id=$4 and src.mode='unit_practice' and src.paper_id=$2
      and src.status='submitted' and old.paper_item_id=i.paper_item_id and old.result='wrong'
))
