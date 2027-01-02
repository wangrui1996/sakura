insert into attempt_items(attempt_id,question_id,correct_option_id,position,option_order,practice_page)
 select $10,s.id,(select id from question_options where question_id=s.id and is_correct),
 $16::int+s.pos,array(select id from question_options where question_id=s.id order by source_no),$15 from selection s
