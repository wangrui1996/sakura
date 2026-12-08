-- 已出现在答卷里的选项要能继续显示。文字可以校正，题目归属固定。
CREATE FUNCTION protect_used_option() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF NEW.question_id <> OLD.question_id OR NEW.id <> OLD.id THEN
            RAISE EXCEPTION 'Create a new option to change its identity or question';
        END IF;
        RETURN NEW;
    END IF;
    IF EXISTS (
        SELECT 1 FROM attempt_items WHERE question_id = OLD.question_id AND OLD.id = ANY(option_order)
    ) THEN
        RAISE EXCEPTION 'An attempt still uses option %', OLD.id;
    END IF;
    RETURN OLD;
END;
$$;
CREATE TRIGGER protect_used_option BEFORE UPDATE OF question_id, id OR DELETE ON question_options
    FOR EACH ROW EXECUTE FUNCTION protect_used_option();

-- 任一材料引用了资源，资源记录就受到保护，草稿材料也计入。
CREATE FUNCTION protect_asset() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM material_media WHERE asset_id = OLD.id
    ) THEN
        RAISE EXCEPTION 'Create a new asset or unlink draft materials first';
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER protect_asset
    BEFORE UPDATE OR DELETE ON media_assets
    FOR EACH ROW EXECUTE FUNCTION protect_asset();

-- 已发布和已归档的试卷允许切换这两种状态。修改卷面信息需要创建新版本。
CREATE FUNCTION protect_paper() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.status IN ('published', 'archived') AND (
        NEW.status = 'draft'
        OR (to_jsonb(NEW) - 'status') <> (to_jsonb(OLD) - 'status')
    ) THEN
        RAISE EXCEPTION 'Create a new paper version';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER protect_paper
    BEFORE UPDATE ON papers
    FOR EACH ROW EXECUTE FUNCTION protect_paper();

-- 沿分段、大题或小题的父级找到试卷。移动记录时，原试卷和目标试卷都必须是草稿。
CREATE FUNCTION protect_paper_structure() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    locked boolean;
BEGIN
    IF TG_TABLE_NAME = 'paper_sections' THEN
        SELECT EXISTS (
            SELECT 1 FROM papers
            WHERE status <> 'draft' AND id IN (OLD.paper_id, NEW.paper_id)
        ) INTO locked;
    ELSIF TG_TABLE_NAME = 'paper_groups' THEN
        SELECT EXISTS (
            SELECT 1
            FROM paper_sections AS section
            JOIN papers AS paper ON paper.id = section.paper_id
            WHERE paper.status <> 'draft' AND section.id IN (OLD.section_id, NEW.section_id)
        ) INTO locked;
    ELSE
        SELECT EXISTS (
            SELECT 1
            FROM paper_groups AS grp
            JOIN paper_sections AS section ON section.id = grp.section_id
            JOIN papers AS paper ON paper.id = section.paper_id
            WHERE paper.status <> 'draft' AND grp.id IN (OLD.group_id, NEW.group_id)
        ) INTO locked;
    END IF;

    IF locked THEN
        RAISE EXCEPTION 'Clone the published paper before editing its structure';
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER protect_sections
    BEFORE INSERT OR UPDATE OR DELETE ON paper_sections
    FOR EACH ROW EXECUTE FUNCTION protect_paper_structure();

CREATE TRIGGER protect_groups
    BEFORE INSERT OR UPDATE OR DELETE ON paper_groups
    FOR EACH ROW EXECUTE FUNCTION protect_paper_structure();

CREATE TRIGGER protect_items
    BEFORE INSERT OR UPDATE OR DELETE ON paper_items
    FOR EACH ROW EXECUTE FUNCTION protect_paper_structure();
