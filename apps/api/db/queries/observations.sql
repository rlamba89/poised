-- An episode's observations (plan C7, session S46; migration 00037): a history, never edited. The
-- handlers have checked the episode is the caller's hospital's (GetEpisode), and hold
-- LockEpisodeStatus while they add, correct or mark one.

-- name: ListObservations :many
-- Every reading, oldest first, with who entered it and, for one entered in error, who marked it.
SELECT o.id, o.entry_id, o.kind, o.value, o.value2, o.unit, o.note, o.choice, o.value_date, o.taken_at, o.entered_at, enterer.name AS entered_by_name,
       o.corrects, o.reason, o.superseded_by, o.error_at, marker.name AS error_by_name, o.error_reason
FROM observations o
JOIN users enterer ON enterer.id = o.entered_by
LEFT JOIN users marker ON marker.id = o.error_by
WHERE o.episode_id = $1
ORDER BY o.taken_at, o.entered_at, o.id;

-- name: AddObservation :one
-- entry_id groups the values saved together (S73); left out, the row is an entry of its own.
INSERT INTO observations (episode_id, entry_id, kind, value, value2, unit, note, choice, value_date, taken_at, entered_by, corrects, reason)
VALUES (sqlc.arg(episode_id), coalesce(sqlc.narg(entry_id), gen_random_uuid()), sqlc.arg(kind), sqlc.narg(value), sqlc.narg(value2),
        sqlc.narg(unit), sqlc.narg(note), sqlc.narg(choice), sqlc.narg(value_date), sqlc.arg(taken_at), sqlc.arg(user_id),
        sqlc.narg(corrects), sqlc.narg(reason))
RETURNING id, entry_id;

-- name: GetObservation :one
SELECT id, entry_id, kind, value, value2, unit, note, choice, value_date, taken_at, superseded_by, error_at
FROM observations WHERE id = $1 AND episode_id = $2;

-- name: SupersedeObservation :execrows
-- No row: it's already superseded or entered in error.
UPDATE observations SET superseded_by = sqlc.arg(by)
WHERE id = sqlc.arg(id) AND episode_id = sqlc.arg(episode_id) AND superseded_by IS NULL AND error_at IS NULL;

-- name: MarkObservationInError :execrows
-- No row: it's already superseded or entered in error.
UPDATE observations SET error_by = sqlc.arg(user_id), error_at = now(), error_reason = sqlc.arg(reason)::text
WHERE id = sqlc.arg(id) AND episode_id = sqlc.arg(episode_id) AND superseded_by IS NULL AND error_at IS NULL;

-- name: EntryCounts :one
-- How many values the entry holds, and how many still count: none at all is a 404, none counting a 409.
SELECT count(*)::int AS total,
       count(*) FILTER (WHERE superseded_by IS NULL AND error_at IS NULL)::int AS counting
FROM observations WHERE episode_id = $1 AND entry_id = $2;

-- name: MarkEntryInError :execrows
-- S73: the wrong patient's results typed in. Every value of the entry that still counts is marked
-- with one reason, in one transaction; the rest are already corrected or in error and stay as they are.
UPDATE observations SET error_by = sqlc.arg(user_id), error_at = now(), error_reason = sqlc.arg(reason)::text
WHERE episode_id = sqlc.arg(episode_id) AND entry_id = sqlc.arg(entry_id)
  AND superseded_by IS NULL AND error_at IS NULL;
