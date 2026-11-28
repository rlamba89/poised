-- Document templates (S54): Preopsis's ready-made ones (org_id NULL) and each trust's own.

-- name: ListPlatformTemplates :many
-- Preopsis's templates, retired ones included (last), for the platform admin's page.
SELECT t.id, t.name, t.blocks, t.revision, t.retired, t.updated_at, coalesce(u.name, '') AS updated_by_name
FROM document_templates t
LEFT JOIN users u ON u.id = t.updated_by
WHERE t.org_id IS NULL
ORDER BY t.retired, lower(t.name), t.id;

-- name: ListTrustTemplates :many
-- The trust's Templates page: its own, retired ones included, then Preopsis's active ones (to copy).
SELECT t.id, (t.org_id IS NULL)::boolean AS platform, t.hospital_id, coalesce(h.name, '') AS hospital_name, t.name, t.blocks,
       t.revision, t.retired, t.updated_at, coalesce(u.name, '') AS updated_by_name
FROM document_templates t
LEFT JOIN users u ON u.id = t.updated_by
LEFT JOIN hospitals h ON h.id = t.hospital_id
WHERE t.org_id = sqlc.arg(org_id) OR (t.org_id IS NULL AND NOT t.retired)
ORDER BY (t.org_id IS NULL), t.retired, lower(t.name), t.id;

-- name: ListHospitalTemplates :many
-- What a clinician at the hospital may open a document with: the trust's active templates for
-- every hospital and this hospital's own; Preopsis's active ones only while it has none of those
-- (DOC-03); and the hospital's default document (S55), always, in the same order (verification 1,
-- V-4).
SELECT t.id, (t.org_id IS NULL)::boolean AS platform, t.name, t.blocks
FROM document_templates t
WHERE NOT t.retired
  AND (t.id = sqlc.narg(default_id)::uuid
       OR (t.org_id = sqlc.arg(org_id)::uuid AND (t.hospital_id IS NULL OR t.hospital_id = sqlc.arg(hospital_id)::uuid))
       OR (t.org_id IS NULL AND NOT EXISTS (
             SELECT 1 FROM document_templates o
             WHERE o.org_id = sqlc.arg(org_id)::uuid AND NOT o.retired
               AND (o.hospital_id IS NULL OR o.hospital_id = sqlc.arg(hospital_id)::uuid))))
ORDER BY lower(t.name), t.id;

-- name: GetDocumentTemplate :one
-- One template, if it's Preopsis's (owner NULL) or this owner's; for a change. A platform admin
-- passes no owner, so only Preopsis's are found.
SELECT id, org_id, hospital_id, name, blocks, revision, retired
FROM document_templates
WHERE id = sqlc.arg(id) AND (org_id IS NULL OR org_id = sqlc.narg(owner))
FOR UPDATE;

-- name: CreateDocumentTemplate :one
INSERT INTO document_templates (org_id, hospital_id, name, blocks, created_by, updated_by)
VALUES (sqlc.narg(org_id), sqlc.narg(hospital_id), sqlc.arg(name), sqlc.arg(blocks), sqlc.arg(by), sqlc.arg(by))
RETURNING id;

-- name: UpdateDocumentTemplate :exec
UPDATE document_templates
SET name = sqlc.arg(name), blocks = sqlc.arg(blocks), retired = sqlc.arg(retired), revision = revision + 1,
    updated_by = sqlc.arg(by), updated_at = now()
WHERE id = sqlc.arg(id);

-- name: GetUsableTemplate :one
-- A template a hospital may use if it's chosen as its default (S55): active, and Preopsis's, or the
-- trust's for every hospital or for this one. No row: retired, another hospital's, another trust's.
SELECT id, name, blocks, (org_id IS NULL)::boolean AS platform
FROM document_templates
WHERE id = sqlc.arg(id) AND NOT retired
  AND (org_id IS NULL
       OR (org_id = sqlc.arg(org_id)::uuid AND (hospital_id IS NULL OR hospital_id = sqlc.narg(hospital_id)::uuid)));

-- name: GetPlatformDefaultTemplate :one
-- Preopsis's default document, if it's active: the fallback when a hospital has chosen none (S55;
-- marked, not found by name: verification 1, V-2).
SELECT id, name, blocks, true::boolean AS platform
FROM document_templates
WHERE org_id IS NULL AND platform_default AND NOT retired;

-- name: ListDefaultDocumentChoices :many
-- What the Settings page offers for the default document (S55): Preopsis's active templates, then
-- the trust's (each for every hospital or one).
SELECT t.id, t.name, (t.org_id IS NULL)::boolean AS platform, t.hospital_id, t.platform_default
FROM document_templates t
WHERE NOT t.retired AND (t.org_id IS NULL OR t.org_id = sqlc.arg(org_id)::uuid)
ORDER BY (t.org_id IS NOT NULL), lower(t.name), t.id;
