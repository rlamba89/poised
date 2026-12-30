-- Deleting old records (plan C10, session S64; EPI-06, migration 00053). The daily retention job
-- at each hospital deletes the episodes episode.DeleteDue says are due: the stored files first,
-- then the row (which takes everything hanging off it with it), then the tombstone. The patient's
-- record goes with their last episode at the trust, and their account when no trust has a record
-- left (Rahul's answer 2, 24 Dec).

-- name: HospitalsWithoutRetention :many
-- Hospitals with no retention job yet (a new one, or a fresh database): the runner adds one for
-- each, at its next 03:00, an hour after the auto-archive so a run that archives and a run that
-- deletes are never the same minute.
SELECT h.id, h.timezone FROM hospitals h
WHERE NOT EXISTS (SELECT 1 FROM jobs j WHERE j.kind = 'retention' AND j.hospital_id = h.id AND j.done_at IS NULL);

-- name: AddRetentionJob :exec
INSERT INTO jobs (kind, hospital_id, run_at) VALUES ('retention', sqlc.arg(hospital_id), sqlc.arg(run_at))
ON CONFLICT DO NOTHING;

-- name: AddHousekeepingJob :exec
-- One for the deployment: orphan objects in storage, the audit exports past their day, and the
-- staff_sessions rows nothing would accept any more.
INSERT INTO jobs (kind, run_at) SELECT 'housekeeping', sqlc.arg(run_at)
WHERE NOT EXISTS (SELECT 1 FROM jobs j WHERE j.kind = 'housekeeping' AND j.done_at IS NULL)
ON CONFLICT DO NOTHING;

-- name: MakeRetentionDue :exec
-- MESSAGING=capture only: the testers' "run as of" runs every hospital's retention and the
-- housekeeping, whatever their next run would be (as MakeAutoArchivesDue does for S22's).
UPDATE jobs SET run_at = sqlc.arg(as_of)::timestamptz
WHERE kind IN ('retention', 'housekeeping') AND done_at IS NULL AND run_at > sqlc.arg(as_of)::timestamptz;

-- name: DropFarDailyJobs :exec
-- MESSAGING=capture only: a "run as of" reschedules each daily job from its pretend date, which
-- could be years away. One waiting past `latest` goes, and the runner adds it again at its real
-- next time (as it does for a new hospital).
DELETE FROM jobs
WHERE kind IN ('auto_archive', 'retention', 'housekeeping') AND done_at IS NULL AND run_at > sqlc.arg(latest)::timestamptz;

-- name: ListRetentionCandidates :many
-- The hospital's archived episodes, oldest archive first, with what episode.DeleteDue needs. A
-- held one is listed so the screen and the job can say why it stays.
SELECT e.id, e.org_id, e.patient_id, e.status, e.created_at, e.archived_at, e.retention_hold_at
FROM episodes e
WHERE e.hospital_id = $1 AND e.status = 'archived'
ORDER BY e.archived_at, e.id;

-- name: LockEpisodeForDelete :one
-- Taken before a deletion, so nothing changes between the decision and the delete.
SELECT e.id, e.org_id, e.hospital_id, e.patient_id, e.status, e.created_at, e.archived_at, e.retention_hold_at
FROM episodes e WHERE e.id = $1 FOR UPDATE;

-- name: EpisodeFileKeys :many
-- Every file recorded on the episode, removed ones too: their objects go before the rows do.
SELECT storage_key FROM files WHERE episode_id = $1 ORDER BY created_at, id;

-- name: DeleteEpisode :execrows
-- Deletes the episode, taking its answers, notes, status history, tasks, grades, observations,
-- messages, forms, flags, information, jobs, invite links and file rows with it (ON DELETE
-- CASCADE). No row: it was changed since the lock was taken, and the next run decides again.
DELETE FROM episodes
WHERE id = sqlc.arg(id) AND status = 'archived' AND archived_at = sqlc.arg(archived_at) AND retention_hold_at IS NULL;

-- name: AddTombstone :exec
-- What is left of it: ids and dates, no name and no answers.
INSERT INTO episode_tombstones (episode_id, org_id, hospital_id, patient_id, patient_deleted, created_at, archived_at,
                                deleted_at, reason, retention_years, files)
VALUES (sqlc.arg(episode_id), sqlc.arg(org_id), sqlc.arg(hospital_id), sqlc.arg(patient_id), sqlc.arg(patient_deleted),
        sqlc.arg(created_at), sqlc.arg(archived_at), sqlc.arg(deleted_at), sqlc.arg(reason), sqlc.arg(retention_years),
        sqlc.arg(files));

-- name: GetTombstone :one
-- What an episode's page says once its record has been deleted: when, and under which rule.
SELECT deleted_at, reason FROM episode_tombstones
WHERE episode_id = sqlc.arg(episode_id) AND org_id = sqlc.arg(org_id) AND hospital_id = sqlc.arg(hospital_id);

-- name: DeletePatientIfLast :many
-- The patient's record goes with their last episode at the trust (Rahul's answer 2). No row: they
-- have another episode here. Returns their account, if their record was joined to one.
DELETE FROM patients p
WHERE p.id = sqlc.arg(id) AND p.org_id = sqlc.arg(org_id)
  AND NOT EXISTS (SELECT 1 FROM episodes e WHERE e.patient_id = p.id)
RETURNING p.account_id;

-- name: DeleteAccountIfNoRecords :execrows
-- Their Preopsis account goes when no trust has a record left (Rahul's answer 2). Its sessions and
-- links go first (DeleteAccountSessions, DeleteAccountLinks), as closing an account does.
DELETE FROM patient_accounts a
WHERE a.id = sqlc.arg(id) AND NOT EXISTS (SELECT 1 FROM patients p WHERE p.account_id = a.id);

-- --- The screen: "Due for deletion" (whole-trust admins) ---

-- name: ListTrustRetention :many
-- Every archived episode of the trust, with the patient's name and the hospital, so Go can work
-- out each one's due date from the hospital's zone and the trust's years and keep the ones due
-- within the next 90 days (episode.DueWithin). A trust's archived episodes are few beside its
-- live ones, and the list is a whole-trust admin's own page.
SELECT e.id, e.hospital_id, h.name AS hospital_name, h.timezone, e.patient_id,
       p.first_name, p.last_name, coalesce(p.national_id, '')::text AS national_id,
       e.hospital_number, e.created_at, e.archived_at, e.archived_from,
       e.retention_hold_at, e.retention_hold_reason, u.name AS retention_hold_by_name,
       (SELECT count(*) FROM files f WHERE f.episode_id = e.id)::int AS files
FROM episodes e
JOIN hospitals h ON h.id = e.hospital_id
JOIN patients p ON p.id = e.patient_id
LEFT JOIN users u ON u.id = e.retention_hold_by
WHERE e.org_id = $1 AND e.status = 'archived'
ORDER BY e.archived_at, e.id;

-- name: LockEpisodeInTrust :one
-- The episode a whole-trust admin is keeping or releasing, anywhere in their trust.
SELECT id, hospital_id, patient_id, status, retention_hold_at FROM episodes
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id) FOR UPDATE;

-- name: SetRetentionHold :execrows
-- "Keep this record", with a reason (Rahul's answer 3). No row: it is already held.
UPDATE episodes SET retention_hold_at = sqlc.arg(now)::timestamptz, retention_hold_by = sqlc.arg(user_id),
    retention_hold_reason = sqlc.arg(reason)::text, revision = revision + 1
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id) AND retention_hold_at IS NULL;

-- name: ClearRetentionHold :execrows
-- "Stop keeping": the record goes with the next run if its years are up. No row: it isn't held.
UPDATE episodes SET retention_hold_at = NULL, retention_hold_by = NULL, retention_hold_reason = NULL,
    revision = revision + 1
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id) AND retention_hold_at IS NOT NULL;

