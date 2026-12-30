-- +goose Up
-- Clinical records (plan C11, session S73): what groups the values a clinician saved together into
-- one entry. The data stays one row per value (migration 00037), so today's rows, triggers,
-- corrections and the assessments' pre-fill are untouched: each reading taken one by one is simply
-- an entry of its own (entry_id = its own id). A box's table reads a column per entry.
--
-- A correction keeps the entry it belongs to, so the corrected value stays in the same column.
ALTER TABLE observations ADD COLUMN entry_id uuid;

-- The no-edit trigger refuses any change to a row already superseded or entered in error, so it
-- comes off while the existing rows are filled in, and goes back on knowing about entry_id.
DROP TRIGGER observations_no_edit ON observations;
-- A reading saved on its own is an entry of its own, and a correction already saved takes the
-- entry of the reading it corrects, however long the chain of corrections (the same invariant the
-- live code keeps): otherwise a value corrected before S73 would sit alone in an entry with no
-- value that counts, which a box's table reads as "entered in error".
-- +goose StatementBegin
WITH RECURSIVE chain AS (
    SELECT id, id AS entry FROM observations WHERE corrects IS NULL
    UNION ALL
    SELECT o.id, c.entry FROM observations o JOIN chain c ON o.corrects = c.id
)
UPDATE observations o SET entry_id = c.entry FROM chain c WHERE o.id = c.id AND o.entry_id IS NULL;
-- +goose StatementEnd
ALTER TABLE observations ALTER COLUMN entry_id SET NOT NULL;
CREATE INDEX observations_entry_idx ON observations (episode_id, entry_id);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION observations_no_edit() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.id <> OLD.id OR NEW.episode_id <> OLD.episode_id OR NEW.kind <> OLD.kind
       OR NEW.entry_id <> OLD.entry_id
       OR NEW.value IS DISTINCT FROM OLD.value OR NEW.value2 IS DISTINCT FROM OLD.value2
       OR NEW.unit IS DISTINCT FROM OLD.unit OR NEW.note IS DISTINCT FROM OLD.note
       OR NEW.taken_at <> OLD.taken_at OR NEW.entered_by <> OLD.entered_by OR NEW.entered_at <> OLD.entered_at
       OR NEW.corrects IS DISTINCT FROM OLD.corrects OR NEW.reason IS DISTINCT FROM OLD.reason
       OR OLD.superseded_by IS NOT NULL OR OLD.error_at IS NOT NULL THEN
        RAISE EXCEPTION 'an observation can''t be changed, only corrected or marked entered in error once';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER observations_no_edit BEFORE UPDATE ON observations
    FOR EACH ROW EXECUTE FUNCTION observations_no_edit();

-- +goose Down
DROP TRIGGER observations_no_edit ON observations;
DROP INDEX observations_entry_idx;
ALTER TABLE observations DROP COLUMN entry_id;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION observations_no_edit() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.id <> OLD.id OR NEW.episode_id <> OLD.episode_id OR NEW.kind <> OLD.kind
       OR NEW.value IS DISTINCT FROM OLD.value OR NEW.value2 IS DISTINCT FROM OLD.value2
       OR NEW.unit IS DISTINCT FROM OLD.unit OR NEW.note IS DISTINCT FROM OLD.note
       OR NEW.taken_at <> OLD.taken_at OR NEW.entered_by <> OLD.entered_by OR NEW.entered_at <> OLD.entered_at
       OR NEW.corrects IS DISTINCT FROM OLD.corrects OR NEW.reason IS DISTINCT FROM OLD.reason
       OR OLD.superseded_by IS NOT NULL OR OLD.error_at IS NOT NULL THEN
        RAISE EXCEPTION 'an observation can''t be changed, only corrected or marked entered in error once';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER observations_no_edit BEFORE UPDATE ON observations
    FOR EACH ROW EXECUTE FUNCTION observations_no_edit();
