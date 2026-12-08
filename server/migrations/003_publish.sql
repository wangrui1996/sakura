-- 在事务结束时检查，允许一个事务中先取消旧答案、再设置新答案。
CREATE FUNCTION check_single_choice() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    target_id bigint;
BEGIN
    IF TG_TABLE_NAME = 'questions' THEN
        target_id := NEW.id;
    ELSIF TG_OP = 'DELETE' THEN
        target_id := OLD.question_id;
    ELSE
        target_id := NEW.question_id;
    END IF;

    -- 归档题可能仍在真题卷或错题本中使用。草稿可分次录入。
    PERFORM 1 FROM questions AS q
    WHERE q.id = target_id AND (
        q.status IN ('published', 'archived')
        OR EXISTS (
            SELECT 1 FROM paper_items i
            JOIN paper_groups g ON g.id = i.group_id
            JOIN paper_sections s ON s.id = g.section_id
            JOIN papers p ON p.id = s.paper_id
            WHERE i.question_id = q.id AND p.status = 'published'
        )
    ) FOR UPDATE;
    IF FOUND AND NOT EXISTS (
        SELECT 1 FROM question_options WHERE question_id = target_id
        HAVING count(*) >= 2 AND count(*) FILTER (WHERE is_correct) = 1
    ) THEN
        RAISE EXCEPTION 'Published question % needs two or more options and exactly one answer', target_id;
    END IF;
    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER validate_question
    AFTER INSERT OR UPDATE OF status ON questions DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION check_single_choice();
CREATE CONSTRAINT TRIGGER validate_options
    AFTER INSERT OR UPDATE OR DELETE ON question_options DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION check_single_choice();

-- 草稿允许逐步录入。发布时，每个计时分段和大题都应包含可用的小题。
CREATE FUNCTION validate_paper() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.status = 'published' AND (
        NOT EXISTS (
            SELECT 1
            FROM paper_sections
            WHERE paper_id = NEW.id
        )
        OR EXISTS (
            -- LEFT JOIN 保留空分段和空大题，两者在这里都表现为 item.id 为空。
            SELECT 1
            FROM paper_sections AS section
            LEFT JOIN paper_groups AS grp ON grp.section_id = section.id
            LEFT JOIN paper_items AS item ON item.group_id = grp.id
            LEFT JOIN questions AS question ON question.id = item.question_id
            WHERE section.paper_id = NEW.id
              AND (
                  item.id IS NULL
                  OR question.level <> NEW.level
                  OR question.status <> 'published'
              )
        )
    ) THEN
        RAISE EXCEPTION 'Paper must contain published questions of its level in every section and group';
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER validate_paper
    BEFORE INSERT OR UPDATE ON papers
    FOR EACH ROW EXECUTE FUNCTION validate_paper();
