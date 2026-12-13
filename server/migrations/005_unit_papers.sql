-- 单元只使用试卷的编排能力。一个单元可保留历史版本，同时只发布一份。
ALTER TABLE papers DROP CONSTRAINT papers_kind_check,
    ADD COLUMN unit_id bigint REFERENCES learning_units,
    ADD CHECK (kind IN ('mock','past','unit')),
    ADD CHECK ((kind='unit') = (unit_id IS NOT NULL)),
    ADD UNIQUE (id,unit_id);
CREATE UNIQUE INDEX published_unit ON papers(unit_id) WHERE kind='unit' AND status='published';
ALTER TABLE paper_sections ALTER COLUMN duration_seconds DROP NOT NULL;

-- 旧单元答卷没有对应的历史卷面，保留其原始快照，不强行绑定到当前版本。
ALTER TABLE attempts DROP CONSTRAINT attempts_check,
    ADD CHECK (mode='unit_practice' OR ((mode IN ('mock_exam','past_exam')) = (paper_id IS NOT NULL))),
    ADD FOREIGN KEY (paper_id,unit_id) REFERENCES papers(id,unit_id),
    ADD COLUMN practice_filter jsonb;
CREATE INDEX sequential_history ON attempts(user_id,level,(practice_filter-'restart'),id)
    WHERE practice_filter IS NOT NULL;
CREATE INDEX paper_question_lookup ON paper_items(question_id);
CREATE INDEX vocabulary_question_lookup ON vocabulary_questions(question_id);
CREATE INDEX grammar_question_lookup ON grammar_questions(question_id);

CREATE VIEW paper_layout AS
SELECT s.paper_id,s.id section_id,g.id group_id,g.label,g.instructions,i.id paper_item_id,
       i.item_no,i.question_id,s.position section_pos,g.position group_pos,i.position item_pos
FROM paper_sections s JOIN paper_groups g ON g.section_id=s.id JOIN paper_items i ON i.group_id=g.id;

-- 与原 validate_paper 的非空、等级、发布状态校验配合使用。
CREATE FUNCTION check_paper_mode() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.status <> 'published' THEN RETURN NEW; END IF;
    IF NEW.kind='unit' THEN
        IF NOT EXISTS (SELECT FROM learning_units WHERE id=NEW.unit_id AND level=NEW.level)
           OR EXISTS (SELECT FROM paper_layout l JOIN questions q ON q.id=l.question_id
                      JOIN question_types t ON t.code=q.type_code JOIN learning_units u ON u.id=NEW.unit_id
                      WHERE l.paper_id=NEW.id AND t.skill<>u.skill)
           OR EXISTS (SELECT FROM paper_layout WHERE paper_id=NEW.id GROUP BY question_id HAVING count(*)>1)
        THEN RAISE EXCEPTION 'Invalid unit level, skill or duplicate question'; END IF;
    ELSIF EXISTS (SELECT FROM paper_sections WHERE paper_id=NEW.id AND duration_seconds IS NULL)
    THEN RAISE EXCEPTION 'Exam sections require a duration'; END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER check_paper_mode BEFORE INSERT OR UPDATE ON papers
    FOR EACH ROW EXECUTE FUNCTION check_paper_mode();

CREATE VIEW available_papers AS
SELECT p.* FROM papers p LEFT JOIN learning_units u ON u.id=p.unit_id
WHERE p.status='published' AND (p.kind<>'unit' OR p.level=u.level)
AND NOT EXISTS (
    SELECT FROM paper_layout l JOIN questions q ON q.id=l.question_id
    JOIN question_types t ON t.code=q.type_code
    WHERE l.paper_id=p.id AND (q.status<>'published' OR q.level<>p.level
        OR (p.kind='unit' AND t.skill<>u.skill))
);

-- 原关联逐单元转为一段一组。保留原编号，含未发布或错配题的整卷留在草稿。
DO $$
DECLARE
    u record;
    pid bigint;
    sid bigint;
    gid bigint;
BEGIN
    FOR u IN SELECT * FROM learning_units x WHERE EXISTS
        (SELECT FROM unit_questions WHERE unit_id=x.id) ORDER BY x.id
    LOOP
        INSERT INTO papers(level,kind,title,unit_id) VALUES(u.level,'unit',u.title,u.id) RETURNING id INTO pid;
        INSERT INTO paper_sections(paper_id,title,position) VALUES(pid,u.title,1) RETURNING id INTO sid;
        INSERT INTO paper_groups(section_id,label,position) VALUES(sid,'单元练习',1) RETURNING id INTO gid;
        INSERT INTO paper_items(group_id,question_id,item_no,position)
            SELECT gid,question_id,position::text,position FROM unit_questions WHERE unit_id=u.id;
        IF NOT EXISTS (SELECT FROM unit_questions l JOIN questions q ON q.id=l.question_id
            JOIN question_types t ON t.code=q.type_code WHERE l.unit_id=u.id AND
            (q.status<>'published' OR q.level<>u.level OR t.skill<>u.skill))
        THEN UPDATE papers SET status='published' WHERE id=pid;
        ELSE RAISE NOTICE 'Unit % migrated as draft paper %',u.id,pid;
        END IF;
    END LOOP;
END;
$$;
DROP TABLE unit_questions;
-- 只读视图兼容原有单元列表和数量查询，不再维护第二套编排。
CREATE VIEW unit_questions AS
SELECT p.unit_id,l.*,row_number() OVER (PARTITION BY p.id ORDER BY section_pos,group_pos,item_pos) AS position
FROM available_papers p JOIN paper_layout l ON l.paper_id=p.id WHERE p.kind='unit';

-- 独立题未指定顺序时按 ID 排序。
ALTER TABLE questions ADD COLUMN practice_position integer CHECK (practice_position>0);

CREATE VIEW example_sources AS
SELECT v.unit_id,v.position point_pos,l.position item_pos,l.question_id
FROM vocabulary_items v JOIN vocabulary_questions l ON l.vocabulary_id=v.id
UNION ALL
SELECT g.unit_id,g.position,l.position,l.question_id
FROM grammar_points g JOIN grammar_questions l ON l.grammar_id=g.id;
