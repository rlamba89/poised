-- The audit log (plan C1, session S11; STF-06). Rows are only ever inserted (00009_audit_log.sql).

-- name: InsertAudit :exec
-- at is the server's clock (Deps.Clock), so tests can place rows in time. actor_org_id: staff of
-- another trust, named only by their trust (S28), with no user_id. support: Preopsis support, a
-- platform admin who isn't a member of this trust (S65, OPS-06); the row still names them.
INSERT INTO audit_log (at, org_id, hospital_id, actor, user_id, actor_org_id, action, route, status, patient_ids, episode_ids,
                       document_template_id, support)
VALUES (sqlc.arg(at), sqlc.arg(org_id), sqlc.narg(hospital_id), sqlc.arg(actor), sqlc.narg(user_id), sqlc.narg(actor_org_id),
        sqlc.arg(action), sqlc.arg(route), sqlc.arg(status), sqlc.arg(patient_ids)::uuid[], sqlc.arg(episode_ids)::uuid[],
        sqlc.narg(document_template_id), sqlc.arg(support));

-- name: ListAudit :many
-- One trust's log, newest first, with the filters that are set: someone (a staff member, staff of
-- another trust (actor_org_id, S28), patients_only for the patient's link, or support_only for
-- Preopsis support (S65)), a time range
-- [from_at, to_at), and patients (any of patient_ids, when by_patient). template_name: the document
-- printed (S55), read now, as the log holds only its id.
-- after_at and after_id page it (S64): the rows after the one they name, in the same order, so the
-- export can read a real trust's log a page at a time instead of all of it at once. The screen
-- leaves them unset and takes the first page. The comparison is on the whole row, against the
-- largest values when there is no cursor, so Postgres seeks straight to the page with
-- audit_log_org_page_idx (org_id, at DESC, id DESC) rather than filtering everything newer.
SELECT a.id, a.at, a.hospital_id, h.name AS hospital_name, a.actor, a.user_id,
       u.name AS user_name, u.email AS user_email, a.actor_org_id, o.name AS actor_org_name,
       a.action, a.route, a.status, a.patient_ids, a.episode_ids, dt.name AS template_name, a.support
FROM audit_log a
LEFT JOIN hospitals h ON h.id = a.hospital_id
LEFT JOIN users u ON u.id = a.user_id
LEFT JOIN orgs o ON o.id = a.actor_org_id
LEFT JOIN document_templates dt ON dt.id = a.document_template_id
WHERE a.org_id = sqlc.arg(org_id)
  AND (sqlc.narg(user_id)::uuid IS NULL OR a.user_id = sqlc.narg(user_id))
  AND (sqlc.narg(actor_org_id)::uuid IS NULL OR a.actor_org_id = sqlc.narg(actor_org_id))
  AND (NOT sqlc.arg(patients_only)::boolean OR a.actor = 'patient')
  AND (NOT sqlc.arg(support_only)::boolean OR a.support)
  AND (sqlc.narg(from_at)::timestamptz IS NULL OR a.at >= sqlc.narg(from_at))
  AND (sqlc.narg(to_at)::timestamptz IS NULL OR a.at < sqlc.narg(to_at))
  AND (NOT sqlc.arg(by_patient)::boolean OR a.patient_ids && sqlc.arg(patient_ids)::uuid[])
  AND (a.at, a.id) < (coalesce(sqlc.narg(after_at)::timestamptz, 'infinity'),
                      coalesce(sqlc.narg(after_id)::bigint, 9223372036854775807))
ORDER BY a.at DESC, a.id DESC
LIMIT sqlc.arg(max_rows);

-- name: ListAuditUsers :many
-- The staff who appear in a trust's log, for the "Who" filter. People removed from the trust
-- are still listed: their past actions stay (STF-04).
SELECT DISTINCT u.id, u.name, u.email
FROM audit_log a
JOIN users u ON u.id = a.user_id
WHERE a.org_id = $1
ORDER BY u.name, u.email;

-- name: AuditHasSupport :one
-- Whether Preopsis support appears in a trust's log, for the "Who" filter's own option (S65).
SELECT EXISTS (SELECT 1 FROM audit_log WHERE org_id = $1 AND support);

-- name: ListAuditTrusts :many
-- The other trusts whose staff appear in a trust's log, named only by the trust (S28), for the
-- "Who" filter.
SELECT DISTINCT o.id, o.name
FROM audit_log a
JOIN orgs o ON o.id = a.actor_org_id
WHERE a.org_id = $1
ORDER BY o.name, o.id;

-- name: MatchAuditPatients :many
-- The trust's patients that a "Patient" filter names: part of their name ("Jane Smith" or
-- "Smith Jane"), part of a hospital number on one of their episodes (S13 moved it there), their
-- national ID (exactly, as normalised), or their record's id.
SELECT p.id FROM patients p
WHERE p.org_id = sqlc.arg(org_id) AND (
    p.id::text = lower(sqlc.arg(query)::text)
    OR strpos(lower(p.first_name || ' ' || p.last_name), lower(sqlc.arg(query))) > 0
    OR strpos(lower(p.last_name || ' ' || p.first_name), lower(sqlc.arg(query))) > 0
    OR (sqlc.arg(national_id)::text <> '' AND p.national_id = sqlc.arg(national_id))
    OR EXISTS (SELECT 1 FROM episodes e WHERE e.patient_id = p.id AND e.org_id = p.org_id
               AND e.hospital_number <> '' AND strpos(lower(e.hospital_number), lower(sqlc.arg(query))) > 0));

-- name: AuditPatientNames :many
-- The names of the trust's patients in a page of the log, read now (the log holds only IDs).
SELECT id, first_name, last_name, coalesce(national_id, '')::text AS national_id FROM patients
WHERE org_id = $1 AND id = ANY (sqlc.arg(ids)::uuid[]);
