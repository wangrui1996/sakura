select jsonb_build_object(
 'result',i.result,'correct_option_id',i.correct_option_id,
 'explanation',q.explanation,'transcript',m.transcript,
 'subtitles',coalesce((select jsonb_agg(jsonb_build_object(
    'asset_id',mm.asset_id,'role',mm.role,'start_ms',mm.start_ms,
    'end_ms',mm.end_ms,'duration_ms',a.duration_ms) order by mm.position)
    from material_media mm join media_assets a on a.id=mm.asset_id
    where mm.material_id=m.id and mm.role='subtitle'),'[]'::jsonb))
 from attempt_items i join questions q on q.id=i.question_id left join materials m on m.id=q.material_id where i.id=$1
