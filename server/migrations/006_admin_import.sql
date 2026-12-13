-- 旧数据保留空编码，不按题干、名称或顺序自动合并。
ALTER TABLE materials ADD COLUMN import_code text UNIQUE;
ALTER TABLE questions ADD COLUMN import_code text UNIQUE;
ALTER TABLE learning_units ADD COLUMN import_code text, ADD UNIQUE(level,skill,import_code);
ALTER TABLE papers ADD COLUMN import_code text, ADD COLUMN layout_hash text;
CREATE UNIQUE INDEX current_import_paper ON papers(level,kind,import_code)
    WHERE status='published' AND import_code IS NOT NULL;
-- 允许同一批知识点互换顺序，提交时仍须唯一。
ALTER TABLE vocabulary_items DROP CONSTRAINT vocabulary_items_unit_id_position_key,
    ADD UNIQUE(unit_id,position) DEFERRABLE INITIALLY DEFERRED;
ALTER TABLE grammar_points DROP CONSTRAINT grammar_points_unit_id_position_key,
    ADD UNIQUE(unit_id,position) DEFERRABLE INITIALLY DEFERRED;
