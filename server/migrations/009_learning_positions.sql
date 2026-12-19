-- 浏览位置与手动确认的学习状态相互独立。
CREATE TABLE learning_positions (
 user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 unit_id bigint NOT NULL REFERENCES learning_units ON DELETE CASCADE,
 vocabulary_id bigint REFERENCES vocabulary_items ON DELETE CASCADE,
 grammar_id bigint REFERENCES grammar_points ON DELETE CASCADE,
 viewed_at timestamptz NOT NULL DEFAULT now(),
 CHECK (num_nonnulls(vocabulary_id,grammar_id)=1),
 PRIMARY KEY(user_id,unit_id)
);

-- 收藏与学习标记独立计时，旧数据没有准确收藏时间时排在有时间的记录之后。
ALTER TABLE user_vocabulary_progress ADD COLUMN favorite_at timestamptz;
ALTER TABLE user_grammar_progress ADD COLUMN favorite_at timestamptz;
