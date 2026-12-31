-- +goose Up
-- A trust's own clinical record boxes and lines (plan C11, session S74).
--
-- S73 made the box a value rather than a switch (internal/observation). A hospital also records
-- things we can't list for it — an MRSA screen, an echo result, a pregnancy test — so a trust's
-- whole-trust admins define boxes of their own, and add lines to Preopsis's two (answers 1: CRP
-- comes back on the same lab report as sodium).
--
-- One row is either the lines a trust added to one of our boxes (platform_box names it) or a box of
-- its own (platform_box NULL; hospital_id NULL = every hospital of the trust, as a document
-- template's is). A row that adds to one of ours is the whole trust's: our boxes are the platform's
-- and apply everywhere, so the lines added to them do too (builder's decision, S74 build notes).
--
-- A box and a line are retired, never deleted: a patient who has values on a line keeps them.
CREATE TABLE record_boxes (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       uuid NOT NULL REFERENCES orgs ON DELETE CASCADE,
    hospital_id  uuid REFERENCES hospitals ON DELETE CASCADE,
    -- One of Preopsis's boxes (internal/observation's Boxes) whose lines this row adds to, or NULL
    -- for a box of the trust's own. Which keys exist is Go's, not the database's.
    platform_box text CHECK (platform_box IS NULL OR platform_box ~ '^[a-z][a-zA-Z0-9]{0,39}$'),
    name         text NOT NULL CHECK (name <> ''),
    lines        jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(lines) = 'array'),
    -- Whether the box goes on the POA Summary. Preopsis's always do.
    on_summary   boolean NOT NULL DEFAULT true,
    -- revision is bumped on every save, so of two tabs the second to save is told (409 "stale"),
    -- as a care pathway's and a document template's are (S60, S54).
    revision     integer NOT NULL DEFAULT 1,
    retired      boolean NOT NULL DEFAULT false,
    updated_by   uuid REFERENCES users,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    -- A row that adds to one of ours is the whole trust's, is never retired and is always on the
    -- Summary: it is our box, with more lines.
    CONSTRAINT record_boxes_platform_check CHECK (platform_box IS NULL
        OR (hospital_id IS NULL AND NOT retired AND on_summary))
);
-- Names are unique in the trust, in any case, retired ones included (as a care pathway's are). A
-- row for one of our boxes holds our own name, so a trust can't give its own box that name either.
CREATE UNIQUE INDEX record_boxes_name_key ON record_boxes (org_id, lower(name));
-- At most one row per trust per box of ours.
CREATE UNIQUE INDEX record_boxes_platform_key ON record_boxes (org_id, platform_box) WHERE platform_box IS NOT NULL;
CREATE INDEX record_boxes_org_idx ON record_boxes (org_id, hospital_id);

-- The values a trust's lines hold. The data stays one row per value (migration 00037): a number is
-- value, a text line note, a choice or yes/no the option's id in choice with the words it had when
-- it was typed in note (answers 2: an old result must always say what it said), and a date line
-- value_date, which is a calendar date with no time and no time zone shift.
ALTER TABLE observations
    ADD COLUMN choice     text CHECK (choice IS NULL OR choice ~ '^[a-zA-Z0-9]{1,40}$'),
    ADD COLUMN value_date date;
-- A value below 0 is allowed on a trust's line (base excess); our own lines still refuse it
-- (internal/observation's within). A trust's number line may have no unit.
ALTER TABLE observations
    DROP CONSTRAINT observations_value_check,
    DROP CONSTRAINT observations_value2_check,
    DROP CONSTRAINT observations_measured_or_note,
    ADD CONSTRAINT observations_one_value CHECK (
        num_nonnulls(value, note, value_date) = 1
        AND (unit IS NULL OR value IS NOT NULL)
        AND (value2 IS NULL OR value IS NOT NULL)
        AND (choice IS NULL OR note IS NOT NULL));

-- The no-edit trigger knows about the two new columns, so neither can be changed either.
DROP TRIGGER observations_no_edit ON observations;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION observations_no_edit() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.id <> OLD.id OR NEW.episode_id <> OLD.episode_id OR NEW.kind <> OLD.kind
       OR NEW.entry_id <> OLD.entry_id
       OR NEW.value IS DISTINCT FROM OLD.value OR NEW.value2 IS DISTINCT FROM OLD.value2
       OR NEW.unit IS DISTINCT FROM OLD.unit OR NEW.note IS DISTINCT FROM OLD.note
       OR NEW.choice IS DISTINCT FROM OLD.choice OR NEW.value_date IS DISTINCT FROM OLD.value_date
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

-- A value only a trust's line can hold goes with the columns that held it. The table refuses every
-- delete but the episode's own (migration 00037), so the trigger comes off for this one.
ALTER TABLE observations DISABLE TRIGGER observations_no_delete;
DELETE FROM observations
WHERE choice IS NOT NULL OR value_date IS NOT NULL
   OR value < 0 OR value2 < 0                             -- base excess and the like
   OR (value IS NOT NULL AND unit IS NULL);               -- a number line with no unit
ALTER TABLE observations ENABLE TRIGGER observations_no_delete;
ALTER TABLE observations
    DROP CONSTRAINT observations_one_value,
    DROP COLUMN choice,
    DROP COLUMN value_date,
    ADD CONSTRAINT observations_value_check CHECK (value >= 0),
    ADD CONSTRAINT observations_value2_check CHECK (value2 >= 0),
    ADD CONSTRAINT observations_measured_or_note CHECK ((value IS NULL) = (unit IS NULL) AND (value IS NULL) = (note IS NOT NULL)
        AND (value2 IS NULL OR value IS NOT NULL));

DROP INDEX record_boxes_org_idx;
DROP INDEX record_boxes_platform_key;
DROP INDEX record_boxes_name_key;
DROP TABLE record_boxes;
