select s.paper_section_id,s.started_at is not null,count(*) over()=1
 from attempt_sections s join paper_sections ps on ps.id=s.paper_section_id
 where s.attempt_id=$1 and s.submitted_at is null order by ps.position limit 1
