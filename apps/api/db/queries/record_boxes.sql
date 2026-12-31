-- A trust's own clinical record boxes and lines (session S74; migration 00057). One row is either
-- the lines the trust added to one of Preopsis's boxes (platform_box names it) or a box of its own.
-- internal/observation turns the rows into "the boxes at this hospital" (its Set), which the list,
-- the entry, the correction, the documents and the summary all read, so none of them can disagree.

-- name: ListRecordBoxes :many
-- Every row of the trust, for the admin's page: ours first, then the trust's own by name.
SELECT b.id, b.hospital_id, coalesce(h.name, '')::text AS hospital_name, b.platform_box, b.name, b.lines,
       b.on_summary, b.revision, b.retired, b.updated_at, coalesce(u.name, '')::text AS updated_by_name
FROM record_boxes b
LEFT JOIN hospitals h ON h.id = b.hospital_id
LEFT JOIN users u ON u.id = b.updated_by
WHERE b.org_id = sqlc.arg(org_id)
ORDER BY (b.platform_box IS NULL), lower(b.name), b.id;

-- name: RecordBoxesAt :many
-- The trust's rows that apply at one hospital: its own boxes for every hospital or for this one,
-- and the lines it added to ours (always the whole trust's).
SELECT id, platform_box, name, lines, on_summary, retired FROM record_boxes
WHERE org_id = sqlc.arg(org_id) AND (hospital_id IS NULL OR hospital_id = sqlc.arg(hospital_id))
ORDER BY (platform_box IS NULL), lower(name), id;

-- name: LockRecordBoxesAt :many
-- RecordBoxesAt with the rows held, so a change that locks a line (S74 answers 2) can't be decided
-- while an entry using it is being saved: the entry's transaction holds them until it commits.
SELECT id, platform_box, name, lines, on_summary, retired FROM record_boxes
WHERE org_id = sqlc.arg(org_id) AND (hospital_id IS NULL OR hospital_id = sqlc.arg(hospital_id))
ORDER BY (platform_box IS NULL), lower(name), id
FOR SHARE;

-- name: GetRecordBox :one
-- One row of the trust, as stored, for a change: held, so the used lines are read under the lock.
SELECT id, hospital_id, platform_box, name, lines, on_summary, revision, retired FROM record_boxes
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id)
FOR UPDATE;

-- name: CreateRecordBox :one
INSERT INTO record_boxes (org_id, hospital_id, platform_box, name, lines, on_summary, updated_by)
VALUES (sqlc.arg(org_id), sqlc.narg(hospital_id), sqlc.narg(platform_box), sqlc.arg(name), sqlc.arg(lines),
        sqlc.arg(on_summary), sqlc.arg(updated_by))
RETURNING id;

-- name: UpdateRecordBox :execrows
-- A change, with the revision the page loaded: no row means someone else saved first (409 stale).
UPDATE record_boxes
SET name = sqlc.arg(name), lines = sqlc.arg(lines), on_summary = sqlc.arg(on_summary), retired = sqlc.arg(retired),
    revision = revision + 1, updated_by = sqlc.arg(updated_by), updated_at = now()
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id) AND revision = sqlc.arg(revision);

-- name: UsedRecordLines :many
-- Which of these lines a clinician has already used anywhere in the trust: their name, type and
-- unit are then fixed, and they can't be taken away (S74 answers 2).
SELECT DISTINCT o.kind FROM observations o JOIN episodes e ON e.id = o.episode_id
WHERE e.org_id = sqlc.arg(org_id) AND o.kind = ANY (sqlc.arg(kinds)::text[]);

-- name: UsableRecordBoxes :many
-- The ids of the trust's own boxes a document template may name: those for every hospital, and,
-- for a template of one hospital, that hospital's own too (S74).
SELECT id FROM record_boxes
WHERE org_id = sqlc.arg(org_id) AND platform_box IS NULL
  AND (hospital_id IS NULL OR hospital_id = sqlc.narg(hospital_id));
