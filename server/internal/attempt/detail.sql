-- 输入：$1 为作答记录 ID，$2 为登录用户 ID。
WITH current_attempt AS (
    SELECT *
    FROM attempts
    WHERE id = $1 AND user_id = $2
),

-- 考试可以先返回各分段的时间安排，题目则要等该分段开始才开放。
sections AS (
    SELECT section.*, paper_section.title, paper_section.position AS sort_position
    FROM current_attempt AS attempt
    JOIN attempt_sections AS section ON section.attempt_id = attempt.id
    JOIN paper_sections AS paper_section ON paper_section.id = section.paper_section_id
),
visible_items AS (
    SELECT item.*, grp.section_id, grp.label, grp.instructions, paper_item.item_no
    FROM current_attempt AS attempt
    JOIN attempt_items AS item ON item.attempt_id = attempt.id
    LEFT JOIN paper_items AS paper_item ON paper_item.id = item.paper_item_id
    LEFT JOIN paper_groups AS grp ON grp.id = paper_item.group_id
    LEFT JOIN sections AS section ON section.paper_section_id = grp.section_id
    WHERE section.id IS NULL
       OR section.started_at <= now()
       OR attempt.status = 'submitted'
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
                   'end_ms',   media.end_ms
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
    SELECT item.id, item.position, item.question_id, question.type_code,
           item.section_id, item.label AS "group", item.instructions, item.item_no,
           question.prompt, question.presentation, item.selected_option_id, item.result,
           CASE WHEN material.id IS NOT NULL THEN jsonb_build_object(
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

-- 总题数覆盖整次作答，包括尚未开放的分段。
summary AS (
    SELECT count(*) AS total,
           count(*) FILTER (WHERE item.result = 'correct') AS correct,
           count(*) FILTER (WHERE item.result = 'wrong') AS wrong,
           count(*) FILTER (WHERE item.result = 'unanswered') AS unanswered
    FROM current_attempt AS attempt
    JOIN attempt_items AS item ON item.attempt_id = attempt.id
)

SELECT to_jsonb(attempt) || jsonb_build_object(
    'sections', coalesce((
        SELECT jsonb_agg(to_jsonb(section) - 'sort_position' ORDER BY section.sort_position)
        FROM sections AS section
    ), '[]'::jsonb),
    'items', coalesce((
        SELECT jsonb_agg((to_jsonb(item) - 'review_fields') || item.review_fields ORDER BY item.position)
        FROM item_details AS item
    ), '[]'::jsonb),
    'summary', (SELECT to_jsonb(summary) FROM summary)
)
FROM current_attempt AS attempt;
