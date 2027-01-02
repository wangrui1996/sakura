with removed as (delete from attempts where id=$1 and not exists(select from attempt_items where attempt_id=$1) returning id)
 update attempts set status='submitted',submitted_at=clock_timestamp() where id=$1 and not exists(select from removed)
