-- +goose Up
-- Files on an episode (plan C8, session S50; FIL-01, FIL-03, FIL-05): one row per file a clinician
-- (S50) or the patient (S51) added. The file itself is in storage (internal/storage: a local folder,
-- or the country's S3 bucket) at storage_key, {org_id}/{episode_id}/{uuid} (internal/files.Key).
--
--   - visibility: hospital (staff only) or shared (the patient sees it too). Staff may share a
--     hospital-only file later, or stop sharing one (S50 answers 4): the latest change's who and
--     when are kept here, and each change writes a General notes line;
--   - a file is never deleted: staff mark it Removed with a reason (S50 answers 2). It stays in
--     storage, staff see it struck through with who, when and why, and the patient no longer sees
--     it. Only the end of the trust's retention period deletes it (C10).
--
-- Every query is scoped to the trust (org_id), and through the episode to its hospital.
CREATE TABLE files (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id                uuid NOT NULL REFERENCES orgs,
    episode_id            uuid NOT NULL REFERENCES episodes ON DELETE CASCADE,
    storage_key           text NOT NULL UNIQUE CHECK (storage_key ~ '^[0-9a-f-]{36}/[0-9a-f-]{36}/[0-9a-f-]{36}$'),
    name                  text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    content_type          text NOT NULL CHECK (length(content_type) BETWEEN 1 AND 100),
    size                  bigint NOT NULL CHECK (size BETWEEN 1 AND 25000000), -- A-15: 25 MB (internal/files.MaxSize)
    visibility            text NOT NULL CHECK (visibility IN ('hospital', 'shared')),
    uploaded_by_user      uuid REFERENCES users,
    uploaded_by_patient   uuid REFERENCES patients, -- S51: the patient's own upload
    created_at            timestamptz NOT NULL DEFAULT now(),
    visibility_changed_at timestamptz,
    visibility_changed_by uuid REFERENCES users,
    removed_at            timestamptz,
    removed_by            uuid REFERENCES users,
    removed_reason        text CHECK (removed_reason IS NULL OR length(removed_reason) BETWEEN 1 AND 1000),
    -- Added by staff or by the patient: exactly one.
    CONSTRAINT files_one_uploader CHECK ((uploaded_by_user IS NULL) <> (uploaded_by_patient IS NULL)),
    CONSTRAINT files_visibility_change CHECK ((visibility_changed_at IS NULL) = (visibility_changed_by IS NULL)),
    CONSTRAINT files_removal CHECK ((removed_at IS NULL) = (removed_by IS NULL) AND (removed_at IS NULL) = (removed_reason IS NULL))
);
CREATE INDEX files_episode_idx ON files (episode_id, created_at);
CREATE INDEX files_org_idx ON files (org_id);

-- No edit but a visibility change (until removed) and the removal (once).
-- +goose StatementBegin
CREATE FUNCTION files_no_edit() RETURNS trigger LANGUAGE plpgsql AS $$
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
CREATE TRIGGER files_no_edit BEFORE UPDATE ON files
    FOR EACH ROW EXECUTE FUNCTION files_no_edit();

-- Nor deleted: only the episode's own deletion takes its files with it (C10's retention).
-- +goose StatementBegin
CREATE FUNCTION files_no_delete() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM episodes WHERE id = OLD.episode_id) THEN
        RAISE EXCEPTION 'a file can''t be deleted, only marked removed';
    END IF;
    RETURN OLD;
END $$;
-- +goose StatementEnd
CREATE TRIGGER files_no_delete BEFORE DELETE ON files
    FOR EACH ROW EXECUTE FUNCTION files_no_delete();

-- +goose Down
DROP TABLE files;
DROP FUNCTION files_no_edit();
DROP FUNCTION IF EXISTS files_no_delete();
