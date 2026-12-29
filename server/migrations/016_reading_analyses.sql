CREATE TABLE reading_analyses (
    material_id bigint PRIMARY KEY REFERENCES materials(id) ON DELETE CASCADE,
    content text NOT NULL CHECK (btrim(content) <> ''),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX questions_material_lookup ON questions(material_id, level) WHERE material_id IS NOT NULL;

-- A revised passage must never silently keep another version's notes.
CREATE FUNCTION invalidate_reading_analysis() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM reading_analyses WHERE material_id = NEW.id;
    RETURN NEW;
END $$;
CREATE TRIGGER passage_changed AFTER UPDATE OF content ON materials
    FOR EACH ROW WHEN (OLD.content IS DISTINCT FROM NEW.content)
    EXECUTE FUNCTION invalidate_reading_analysis();
