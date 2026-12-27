-- +goose Up
-- Deleting old records (plan C10, session S64; EPI-06). Once a trust's retentionYears are up,
-- counted from the day an episode was archived, the daily retention job deletes its stored files,
-- then the row (which takes its answers, notes, tasks, grades, observations, messages and file rows
-- with it: ON DELETE CASCADE), then writes a tombstone. The audit log is untouched: it holds ids
-- only and has no foreign key to a patient or an episode.

-- archived_at (S64): the day the clock starts. It is set exactly while the episode is archived, so
-- un-archiving clears it and the years run again from the next archive (Rahul, 24 Dec). It is a
-- column rather than a read of the status history because the deletion can't be undone: one value,
-- checked by the database, is worth more here than a derived one.
ALTER TABLE episodes ADD COLUMN archived_at timestamptz;
UPDATE episodes e SET archived_at = coalesce(
    (SELECT max(ev.created_at) FROM episode_status_events ev WHERE ev.episode_id = e.id AND ev.move = 'archive'),
    e.last_activity_at)
WHERE e.status = 'archived';
ALTER TABLE episodes ADD CONSTRAINT episodes_archived_at_check CHECK ((status = 'archived') = (archived_at IS NOT NULL));
CREATE INDEX episodes_archived_at_idx ON episodes (hospital_id, archived_at) WHERE status = 'archived';

