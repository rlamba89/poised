-- The trust's care pathways (session S60; PB-741): a library of timed steps, each procedure
-- pointing at one (procedures.pathway_id). An episode copies the steps when it's made, so a change
-- reaches new episodes only. A pathway is never deleted: it's retired, like a procedure.

-- name: ListPathways :many
-- The trust's pathways for managing them, retired ones included, with the procedures using each.
SELECT w.id, w.name, w.steps, w.proms_with_hq, w.revision, w.retired, w.updated_at,
       (SELECT coalesce(jsonb_agg(p.name ORDER BY lower(p.name)), '[]'::jsonb)
        FROM procedures p WHERE p.pathway_id = w.id)::jsonb AS procedure_names
FROM pathways w
WHERE w.org_id = sqlc.arg(org_id)
ORDER BY w.retired, lower(w.name), w.id;

-- name: GetPathway :one
-- One of the trust's pathways, as stored, for a change.
SELECT id, name, steps, proms_with_hq, revision, retired FROM pathways
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id)
FOR UPDATE;

-- name: CreatePathway :one
INSERT INTO pathways (org_id, name, steps, proms_with_hq, updated_by)
VALUES (sqlc.arg(org_id), sqlc.arg(name), sqlc.arg(steps), sqlc.arg(proms_with_hq), sqlc.arg(updated_by))
RETURNING id;

-- name: UpdatePathway :execrows
-- A change, with the revision the page loaded: no row means someone else saved first (409 stale),
-- as a document template's save does (S54).
UPDATE pathways
SET name = sqlc.arg(name), steps = sqlc.arg(steps), proms_with_hq = sqlc.arg(proms_with_hq), retired = sqlc.arg(retired),
    revision = revision + 1, updated_by = sqlc.arg(updated_by), updated_at = now()
WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id) AND revision = sqlc.arg(revision);

-- name: OfferedPathways :many
-- The pathways a procedure may be pointed at: the trust's own, not retired. The one it already has
-- stays on it even when retired (as a retired procedure stays on its episodes).
SELECT id, name FROM pathways WHERE org_id = sqlc.arg(org_id) AND NOT retired ORDER BY lower(name), id;

-- name: ProcedurePathway :one
-- The steps and the baseline setting a new episode copies from its procedure's pathway, if it has
-- one. A retired pathway still gives its steps: it stays on the procedures that use it.
SELECT coalesce(w.steps, '[]'::jsonb)::jsonb AS steps, coalesce(w.proms_with_hq, true)::boolean AS proms_with_hq
FROM procedures p LEFT JOIN pathways w ON w.id = p.pathway_id
WHERE p.id = sqlc.arg(id) AND p.org_id = sqlc.arg(org_id);

-- name: PathwayIsTheTrusts :one
-- Whether the id is one of the trust's pathways, and whether it's retired: the procedures POST and
-- PATCH refuse another trust's or a retired one (S60 brief).
SELECT retired FROM pathways WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id);

-- --- An episode's own copy of the steps ---

-- name: SetEpisodePathway :exec
-- The episode's copy of its procedure's pathway, each form step marked where its hospital couldn't
-- use its questionnaire (S57 answers 3).
UPDATE episodes SET pathway = sqlc.arg(steps), proms_with_hq = sqlc.arg(with_hq) WHERE id = sqlc.arg(id);

-- name: EpisodePathway :one
-- The episode's steps with everything the timeline needs: its anchor dates, its hospital's name and
-- time zone, and its PROMs opt-out (PRM-04).
SELECT e.org_id, e.hospital_id, e.pathway, e.proms_with_hq, e.created_at, e.poa_date, e.planned_date, e.discharged_at, e.status,
       h.name AS hospital_name, h.timezone,
       -- S61: the HQ step sends the invite on its day, so everything that schedules the steps needs
       -- to know whether one has already reached the patient, or the HQ has been sent anyway.
       e.invited_at, f.submitted_at AS hq_submitted_at,
       e.proms_opted_out_at, e.proms_opted_out_by, e.proms_opted_out_reason, u.name AS proms_opted_out_by_name
FROM episodes e JOIN hospitals h ON h.id = e.hospital_id
JOIN episode_forms f ON f.episode_id = e.id AND f.kind = 'hq'
LEFT JOIN users u ON u.id = e.proms_opted_out_by
WHERE e.id = $1;

-- --- Information steps (S60 answers 4) ---

