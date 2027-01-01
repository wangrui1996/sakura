-- 输入：$1 为作答记录 ID，$2 为登录用户 ID。
WITH current_attempt AS (
    SELECT a.*, u.title AS unit_title,u.skill AS unit_skill,p.title AS paper_title, p.exam_year, p.exam_month, clock_timestamp() AS server_now
    FROM attempts a LEFT JOIN papers p ON p.id=a.paper_id LEFT JOIN learning_units u ON u.id=a.unit_id
    WHERE a.id = $1 AND a.user_id = $2
),

-- 仅当前已开始且未提交的阶段可以作答，建议时长不影响访问。
sections AS (
    SELECT section.*, paper_section.title, paper_section.duration_seconds, paper_section.position AS sort_position
    FROM current_attempt AS attempt
    JOIN attempt_sections AS section ON section.attempt_id = attempt.id
    JOIN paper_sections AS paper_section ON paper_section.id = section.paper_section_id
),
all_visible AS (
    SELECT item.*,
           CASE WHEN attempt.mode='unit_practice' THEN (SELECT q.material_id FROM questions q WHERE q.id=item.question_id) END AS block_material,
           grp.id AS group_id, grp.section_id, grp.label, grp.instructions, paper_item.item_no,
           row_number() OVER (PARTITION BY grp.section_id ORDER BY item.position, item.id) AS section_no
    FROM current_attempt AS attempt
    JOIN attempt_items AS item ON item.attempt_id = attempt.id
    LEFT JOIN paper_items AS paper_item ON paper_item.id = item.paper_item_id
    LEFT JOIN paper_groups AS grp ON grp.id = paper_item.group_id
    WHERE attempt.status = 'submitted' OR attempt.mode NOT IN ('past_exam','mock_exam')
       OR EXISTS (SELECT 1 FROM sections s WHERE s.paper_section_id=grp.section_id
                   AND s.started_at IS NOT NULL AND s.submitted_at IS NULL)
),

-- 先分页，再读取选项、媒体、正文。$4 为 0 时仅同步答题卡，NULL 用于练习或复盘。
visible_items AS (
    SELECT * FROM all_visible ORDER BY position, id
    LIMIT /*unit_limit*/ OFFSET $3::int
),

-- 选项使用开练时保存的顺序，同一道题在不同练习中可以有不同的展示顺序。
item_options AS (
    SELECT item.id AS item_id,
           jsonb_agg(
               jsonb_build_object('id', opt.id, 'source_no', opt.source_no, 'content', opt.content)
               ORDER BY array_position(item.option_order, opt.id)
           ) AS options
    FROM visible_items AS item
    JOIN question_options AS opt ON opt.question_id = item.question_id AND opt.id = ANY(item.option_order)
    GROUP BY item.id
),

-- 同一份材料可供多题使用。字幕是否可见取决于当前小题是否已判分。
item_media AS (
    SELECT item.id AS item_id,
           jsonb_agg(
               jsonb_build_object(
                   'asset_id', media.asset_id,
                   'role',     media.role,
                   'start_ms', media.start_ms,
                   'end_ms',   media.end_ms,
                   'duration_ms', (SELECT duration_ms FROM media_assets WHERE id=media.asset_id)
               ) ORDER BY media.position
           ) AS media
    FROM visible_items AS item
    JOIN questions AS question ON question.id = item.question_id
    JOIN material_media AS media ON media.material_id = question.material_id
    WHERE media.role <> 'subtitle' OR item.result IS NOT NULL
    GROUP BY item.id
),

