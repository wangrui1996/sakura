-- Check the owner's attempt only when public delivery is unavailable.
select ma.storage_key,ma.mime_type
from media_assets ma
where ma.id=$1 and case
 when exists(select 1 from material_media mm join questions q on q.material_id=mm.material_id
 where mm.asset_id=ma.id and q.status='published' and mm.role<>'subtitle')
 and not exists(select 1 from material_media mm where mm.asset_id=ma.id and mm.role='subtitle') then true
 when $2::bigint>0 then exists (
    select 1 from material_media mm
 join questions q on q.material_id=mm.material_id join attempt_items ai on ai.question_id=q.id join attempts a on a.id=ai.attempt_id
 left join paper_items pi on pi.id=ai.paper_item_id left join paper_groups g on g.id=pi.group_id
 left join attempt_sections sec on sec.attempt_id=a.id and sec.paper_section_id=g.section_id
 where mm.asset_id=ma.id and a.user_id=$2 and (sec.id is null or (sec.started_at is not null and sec.submitted_at is null) or a.status='submitted') and (mm.role<>'subtitle' or ai.result is not null)
 )
 else false
end
