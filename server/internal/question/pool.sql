-- $1 等级、$2 能力、$3 题型、$4 来源、$9 排除列表
WITH candidates AS (
    SELECT q.id,q.material_id,q.level,t.skill,q.type_code,q.practice_position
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
    SELECT c.id,c.material_id,c.skill,c.type_code,
        CASE WHEN count(s.id)=0 THEN ARRAY[2,coalesce(c.practice_position,2147483647),c.id]
             ELSE min(s.path) FILTER (WHERE s.available AND s.kind=ANY($4::text[])) END AS path
    FROM candidates c LEFT JOIN sources s ON s.id=c.id
    GROUP BY c.id,c.material_id,c.skill,c.type_code,c.practice_position
    HAVING (count(s.id)>0 OR 'independent'=ANY($4::text[]))
       AND NOT coalesce(bool_or(s.kind IN ('past','mock') AND NOT s.kind=ANY($4::text[])),false)
), grouped AS (
    SELECT id,path,CASE WHEN skill IN ('reading','listening') OR type_code='grammar_text' THEN coalesce(material_id,-id)
                        ELSE -id END AS block_id
    FROM eligible WHERE path IS NOT NULL
)
