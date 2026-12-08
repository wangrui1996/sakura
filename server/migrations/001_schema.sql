CREATE DOMAIN jlpt_level AS text CHECK (VALUE IN ('N1', 'N2', 'N3', 'N4', 'N5'));

-- 账号的目标等级用于筛选新练习。开始作答时会另存当次等级。
CREATE TABLE users (
    id bigserial PRIMARY KEY,
    login_name text UNIQUE NOT NULL,
    password_hash text NOT NULL,
    target_level jlpt_level NOT NULL
);

CREATE TABLE user_sessions (
    token_hash bytea PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users,
    expires_at timestamptz NOT NULL
);

-- 题型按能力分类；等级映射决定某一级别可以练哪些题型。
CREATE TABLE question_types (
    code text PRIMARY KEY,
    skill text NOT NULL,
    name_ja text NOT NULL,
    name_zh text NOT NULL
);

CREATE TABLE level_question_types (
    level jlpt_level,
    type_code text REFERENCES question_types,
    PRIMARY KEY (level, type_code)
);

-- 公共材料可供多道小题使用，例如一篇阅读文章或一段对话。
CREATE TABLE materials (
    id bigserial PRIMARY KEY,
    title text NOT NULL DEFAULT '',
    content jsonb NOT NULL DEFAULT '[]',
    transcript text NOT NULL DEFAULT ''
);

CREATE TABLE media_assets (
    id bigserial PRIMARY KEY,
    storage_key text UNIQUE NOT NULL,
    mime_type text NOT NULL,
    duration_ms integer CHECK (duration_ms > 0)
);

-- 同一音频可按毫秒区间分配给多题；起止时间均为空表示引用整个资源。
CREATE TABLE material_media (
    id bigserial PRIMARY KEY,
    material_id bigint NOT NULL REFERENCES materials,
    asset_id bigint NOT NULL REFERENCES media_assets,
    role text NOT NULL CHECK (role IN ('audio', 'image', 'subtitle')),
    position int NOT NULL,
    start_ms int,
    end_ms int,
    UNIQUE (material_id, position),
    CHECK (
        (start_ms IS NULL AND end_ms IS NULL)
        OR (start_ms IS NOT NULL AND end_ms IS NOT NULL AND start_ms >= 0 AND end_ms > start_ms)
    )
);

-- 切片的终点不能超过媒体文件的已知时长。
CREATE FUNCTION validate_clip() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.end_ms IS NOT NULL AND NOT EXISTS (
        SELECT 1
        FROM media_assets
        WHERE id = NEW.asset_id AND duration_ms >= NEW.end_ms
    ) THEN
        RAISE EXCEPTION 'invalid media interval';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER validate_clip
    BEFORE INSERT OR UPDATE ON material_media
    FOR EACH ROW EXECUTE FUNCTION validate_clip();

-- 题目保存题干和材料；试卷、作答、收藏和错题都引用同一个题目 ID。
CREATE TABLE questions (
    id bigserial PRIMARY KEY,
    level jlpt_level NOT NULL,
    type_code text NOT NULL,
    material_id bigint REFERENCES materials,
    prompt text NOT NULL DEFAULT '',
    presentation jsonb NOT NULL DEFAULT '{}',
    explanation text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    FOREIGN KEY (level, type_code) REFERENCES level_question_types
);

-- source_no 是原题选项编号。草稿可暂缺答案，发布时检查必须有一个正确选项。
CREATE TABLE question_options (
    id bigserial PRIMARY KEY,
    question_id bigint NOT NULL REFERENCES questions,
    source_no int NOT NULL CHECK (source_no > 0),
    content text NOT NULL DEFAULT '',
    is_correct boolean NOT NULL DEFAULT false,
    UNIQUE (question_id, source_no),
    UNIQUE (question_id, id)
);

CREATE UNIQUE INDEX one_correct_option ON question_options (question_id) WHERE is_correct;

