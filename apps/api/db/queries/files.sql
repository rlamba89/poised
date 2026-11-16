-- An episode's files (plan C8, session S50; migration 00039). The handlers have checked the episode
-- is the caller's hospital's (GetEpisode); every query names the trust too.

-- name: ListFiles :many
-- Newest first, removed ones too (staff see them struck through), with who added each, who last
-- changed who can see it, and who removed it.
-- S52: who entered a patient's upload on their behalf, and whether the patient removed it (from their answer).
SELECT f.id, f.name, f.content_type, f.size, f.visibility, f.created_at,
       uploader.name AS uploaded_by_name, (f.uploaded_by_patient IS NOT NULL)::boolean AS uploaded_by_patient,
       enterer.name AS entered_by_name,
       f.visibility_changed_at, changer.name AS visibility_changed_by_name,
       f.removed_at, remover.name AS removed_by_name, (f.removed_at IS NOT NULL AND f.removed_by IS NULL)::boolean AS removed_by_patient,
       f.removed_reason
FROM files f
LEFT JOIN users uploader ON uploader.id = f.uploaded_by_user
LEFT JOIN users enterer ON enterer.id = f.entered_by
LEFT JOIN users changer ON changer.id = f.visibility_changed_by
LEFT JOIN users remover ON remover.id = f.removed_by
WHERE f.episode_id = sqlc.arg(episode_id) AND f.org_id = sqlc.arg(org_id)
ORDER BY f.created_at DESC, f.id;

-- name: AddFile :one
INSERT INTO files (org_id, episode_id, storage_key, name, content_type, size, visibility, uploaded_by_user)
VALUES (sqlc.arg(org_id), sqlc.arg(episode_id), sqlc.arg(storage_key), sqlc.arg(name), sqlc.arg(content_type),
        sqlc.arg(size), sqlc.arg(visibility), sqlc.arg(user_id))
ON CONFLICT (storage_key) DO NOTHING
RETURNING id;

-- name: GetFile :one
SELECT id, storage_key, name, visibility, removed_at, (uploaded_by_patient IS NOT NULL)::boolean AS uploaded_by_patient
FROM files WHERE id = sqlc.arg(id) AND episode_id = sqlc.arg(episode_id) AND org_id = sqlc.arg(org_id);

-- name: SetFileVisibility :execrows
-- No row: it's removed, or already so. A patient's own upload stays shared (S51).
UPDATE files SET visibility = sqlc.arg(visibility), visibility_changed_at = now(), visibility_changed_by = sqlc.arg(user_id)
WHERE id = sqlc.arg(id) AND episode_id = sqlc.arg(episode_id) AND org_id = sqlc.arg(org_id)
  AND removed_at IS NULL AND visibility <> sqlc.arg(visibility) AND uploaded_by_patient IS NULL;

-- name: RemoveFile :execrows
-- No row: it's already removed.
UPDATE files SET removed_at = now(), removed_by = sqlc.arg(user_id), removed_reason = sqlc.arg(reason)::text
WHERE id = sqlc.arg(id) AND episode_id = sqlc.arg(episode_id) AND org_id = sqlc.arg(org_id) AND removed_at IS NULL;

-- name: FileKeyTaken :one
-- Whether an upload is already recorded: a second record of it is refused before its object is checked.
SELECT EXISTS (SELECT 1 FROM files WHERE storage_key = sqlc.arg(storage_key) AND org_id = sqlc.arg(org_id))::boolean;

-- name: ClaimFileMessage :execrows
-- S51 (FIL-01): claims the episode's "file shared" message, unless one was claimed since `since`
-- (several files shared within a few minutes send one message). One statement, so of two shares at
-- once only one claims it (the second waits for the row, then finds it claimed). 0 rows: claimed recently.
UPDATE episodes SET file_message_at = sqlc.arg(now)::timestamptz
WHERE id = sqlc.arg(episode_id) AND (file_message_at IS NULL OR file_message_at < sqlc.arg(since)::timestamptz);

-- name: ReleaseFileMessage :exec
-- The claimed message didn't go (the switches off, no contact, the sends failed): the claim is
-- dropped, so the next share tries again. (A claim is made only when the one before it was older
-- than the window, so nothing is lost.)
UPDATE episodes SET file_message_at = NULL
WHERE id = sqlc.arg(episode_id) AND file_message_at = sqlc.arg(claimed)::timestamptz;

-- name: ListPatientFiles :many
-- The patient's view of an episode's files (S51, FIL-02): only those shared with them and not
-- removed, newest first; shared_at is when it was shared (added as shared, or shared later).
SELECT f.id, f.name, f.content_type, f.size, coalesce(f.visibility_changed_at, f.created_at)::timestamptz AS shared_at,
       (f.uploaded_by_patient IS NOT NULL)::boolean AS uploaded_by_patient
FROM files f
WHERE f.episode_id = sqlc.arg(episode_id) AND f.org_id = sqlc.arg(org_id) AND f.visibility = 'shared' AND f.removed_at IS NULL
ORDER BY shared_at DESC, f.id;

-- name: GetPatientFile :one
-- One file the patient may download: shared with them and not removed (else no row: 404).
SELECT id, storage_key, name FROM files
WHERE id = sqlc.arg(id) AND episode_id = sqlc.arg(episode_id) AND org_id = sqlc.arg(org_id)
  AND visibility = 'shared' AND removed_at IS NULL;

-- name: AddPatientFile :one
-- The patient's own upload (S51, FIL-02): always shared (the hospital sees it), by their record.
-- entered_by: staff adding it on the patient's behalf (S52, Fill in for the patient), else NULL.
INSERT INTO files (org_id, episode_id, storage_key, name, content_type, size, visibility, uploaded_by_patient, entered_by)
VALUES (sqlc.arg(org_id), sqlc.arg(episode_id), sqlc.arg(storage_key), sqlc.arg(name), sqlc.arg(content_type),
        sqlc.arg(size), 'shared', sqlc.arg(patient_id), sqlc.arg(entered_by))
ON CONFLICT (storage_key) DO NOTHING
RETURNING id;

-- name: AnswerFiles :many
-- S52: the files an HQ answer names, on this episode only (another episode's or trust's aren't found).
SELECT id, name, uploaded_by_patient, (removed_at IS NOT NULL)::boolean AS removed
FROM files
WHERE episode_id = sqlc.arg(episode_id) AND org_id = sqlc.arg(org_id) AND id = ANY(sqlc.arg(ids)::uuid[]);

-- name: RemoveAnswerFile :execrows
-- S52: a file taken out of the patient's HQ answer (before they send) is marked removed: by the staff
-- member entering the answers on their behalf, or by no one (the patient). Only the patient's own
-- upload; no row if it's removed already.
UPDATE files SET removed_at = now(), removed_by = sqlc.narg(user_id), removed_reason = sqlc.arg(reason)::text
WHERE id = sqlc.arg(id) AND episode_id = sqlc.arg(episode_id) AND org_id = sqlc.arg(org_id)
  AND removed_at IS NULL AND uploaded_by_patient = sqlc.arg(patient_id);