-- The hold (Rahul's answer 3, 24 Dec): a whole-trust admin keeps one record, with a reason, for a
-- complaint or a court case. Nothing deletes it until the hold is lifted.
ALTER TABLE episodes
    ADD COLUMN retention_hold_at     timestamptz,
    ADD COLUMN retention_hold_by     uuid REFERENCES users,
    ADD COLUMN retention_hold_reason text CHECK (retention_hold_reason IS NULL OR length(retention_hold_reason) BETWEEN 1 AND 1000),
    ADD CONSTRAINT episodes_retention_hold_check CHECK (
        (retention_hold_at IS NULL) = (retention_hold_by IS NULL)
        AND (retention_hold_at IS NULL) = (retention_hold_reason IS NULL));

-- What is left of a deleted episode: ids, the trust, the hospital, the dates, when and why it was
-- deleted, and how many stored files went with it. No name, no answers, nothing of the record
-- itself. patient_id has no foreign key: the patient's record goes with their last episode at the
-- trust (Rahul's answer 2), and the tombstone must outlive it.
CREATE TABLE episode_tombstones (
    episode_id      uuid PRIMARY KEY,
    org_id          uuid NOT NULL REFERENCES orgs,
    hospital_id     uuid NOT NULL REFERENCES hospitals,
    patient_id      uuid NOT NULL,
    patient_deleted boolean NOT NULL,               -- their record went too: it was their last here
    created_at      timestamptz NOT NULL,           -- when the episode was made
    archived_at     timestamptz NOT NULL,           -- when the clock started
    deleted_at      timestamptz NOT NULL,
    reason          text NOT NULL CHECK (length(reason) BETWEEN 1 AND 200), -- episode.DeleteDue's words
    retention_years int NOT NULL CHECK (retention_years > 0),
    files           int NOT NULL CHECK (files >= 0)  -- stored files deleted with it
);
CREATE INDEX episode_tombstones_org_idx ON episode_tombstones (org_id, deleted_at DESC);

-- A tombstone is a record of a deletion, so it is never changed or deleted.
-- +goose StatementBegin
CREATE FUNCTION episode_tombstones_frozen() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'a tombstone can''t be changed or deleted';
END $$;
-- +goose StatementEnd
CREATE TRIGGER episode_tombstones_frozen BEFORE UPDATE OR DELETE ON episode_tombstones
    FOR EACH ROW EXECUTE FUNCTION episode_tombstones_frozen();

-- What an episode's own delete used to run into (S64; each proved by a test):
--   * login_links.episode_id had no action, so the delete was refused. An invite link is the
--     episode's: it goes with it, and with it the patient sessions opened from it (which are dead
--     anyway: TouchPatientSession checks the link);
--   * login_links.patient_id likewise, for the patient's record;
--   * tasks.created_by_proms was ON DELETE SET NULL, which breaks tasks_creator_check ("a person, a
--     rule, the PROMs results or a pathway step") when the form goes with the episode and the task
--     is deleted in the same statement but later (pending.md, S59's verification). A PROMs review
--     task belongs to its form, so it goes with it; the only forms deleted on their own are
--     unstarted ones, which never have a review task.
ALTER TABLE login_links
    DROP CONSTRAINT login_links_episode_id_fkey,
    ADD CONSTRAINT login_links_episode_id_fkey FOREIGN KEY (episode_id) REFERENCES episodes ON DELETE CASCADE,
    DROP CONSTRAINT login_links_patient_id_fkey,
    ADD CONSTRAINT login_links_patient_id_fkey FOREIGN KEY (patient_id) REFERENCES patients ON DELETE CASCADE;
ALTER TABLE patient_sessions
    DROP CONSTRAINT patient_sessions_link_id_fkey,
    ADD CONSTRAINT patient_sessions_link_id_fkey FOREIGN KEY (link_id) REFERENCES login_links ON DELETE CASCADE;
ALTER TABLE tasks
    DROP CONSTRAINT tasks_created_by_proms_fkey,
    ADD CONSTRAINT tasks_created_by_proms_fkey FOREIGN KEY (created_by_proms) REFERENCES episode_forms ON DELETE CASCADE;

-- The daily retention run at each hospital, and one housekeeping run for the deployment: orphan
-- objects in storage with no files row (S53's gap), the audit exports past their day, and the
-- staff_sessions rows nothing would accept any more (S63: an ended or long-dead session was kept
-- for ever). Housekeeping holds no patient data, so it names neither episode nor hospital.
ALTER TABLE jobs DROP CONSTRAINT jobs_kind_check;
ALTER TABLE jobs
    ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('followup', 'auto_archive', 'pathway', 'retention', 'housekeeping')),
    ADD CONSTRAINT jobs_retention_check CHECK (kind <> 'retention' OR hospital_id IS NOT NULL);
CREATE UNIQUE INDEX jobs_retention_key ON jobs (hospital_id) WHERE kind = 'retention' AND done_at IS NULL;
CREATE UNIQUE INDEX jobs_housekeeping_key ON jobs ((true)) WHERE kind = 'housekeeping' AND done_at IS NULL;

-- The audit log's export reads it a page at a time (S64, NFR-07), which needs the order it reads in
-- to be an index: (org_id, at DESC, id DESC), so each page is a seek rather than a scan of
-- everything newer. Without it the export was quadratic — on the local database (Trust A, 311,000
-- rows) a page 150,000 in removed 150,000 rows by filter and the whole export passed API Gateway's
-- 30 seconds. The old (org_id, at DESC) index is this one's prefix, so it goes.
CREATE INDEX audit_log_org_page_idx ON audit_log (org_id, at DESC, id DESC);
DROP INDEX audit_log_org_at_idx;

-- +goose Down
CREATE INDEX audit_log_org_at_idx ON audit_log (org_id, at DESC);
DROP INDEX audit_log_org_page_idx;
DROP INDEX jobs_housekeeping_key;
DROP INDEX jobs_retention_key;
DELETE FROM jobs WHERE kind IN ('retention', 'housekeeping');
ALTER TABLE jobs DROP CONSTRAINT jobs_retention_check, DROP CONSTRAINT jobs_kind_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('followup', 'auto_archive', 'pathway'));

ALTER TABLE tasks
    DROP CONSTRAINT tasks_created_by_proms_fkey,
    ADD CONSTRAINT tasks_created_by_proms_fkey FOREIGN KEY (created_by_proms) REFERENCES episode_forms ON DELETE SET NULL;
ALTER TABLE patient_sessions
    DROP CONSTRAINT patient_sessions_link_id_fkey,
    ADD CONSTRAINT patient_sessions_link_id_fkey FOREIGN KEY (link_id) REFERENCES login_links;
ALTER TABLE login_links
    DROP CONSTRAINT login_links_patient_id_fkey,
    ADD CONSTRAINT login_links_patient_id_fkey FOREIGN KEY (patient_id) REFERENCES patients,
    DROP CONSTRAINT login_links_episode_id_fkey,
    ADD CONSTRAINT login_links_episode_id_fkey FOREIGN KEY (episode_id) REFERENCES episodes;

DROP TRIGGER episode_tombstones_frozen ON episode_tombstones;
DROP TABLE episode_tombstones;
DROP FUNCTION episode_tombstones_frozen();

ALTER TABLE episodes
    DROP CONSTRAINT episodes_retention_hold_check,
    DROP COLUMN retention_hold_reason,
    DROP COLUMN retention_hold_by,
    DROP COLUMN retention_hold_at;
DROP INDEX episodes_archived_at_idx;
ALTER TABLE episodes DROP CONSTRAINT episodes_archived_at_check, DROP COLUMN archived_at;