-- 真题和模拟卷共用分段、大题、小题三级结构。position 决定同级顺序。
CREATE TABLE papers (
    id bigserial PRIMARY KEY,
    level jlpt_level NOT NULL,
    kind text NOT NULL CHECK (kind IN ('mock', 'past')),
    title text NOT NULL,
    exam_year int,
    exam_month int CHECK (exam_month BETWEEN 1 AND 12),
    version int NOT NULL DEFAULT 1,
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived'))
);

CREATE TABLE paper_sections (
    id bigserial PRIMARY KEY,
    paper_id bigint NOT NULL REFERENCES papers,
    title text NOT NULL,
    position int NOT NULL,
    duration_seconds int NOT NULL CHECK (duration_seconds > 0),
    UNIQUE (paper_id, position)
);

CREATE TABLE paper_groups (
    id bigserial PRIMARY KEY,
    section_id bigint NOT NULL REFERENCES paper_sections,
    label text NOT NULL,
    instructions text NOT NULL DEFAULT '',
    position int NOT NULL,
    UNIQUE (section_id, position)
);

CREATE TABLE paper_items (
    id bigserial PRIMARY KEY,
    group_id bigint NOT NULL REFERENCES paper_groups,
    question_id bigint NOT NULL REFERENCES questions,
    item_no text NOT NULL,
    position int NOT NULL,
    UNIQUE (group_id, position)
);

-- 每次开练单独保存等级。真题和模拟考试必须绑定试卷，其余三种训练从题库选题。
CREATE TABLE attempts (
    id bigserial PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users,
    level jlpt_level NOT NULL,
    mode text NOT NULL CHECK (mode IN ('specialized', 'mistakes', 'favorites', 'mock_exam', 'past_exam')),
    paper_id bigint REFERENCES papers,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'submitted')),
    started_at timestamptz NOT NULL DEFAULT now(),
    submitted_at timestamptz,
    CHECK ((mode IN ('mock_exam', 'past_exam')) = (paper_id IS NOT NULL))
);

CREATE TABLE attempt_sections (
    id bigserial PRIMARY KEY,
    attempt_id bigint NOT NULL REFERENCES attempts,
    paper_section_id bigint NOT NULL REFERENCES paper_sections,
    started_at timestamptz NOT NULL,
    deadline_at timestamptz NOT NULL,
    UNIQUE (attempt_id, paper_section_id)
);

-- 开练时保存当次正确选项及展示顺序。未判分时 result 为空，结算后未作答记为 unanswered。
CREATE TABLE attempt_items (
    id bigserial PRIMARY KEY,
    attempt_id bigint NOT NULL REFERENCES attempts,
    paper_item_id bigint REFERENCES paper_items,
    question_id bigint NOT NULL REFERENCES questions,
    position int NOT NULL,
    option_order bigint[] NOT NULL,
    correct_option_id bigint NOT NULL,
    selected_option_id bigint,
    answered_at timestamptz,
    result text CHECK (result IN ('correct', 'wrong', 'unanswered')),
    UNIQUE (attempt_id, position),
    FOREIGN KEY (question_id, selected_option_id) REFERENCES question_options (question_id, id),
    FOREIGN KEY (question_id, correct_option_id) REFERENCES question_options (question_id, id)
);

-- 同一用户对同一题仅保留一条收藏或错题记录。
CREATE TABLE user_favorites (
    user_id bigint REFERENCES users,
    question_id bigint REFERENCES questions,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, question_id)
);

CREATE TABLE user_mistakes (
    user_id bigint REFERENCES users,
    question_id bigint REFERENCES questions,
    wrong_count int NOT NULL,
    last_wrong_at timestamptz NOT NULL,
    resolved_at timestamptz,
    PRIMARY KEY (user_id, question_id)
);

CREATE INDEX questions_lookup ON questions(level, type_code, status);

CREATE INDEX papers_lookup ON papers(level, kind, exam_year, exam_month);

CREATE INDEX attempts_history ON attempts(user_id, level, started_at DESC);

CREATE INDEX mistakes_pending ON user_mistakes(user_id, last_wrong_at DESC) WHERE resolved_at IS NULL;

CREATE INDEX attempt_items_question ON attempt_items (question_id);
