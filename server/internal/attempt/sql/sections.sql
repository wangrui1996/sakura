insert into attempt_sections(attempt_id,paper_section_id,started_at)
 select $1,id,case when row_number() over(order by position)=1 then now() end
 from paper_sections s where s.paper_id=$2 and (not $3::boolean or exists(select from exam_layout x where x.section_id=s.id and x.skill<>'listening'))
