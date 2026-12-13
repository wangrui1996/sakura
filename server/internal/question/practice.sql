-- $1 等级，$2 能力，$3 题型，$4 来源，$5 随机，$6 上限，$7 偏移，
-- $8 按材料计数，$9 排除已练的题目。先判定全部来源，再按用户选择取最早位置。
WITH candidates AS (
    SELECT q.id,q.material_id,q.level,t.skill,q.practice_position
    FROM questions q JOIN question_types t ON t.code=q.type_code
    WHERE q.level=$1 AND ($2='' OR t.skill=$2) AND ($3='' OR q.type_code=$3)
      AND q.status='published' AND q.id<>ALL($9::bigint[])
), sources AS (
    SELECT c.id,'example' AS kind,true AS available,
           ARRAY[1,u.position,u.id,0,e.point_pos,e.item_pos]::bigint[] AS path
    FROM candidates c JOIN example_sources e ON e.question_id=c.id
    JOIN learning_units u ON u.id=e.unit_id AND c.level=u.level AND c.skill=u.skill
    UNION ALL
    SELECT id,'independent',true,ARRAY[2,practice_position,id]
    FROM candidates WHERE practice_position IS NOT NULL
    UNION ALL
    SELECT c.id,p.kind,a.id IS NOT NULL,
        CASE p.kind
          WHEN 'unit' THEN ARRAY[1,u.position,u.id,1]
          WHEN 'past' THEN ARRAY[3,coalesce(p.exam_year,9999),coalesce(p.exam_month,13),p.id]
          ELSE ARRAY[4,p.id]
        END || ARRAY[l.section_pos,l.group_pos,l.item_pos]::bigint[]
    FROM candidates c JOIN paper_layout l ON l.question_id=c.id
    JOIN papers p ON p.id=l.paper_id LEFT JOIN learning_units u ON u.id=p.unit_id
    LEFT JOIN available_papers a ON a.id=p.id
), eligible AS (
    SELECT c.id,c.material_id,c.skill,
        CASE WHEN count(s.id)=0 THEN ARRAY[2,coalesce(c.practice_position,2147483647),c.id]
             ELSE min(s.path) FILTER (WHERE s.available AND s.kind=ANY($4::text[])) END AS path
    FROM candidates c LEFT JOIN sources s ON s.id=c.id
    GROUP BY c.id,c.material_id,c.skill,c.practice_position
    HAVING (count(s.id)>0 OR 'independent'=ANY($4::text[]))
       AND NOT coalesce(bool_or(s.kind IN ('past','mock') AND NOT s.kind=ANY($4::text[])),false)
), grouped AS (
    SELECT id,path,CASE WHEN skill IN ('reading','listening') THEN coalesce(material_id,-id)
                        ELSE -id END AS block_id
    FROM eligible WHERE path IS NOT NULL
), blocks AS (
    SELECT block_id,min(path) AS first_path,
           CASE WHEN $5::boolean THEN random() ELSE 0 END AS shuffle
    FROM grouped GROUP BY block_id
), numbered AS (
    SELECT g.id,
           dense_rank() OVER w AS block_no,
           row_number() OVER (ORDER BY b.shuffle,b.first_path,b.block_id,g.path,g.id) AS pos
    FROM grouped g JOIN blocks b USING(block_id)
    WINDOW w AS (ORDER BY b.shuffle,b.first_path,b.block_id)
), selection AS (
    SELECT id,pos FROM numbered
    WHERE CASE WHEN $8::boolean THEN block_no ELSE pos END > $7::bigint
      AND CASE WHEN $8::boolean THEN block_no ELSE pos END <= $7::bigint+$6::bigint
)
