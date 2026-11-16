-- +goose Up
-- The HQ's "Upload a file" question (plan C8, session S52; FIL-02, FIL-03, A-14): its file goes into
-- the episode's files, as the patient's own upload (uploaded_by_patient), and the answer holds only
-- the file's id and name. Two things the S50/S51 table couldn't say:
--
--   - entered_by: the staff member who added it on the patient's behalf (Fill in for the patient,
--     PAT-09). The file is still the patient's (uploaded_by_patient), as their answers are;
--   - a removal by the patient: taking a file out of their answer, before they send, marks it
--     removed with no user (removed_by NULL). Staff's removals still name the staff member.
ALTER TABLE files ADD COLUMN entered_by uuid REFERENCES users;
ALTER TABLE files ADD CONSTRAINT files_entered_by CHECK (entered_by IS NULL OR uploaded_by_patient IS NOT NULL);
ALTER TABLE files DROP CONSTRAINT files_removal;
ALTER TABLE files ADD CONSTRAINT files_removal CHECK (
    (removed_at IS NULL) = (removed_reason IS NULL) AND (removed_by IS NULL OR removed_at IS NOT NULL)
    -- Only a patient's own upload can be removed by no one (by the patient).
    AND (removed_at IS NULL OR removed_by IS NOT NULL OR uploaded_by_patient IS NOT NULL));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION files_no_edit() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.id <> OLD.id OR NEW.org_id <> OLD.org_id OR NEW.episode_id <> OLD.episode_id
       OR NEW.storage_key <> OLD.storage_key OR NEW.name <> OLD.name OR NEW.content_type <> OLD.content_type
       OR NEW.size <> OLD.size OR NEW.uploaded_by_user IS DISTINCT FROM OLD.uploaded_by_user
       OR NEW.uploaded_by_patient IS DISTINCT FROM OLD.uploaded_by_patient OR NEW.created_at <> OLD.created_at
       OR NEW.entered_by IS DISTINCT FROM OLD.entered_by
       OR OLD.removed_at IS NOT NULL THEN
        RAISE EXCEPTION 'a file can''t be changed, only shared, unshared or removed once';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION files_no_edit() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.id <> OLD.id OR NEW.org_id <> OLD.org_id OR NEW.episode_id <> OLD.episode_id
       OR NEW.storage_key <> OLD.storage_key OR NEW.name <> OLD.name OR NEW.content_type <> OLD.content_type
       OR NEW.size <> OLD.size OR NEW.uploaded_by_user IS DISTINCT FROM OLD.uploaded_by_user
       OR NEW.uploaded_by_patient IS DISTINCT FROM OLD.uploaded_by_patient OR NEW.created_at <> OLD.created_at
       OR OLD.removed_at IS NOT NULL THEN
        RAISE EXCEPTION 'a file can''t be changed, only shared, unshared or removed once';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
ALTER TABLE files DROP CONSTRAINT files_removal;
-- NOT VALID: a file the patient took out of an answer keeps its removal (no one to name).
ALTER TABLE files ADD CONSTRAINT files_removal
    CHECK ((removed_at IS NULL) = (removed_by IS NULL) AND (removed_at IS NULL) = (removed_reason IS NULL)) NOT VALID;
ALTER TABLE files DROP CONSTRAINT files_entered_by;
ALTER TABLE files DROP COLUMN entered_by;