-- --- Housekeeping (S53's orphan objects, S63's dead sessions) ---

-- name: RecordedFileKeys :many
-- Which of these storage keys are recorded in files: anything else under an episode's prefix is an
-- orphan object (an upload the move left behind, or a file whose row has gone).
SELECT storage_key FROM files WHERE storage_key = ANY(sqlc.arg(keys)::text[]);

-- name: DeleteDeadStaffSessions :execrows
-- The staff_sessions rows nothing would accept any more (S63: an ended or long-dead session was
-- kept for ever). They hold a user id and a token hash, no patient data, so this is housekeeping.
-- A row is kept while it could still be touched: ended_at is NULL, it was seen since idle_since,
-- and its absolute end hasn't passed.
DELETE FROM staff_sessions
WHERE ended_at IS NOT NULL OR expires_at <= sqlc.arg(now) OR last_seen_at <= sqlc.arg(idle_since)::timestamptz;

-- name: AccountRecordsLeft :one
-- Whether any trust still has a record joined to the account: its last one going takes the account
-- with it (Rahul's answer 2).
SELECT EXISTS (SELECT 1 FROM patients p WHERE p.account_id = sqlc.narg(id));

-- name: OrgSettings :one
-- The trust's stored settings, read (LockOrgSettings takes a row lock, which a screen needn't).
SELECT settings FROM orgs WHERE id = $1;