-- 一行对应一题；列名即接口字段名。已判分的题额外附带答案和原文。
item_details AS (
    SELECT EXISTS(SELECT FROM user_favorites f WHERE f.user_id=$2 AND f.question_id=item.question_id) AS favorite, item.id, item.position, item.section_no, item.question_id, question.type_code, (SELECT skill FROM question_types WHERE code=question.type_code) AS skill,
           item.group_id, question.material_id,
           CASE WHEN (SELECT mode FROM current_attempt)='unit_practice' THEN EXISTS(
             SELECT FROM example_sources e WHERE e.unit_id=(SELECT unit_id FROM current_attempt) AND e.question_id=item.question_id
           ) END AS has_points,
           item.section_id, item.label AS "group", item.instructions, item.item_no,
           question.prompt, question.presentation, item.selected_option_id, item.result,
           CASE WHEN material.id IS NOT NULL THEN jsonb_build_object(
               'id', material.id,
               'has_analysis', (SELECT status='submitted' OR mode NOT IN ('past_exam','mock_exam') FROM current_attempt)
                   AND EXISTS(SELECT FROM reading_analyses ra WHERE ra.material_id=material.id),
               'title',   material.title,
               'content', material.content,
               'media',   coalesce(item_media.media, '[]'::jsonb)
           ) END AS material,
           item_options.options,
           CASE WHEN item.result IS NOT NULL THEN jsonb_build_object(
               'correct_option_id', item.correct_option_id,
               'explanation',       question.explanation,
               'transcript',        material.transcript
           ) ELSE '{}'::jsonb END AS review_fields
    FROM visible_items AS item
    JOIN questions AS question ON question.id = item.question_id
    LEFT JOIN materials AS material ON material.id = question.material_id
    LEFT JOIN item_options ON item_options.item_id = item.id
    LEFT JOIN item_media ON item_media.item_id = item.id
),

-- 统计整卷，不受当前分页影响。
summary AS (
    SELECT count(*) AS total,
           count(*) FILTER (WHERE item.result = 'correct') AS correct,
           count(*) FILTER (WHERE item.result = 'wrong') AS wrong,
           count(*) FILTER (WHERE item.result = 'unanswered') AS unanswered
    FROM current_attempt AS attempt
    JOIN attempt_items AS item ON item.attempt_id = attempt.id
)

SELECT (to_jsonb(attempt) - 'exam_key_hash' - 'session_version' - 'exam_scope') || jsonb_build_object(
    'sections', coalesce((
        SELECT jsonb_agg(to_jsonb(section) - 'sort_position' ORDER BY section.sort_position)
        FROM sections AS section
    ), '[]'::jsonb),
    'items', coalesce((
        SELECT jsonb_agg(
            (to_jsonb(item) - 'review_fields') || item.review_fields
            ORDER BY item.position, item.id)
        FROM item_details AS item
    ), '[]'::jsonb),
    'summary', (SELECT to_jsonb(summary) FROM summary)
) || CASE WHEN $4::int IS NULL OR attempt.practice_filter ? 'scope' THEN '{}'::jsonb ELSE jsonb_build_object(
    'item_index', CASE WHEN attempt.mode='unit_practice' THEN (
        SELECT jsonb_agg(jsonb_build_object('id',id,'position',position,'answered_at',answered_at) ORDER BY position)
        FROM all_visible
    ) ELSE coalesce((
        SELECT jsonb_agg(jsonb_build_object(
            'id', i.id, 'position', i.position, 'section_id', i.section_id, 'skill', (SELECT skill FROM question_types WHERE code=q.type_code),
            'section_no', i.section_no, 'group_id', i.group_id, 'group', i.label, 'item_no', i.item_no,
            'selected_option_id', i.selected_option_id, 'answered_at',i.answered_at,
            'audio_clips', (
                SELECT jsonb_agg(jsonb_build_object(
                    'asset_id', m.asset_id, 'start_ms', m.start_ms,
                    'end_ms', m.end_ms, 'duration_ms', a.duration_ms
                ) ORDER BY m.position)
                FROM material_media m JOIN media_assets a ON a.id = m.asset_id
                WHERE m.material_id = q.material_id AND m.role = 'audio'
            )
        ) ORDER BY i.position, i.id)
        FROM all_visible i JOIN questions q ON q.id = i.question_id
    ), '[]'::jsonb) END
) END
FROM current_attempt AS attempt;
