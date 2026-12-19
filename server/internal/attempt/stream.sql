-- grouped 由题库模块提供。个人错题本和收藏夹允许复习曾经做过的真题。
, personal AS (
    SELECT q.id,ARRAY[q.id] AS path,
           CASE WHEN t.skill IN ('reading','listening') OR q.type_code='grammar_text' THEN coalesce(q.material_id,-q.id) ELSE -q.id END block_id
    FROM questions q JOIN question_types t ON t.code=q.type_code
    WHERE ($12::bigint=0 OR q.id=$12) AND $11::text <> 'specialized' AND q.level=$1 AND q.status IN ('published','archived')
      AND ($2='' OR t.skill=$2) AND ($3='' OR q.type_code=$3)
), pool AS (
    SELECT * FROM grouped WHERE $11='specialized'
    UNION ALL SELECT id,path,block_id FROM personal
), history AS (
    SELECT g.*,last.result,m.last_wrong_at,m.resolved_at,m.wrong_count,f.question_id IS NOT NULL AS favorite
    FROM pool g
    LEFT JOIN user_mistakes m ON m.user_id=$5 AND m.question_id=g.id
    LEFT JOIN user_favorites f ON f.user_id=$5 AND f.question_id=g.id
    LEFT JOIN LATERAL (
        SELECT i.result FROM attempt_items i JOIN attempts a ON a.id=i.attempt_id
        WHERE a.user_id=$5 AND i.question_id=g.id AND i.result IN ('correct','wrong')
        ORDER BY i.answered_at DESC,i.id DESC LIMIT 1
    ) last ON true
    WHERE NOT EXISTS (SELECT FROM attempt_items i WHERE i.attempt_id=$10 AND i.question_id=g.id)
), filtered AS (
    SELECT * FROM history WHERE CASE $6::text
        WHEN 'smart' THEN result IS DISTINCT FROM 'correct' AND resolved_at IS NULL
        WHEN 'new' THEN result IS NULL
        WHEN 'wrong' THEN result='wrong'
        WHEN 'pending' THEN wrong_count >= $13::int AND resolved_at IS NULL AND ($14::int=0 OR last_wrong_at>=now()-make_interval(days=>$14))
        WHEN 'exclude_correct' THEN result IS DISTINCT FROM 'correct'
        WHEN 'favorites' THEN favorite
        WHEN 'all' THEN true ELSE false END
), picked AS (
    SELECT block_id, max(CASE WHEN $6='smart' AND result='wrong' THEN 1 ELSE 0 END) AS priority,
           CASE WHEN $7::text='errors' THEN max(coalesce(wrong_count,0)) ELSE 0 END AS errors,
           CASE WHEN $7='recent' THEN max(last_wrong_at) END AS newest,
           CASE WHEN $7='random' THEN random() ELSE 0 END AS shuffle,min(path) AS first_path
    FROM filtered GROUP BY block_id
    ORDER BY priority DESC,errors DESC,newest DESC,shuffle,first_path,block_id LIMIT $8
), selection AS (
    SELECT g.id,g.favorite,row_number() OVER (ORDER BY b.priority DESC,b.errors DESC,b.newest DESC,b.shuffle,
        b.first_path,b.block_id,g.path,g.id) AS pos
    FROM filtered g JOIN picked b USING(block_id)
)