-- name: AddPathwayInfo :exec
-- One information step's item on the episode, shown from its day and not before. The step's own id
-- keeps it to one row, so a change of the dates finds it again rather than adding another; an item
-- the episode already has from its procedure's list keeps that row (it's shown at once).
INSERT INTO episode_info_items (episode_id, content_item_id, from_procedure, position, pathway_step, shown_from)
SELECT sqlc.arg(episode_id), c.id, true,
       (SELECT coalesce(max(position), 0) + 1 FROM episode_info_items WHERE episode_id = sqlc.arg(episode_id)),
       sqlc.arg(step), sqlc.arg(shown_from)
FROM content_items c
WHERE c.id = sqlc.arg(content_item_id) AND (c.org_id IS NULL OR c.org_id = sqlc.arg(org_id))
ON CONFLICT (episode_id, content_item_id) DO UPDATE
    SET pathway_step = EXCLUDED.pathway_step, shown_from = EXCLUDED.shown_from
    WHERE episode_info_items.pathway_step = EXCLUDED.pathway_step;

-- name: DeletePathwayInfoExcept :execrows
-- The information items this episode holds for steps that are no longer scheduled: the pathway
-- changed with its procedure, or the step's anchor date isn't known any more, so nothing should be
-- shown for it. keep names the steps about to be written.
DELETE FROM episode_info_items
WHERE episode_id = sqlc.arg(episode_id) AND pathway_step IS NOT NULL
  AND NOT (pathway_step = ANY (coalesce(sqlc.arg(keep)::uuid[], '{}'::uuid[])));

-- --- Task steps (S60) ---

-- name: AddStepTask :execrows
-- One task step's task, made by the pathway job on its day. No row if the episode already has that
-- step's task: a step makes its task once.
INSERT INTO tasks (episode_id, title, team, created_by_step)
VALUES (sqlc.arg(episode_id), sqlc.arg(title), sqlc.arg(team), sqlc.arg(step))
ON CONFLICT (episode_id, created_by_step) WHERE created_by_step IS NOT NULL DO NOTHING;

-- name: EpisodeStepTasks :many
-- The steps of this episode that have already made their task.
SELECT created_by_step FROM tasks WHERE episode_id = $1 AND created_by_step IS NOT NULL;

-- name: DropPathwayInfoSteps :exec
-- A clinician has taken a video or leaflet off this episode's Information (S36). Any information
-- step naming it goes from the episode's own copy of the steps too (S60), so a later re-scheduling
-- — the operation date moves — doesn't put it back, and the Pathway panel stops listing it. The
-- trust's pathway itself is untouched: this is one episode's own copy.
UPDATE episodes SET pathway = (
    SELECT coalesce(jsonb_agg(s.value ORDER BY s.ord), '[]'::jsonb)
    FROM jsonb_array_elements(pathway) WITH ORDINALITY AS s(value, ord)
    WHERE NOT (s.value->>'kind' = 'information' AND s.value->>'content' = sqlc.arg(content_item_id)::text))
WHERE id = sqlc.arg(episode_id);

-- --- Message steps and the HQ step (session S61) ---

-- name: ClaimStepMessage :execrows
-- Takes a step's message before it's sent, so it goes once even if two runners decide together (as
-- S58's forms are taken). No row: it has already been tried, and it is never retried.
INSERT INTO episode_step_messages (episode_id, step, tried_at)
VALUES (sqlc.arg(episode_id), sqlc.arg(step), sqlc.arg(now))
ON CONFLICT (episode_id, step) DO NOTHING;

-- name: StepMessageSent :exec
-- How the step's message went, for the Pathway panel.
UPDATE episode_step_messages SET sent = sqlc.arg(sent)
WHERE episode_id = sqlc.arg(episode_id) AND step = sqlc.arg(step);

-- name: EpisodeStepMessages :many
-- The episode's steps that have already sent their message, and how it went.
SELECT step, tried_at, sent FROM episode_step_messages WHERE episode_id = $1;

-- name: AddStepFlag :execrows
-- The amber flag a questionnaire before the operation raises when its window closes unanswered
-- (S61 answers 4). No row: that step has already raised it, cleared or not — it is never raised
-- twice.
INSERT INTO episode_flags (episode_id, name, pathway_step)
VALUES (sqlc.arg(episode_id), sqlc.arg(name), sqlc.arg(step))
ON CONFLICT (episode_id, pathway_step) WHERE pathway_step IS NOT NULL DO NOTHING;
