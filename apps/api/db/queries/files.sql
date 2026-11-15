-- An episode's files (plan C8, session S50; migration 00039). The handlers have checked the episode
-- is the caller's hospital's (GetEpisode); every query names the trust too.

-- name: ListFiles :many
-- Newest first, removed ones too (staff see them struck through), with who added each, who last
-- changed who can see it, and who removed it.
SELECT f.id, f.name, f.content_type, f.size, f.visibility, f.created_at,
       uploader.name AS uploaded_by_name, (f.uploaded_by_patient IS NOT NULL)::boolean AS uploaded_by_patient,
       f.visibility_changed_at, changer.name AS visibility_changed_by_name,
       f.removed_at, remover.name AS removed_by_name, f.removed_reason
FROM files f
LEFT JOIN users uploader ON uploader.id = f.uploaded_by_user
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
SELECT id, storage_key, name, visibility, removed_at
FROM files WHERE id = sqlc.arg(id) AND episode_id = sqlc.arg(episode_id) AND org_id = sqlc.arg(org_id);

-- name: SetFileVisibility :execrows
-- No row: it's removed, or already so.
UPDATE files SET visibility = sqlc.arg(visibility), visibility_changed_at = now(), visibility_changed_by = sqlc.arg(user_id)
WHERE id = sqlc.arg(id) AND episode_id = sqlc.arg(episode_id) AND org_id = sqlc.arg(org_id)
  AND removed_at IS NULL AND visibility <> sqlc.arg(visibility);

-- name: RemoveFile :execrows
-- No row: it's already removed.
UPDATE files SET removed_at = now(), removed_by = sqlc.arg(user_id), removed_reason = sqlc.arg(reason)::text
WHERE id = sqlc.arg(id) AND episode_id = sqlc.arg(episode_id) AND org_id = sqlc.arg(org_id) AND removed_at IS NULL;

-- name: FileKeyTaken :one
-- Whether an upload is already recorded: a second record of it is refused before its object is checked.
SELECT EXISTS (SELECT 1 FROM files WHERE storage_key = sqlc.arg(storage_key) AND org_id = sqlc.arg(org_id))::boolean;
