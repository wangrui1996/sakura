insert into practice_retries(item_id,option_id,correct)
 select i.id,$4,$4=i.correct_option_id from attempt_items i join attempts a on i.attempt_id=a.id
 where a.user_id=$1 and a.id=$2 and i.id=$3 and a.status='active' and (i.practice_page is not null or a.mode='unit_practice')
 and i.result in ('correct','wrong') and $4=any(i.option_order) returning correct
