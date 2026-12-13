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

-- 学习单元：词汇、语法各自在同一等级内独立排序。
CREATE TABLE learning_units (
    id bigserial PRIMARY KEY,
    level jlpt_level NOT NULL,
    skill text NOT NULL CHECK (skill IN ('vocabulary', 'grammar')),
    position int NOT NULL CHECK (position > 0),
    title text NOT NULL CHECK (btrim(title) <> ''),
    description text NOT NULL DEFAULT '',
    UNIQUE (level, skill, position),
    UNIQUE (id, skill)
);

-- source_no 保留教材编号（含前导零），position 为实际展示顺序。
-- 例句、关联词及扩展内容使用结构化 JSONB；不保存例题答案或解题解析。
CREATE TABLE vocabulary_items (
    id bigserial PRIMARY KEY,
    unit_id bigint NOT NULL,
    skill text GENERATED ALWAYS AS ('vocabulary'::text) STORED,
    source_no text NOT NULL CHECK (btrim(source_no) <> ''),
    position int NOT NULL CHECK (position > 0),
    word text NOT NULL CHECK (btrim(word) <> ''),
    reading text NOT NULL DEFAULT '',
    accent text NOT NULL DEFAULT '',
    part_of_speech text NOT NULL DEFAULT '',
    meaning text NOT NULL,
    content jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(content) = 'object'),
    FOREIGN KEY (unit_id, skill) REFERENCES learning_units (id, skill),
    UNIQUE (unit_id, source_no),
    UNIQUE (unit_id, position)
);

CREATE TABLE grammar_points (
    id bigserial PRIMARY KEY,
    unit_id bigint NOT NULL,
    skill text GENERATED ALWAYS AS ('grammar'::text) STORED,
    source_no text NOT NULL CHECK (btrim(source_no) <> ''),
    position int NOT NULL CHECK (position > 0),
    pattern text NOT NULL CHECK (btrim(pattern) <> ''),
    reading text NOT NULL DEFAULT '',
    meaning text NOT NULL,
    content jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(content) = 'object'),
    FOREIGN KEY (unit_id, skill) REFERENCES learning_units (id, skill),
    UNIQUE (unit_id, source_no),
    UNIQUE (unit_id, position)
);

-- 例题和单元练习复用 questions / question_options，各自有固定顺序。
CREATE TABLE vocabulary_questions (
    vocabulary_id bigint REFERENCES vocabulary_items ON DELETE CASCADE,
    question_id bigint REFERENCES questions,
    position int NOT NULL CHECK (position > 0),
    PRIMARY KEY (vocabulary_id, question_id),
    UNIQUE (vocabulary_id, position)
);

CREATE TABLE grammar_questions (
    grammar_id bigint REFERENCES grammar_points ON DELETE CASCADE,
    question_id bigint REFERENCES questions,
    position int NOT NULL CHECK (position > 0),
    PRIMARY KEY (grammar_id, question_id),
    UNIQUE (grammar_id, position)
);

CREATE TABLE unit_questions (
    unit_id bigint REFERENCES learning_units ON DELETE CASCADE,
    question_id bigint REFERENCES questions,
    position int NOT NULL CHECK (position > 0),
    PRIMARY KEY (unit_id, question_id),
    UNIQUE (unit_id, position)
);

-- 关联时校验题目与知识点/单元的等级、能力分类一致；草稿题允许先关联。
-- 查询及开练时仍检查当前等级、分类及发布状态，防止后续编辑导致错配。
CREATE FUNCTION validate_learning_question() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    target_level jlpt_level;
    target_skill text;
BEGIN
    IF TG_TABLE_NAME = 'unit_questions' THEN
        SELECT level, skill INTO target_level, target_skill FROM learning_units WHERE id = NEW.unit_id;
    ELSIF TG_TABLE_NAME = 'vocabulary_questions' THEN
        SELECT u.level, u.skill INTO target_level, target_skill
        FROM vocabulary_items v JOIN learning_units u ON u.id = v.unit_id WHERE v.id = NEW.vocabulary_id;
    ELSE
        SELECT u.level, u.skill INTO target_level, target_skill
        FROM grammar_points g JOIN learning_units u ON u.id = g.unit_id WHERE g.id = NEW.grammar_id;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM questions q JOIN question_types t ON t.code = q.type_code
        WHERE q.id = NEW.question_id AND q.level = target_level AND t.skill = target_skill
    ) THEN
        RAISE EXCEPTION 'Learning question must match unit level and skill';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER validate_unit_question BEFORE INSERT OR UPDATE ON unit_questions
    FOR EACH ROW EXECUTE FUNCTION validate_learning_question();
CREATE TRIGGER validate_vocabulary_question BEFORE INSERT OR UPDATE ON vocabulary_questions
    FOR EACH ROW EXECUTE FUNCTION validate_learning_question();
CREATE TRIGGER validate_grammar_question BEFORE INSERT OR UPDATE ON grammar_questions
    FOR EACH ROW EXECUTE FUNCTION validate_learning_question();

-- 只有主动标记才修改学习状态；收藏与已学习相互独立。
CREATE TABLE user_vocabulary_progress (
    user_id bigint REFERENCES users,
    vocabulary_id bigint REFERENCES vocabulary_items ON DELETE CASCADE,
    is_learned boolean NOT NULL DEFAULT false,
    is_favorite boolean NOT NULL DEFAULT false,
    learned_at timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, vocabulary_id),
    CHECK (is_learned = (learned_at IS NOT NULL))
);

CREATE TABLE user_grammar_progress (
    user_id bigint REFERENCES users,
    grammar_id bigint REFERENCES grammar_points ON DELETE CASCADE,
    is_learned boolean NOT NULL DEFAULT false,
    is_favorite boolean NOT NULL DEFAULT false,
    learned_at timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, grammar_id),
    CHECK (is_learned = (learned_at IS NOT NULL))
);

-- 作答记录保存当次等级；考试、单元及例题练习各自绑定对应来源。
CREATE TABLE attempts (
    id bigserial PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users,
    level jlpt_level NOT NULL,
    mode text NOT NULL CHECK (mode IN ('specialized', 'mistakes', 'favorites', 'mock_exam', 'past_exam', 'unit_practice', 'example_practice')),
    paper_id bigint REFERENCES papers,
    unit_id bigint REFERENCES learning_units,
    vocabulary_id bigint REFERENCES vocabulary_items,
    grammar_id bigint REFERENCES grammar_points,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'submitted')),
    started_at timestamptz NOT NULL DEFAULT now(),
    submitted_at timestamptz,
    CHECK ((mode IN ('mock_exam', 'past_exam')) = (paper_id IS NOT NULL)),
    CHECK ((mode = 'unit_practice') = (unit_id IS NOT NULL)),
    CHECK (num_nonnulls(vocabulary_id, grammar_id) = CASE WHEN mode = 'example_practice' THEN 1 ELSE 0 END)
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

CREATE INDEX attempts_unit_history ON attempts(user_id, unit_id, submitted_at DESC, id DESC)
    WHERE mode = 'unit_practice' AND status = 'submitted';
