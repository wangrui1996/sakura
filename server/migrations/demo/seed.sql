-- 可选的 N3 原创阅读体验卷。两道小题共享同一份领取通知，正确答案均为原卷选项 2。
DO $$
DECLARE
    v_question_id bigint;
    v_material_id bigint;
    v_paper_id bigint;
    v_section_id bigint;
    v_group_id bigint;
    prompts text[] := ARRAY[
        '荷物はいつ受け取れますか。',
        '荷物を受け取るには何が必要ですか。'
    ];
    options text[][] := ARRAY[
        ['午前九時', '午後三時', '午後六時'],
        ['学生証', '予約番号', '印鑑']
    ];
BEGIN
    -- 多个服务同时启动时串行检查，避免重复导入同一套体验卷。
    PERFORM pg_advisory_xact_lock(73216032);
    IF EXISTS (SELECT 1 FROM papers WHERE title = 'N3 原创阅读体验卷' AND version = 1) THEN
        RETURN;
    END IF;

    INSERT INTO materials (title, content)
    VALUES (
        '荷物の受け取り',
        '[{"type":"text","text":"荷物は午後三時から受付でお渡しします。予約番号を係員にお知らせください。"}]'
    )
    RETURNING id INTO v_material_id;

    -- 先建草稿试卷及其五分钟阅读分段，在同一个大题下编排两道小题。
    INSERT INTO papers (level, kind, title)
    VALUES ('N3', 'mock', 'N3 原创阅读体验卷')
    RETURNING id INTO v_paper_id;

    INSERT INTO paper_sections (paper_id, title, position, duration_seconds)
    VALUES (v_paper_id, '読解', 1, 300)
    RETURNING id INTO v_section_id;

    INSERT INTO paper_groups (section_id, label, instructions, position)
    VALUES (v_section_id, '問題1', '次の文章を読んでください。', 1)
    RETURNING id INTO v_group_id;

    FOR question_no IN 1..2 LOOP
        INSERT INTO questions (level, type_code, material_id, prompt, explanation)
        VALUES (
            'N3', 'reading_short', v_material_id, prompts[question_no],
            CASE question_no
                WHEN 1 THEN '「午後三時から」说明领取时间。'
                ELSE '领取时需要告知预约编号。'
            END
        )
        RETURNING id INTO v_question_id;

        FOR option_no IN 1..3 LOOP
            INSERT INTO question_options (question_id, source_no, content, is_correct)
            VALUES (v_question_id, option_no, options[question_no][option_no], option_no = 2);
        END LOOP;

        UPDATE questions SET status = 'published'
        WHERE id = v_question_id;

        INSERT INTO paper_items (group_id, question_id, item_no, position)
        VALUES (v_group_id, v_question_id, question_no::text, question_no);
    END LOOP;

    -- 题目和选项齐备后发布整卷，此时触发分段、大题及题目等级校验。
    UPDATE papers SET status = 'published' WHERE id = v_paper_id;
END;
$$;
