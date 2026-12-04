-- PROMs on an episode (plan C9, session S57; PRM-01, PRM-02): the plan copied from its procedure,
-- the baseline forms, and the platform questionnaires of the licensed instruments (migration 00046:
-- no trust or author, `proms` naming the instrument), published from Go's locked JSON as the
-- assessments are (assessments.sql).

-- name: ProcedurePromsPlan :one
-- The procedure's plan as stored, for a new episode or a change of procedure.
SELECT proms_plan, proms_with_hq FROM procedures WHERE id = sqlc.arg(id) AND org_id = sqlc.arg(org_id);

-- name: SetEpisodePromsPlan :exec
-- The episode's copy of its procedure's plan (S57 answers 2), each line marked where its hospital
-- couldn't use it (answers 3).
UPDATE episodes SET proms_plan = sqlc.arg(plan), proms_with_hq = sqlc.arg(with_hq) WHERE id = sqlc.arg(id);

-- name: LockPromsDefinition :exec
-- Two episodes made at once publish an instrument's version once.
SELECT pg_advisory_xact_lock(hashtext('proms:' || sqlc.arg(instrument)::text));

-- name: MatchingPromsVersion :one
-- The instrument's newest version, published or retired, whose one chapter is this content (see
-- MatchingAssessmentVersion: two builds serving at once reuse each other's versions).
SELECT v.id AS version_id
FROM questionnaires q
JOIN questionnaire_versions v ON v.questionnaire_id = q.id AND v.status IN ('published', 'retired')
JOIN chapters c ON c.version_id = v.id
WHERE q.proms = sqlc.arg(instrument) AND c.content = sqlc.arg(content)::jsonb
ORDER BY v.version_no DESC
LIMIT 1;

-- name: PromsQuestionnaire :one
-- The instrument's questionnaire, made the first time it's needed, with the name Go has now.
INSERT INTO questionnaires (proms, name, description)
VALUES (sqlc.arg(instrument), sqlc.arg(name), '')
ON CONFLICT (proms) WHERE proms IS NOT NULL DO UPDATE SET name = EXCLUDED.name
RETURNING id;

-- name: PublishPromsVersion :one
-- A new published version of the instrument, its content as one patient Question Set.
WITH v AS (
    INSERT INTO questionnaire_versions (questionnaire_id, version_no, status)
    SELECT sqlc.arg(questionnaire_id), coalesce(max(version_no), 0) + 1, 'published'
    FROM questionnaire_versions WHERE questionnaire_id = sqlc.arg(questionnaire_id)
    RETURNING id
), c AS (
    INSERT INTO chapters (version_id, position, name, audience, content)
    SELECT v.id, 1, sqlc.arg(name), 'patient', sqlc.arg(content)::jsonb FROM v
    RETURNING version_id
)
SELECT c.version_id FROM c;

-- name: AddPromsForm :exec
-- One baseline form (S57). A line the episode already has a form for (a started one kept through
-- a change of procedure) isn't added twice.
INSERT INTO episode_forms (episode_id, version_id, kind, proms, proms_at, proms_days)
VALUES (sqlc.arg(episode_id), sqlc.arg(version_id), 'proms', sqlc.arg(proms), sqlc.arg(at), sqlc.narg(days))
ON CONFLICT (episode_id, proms, proms_at, coalesce(proms_days, 0)) WHERE kind = 'proms' DO NOTHING;

-- name: DeleteUnstartedPromsForms :exec
-- A change of procedure (S57 answers 2): the PROMs forms nobody has started go (their pre-filled
-- answers with them); a started or sent one stays.
DELETE FROM episode_forms f
WHERE f.episode_id = $1 AND f.kind = 'proms' AND f.status = 'open'
  AND NOT EXISTS (SELECT 1 FROM episode_answers a WHERE a.episode_form_id = f.id AND a.actor = 'patient' AND a.started);

-- name: RefillPromsAnswers :exec
-- An untouched pre-filled baseline follows its HQ's answers (Rahul, 30 Nov): filled again, at the
-- same revision so it still isn't started. Only if the answers differ, and never once the patient (or
-- staff for them) has saved it or answered its card.
UPDATE episode_answers a SET data = sqlc.arg(data), prefill = sqlc.arg(prefill), updated_at = now()
FROM episode_forms f
WHERE f.id = a.episode_form_id AND f.id = sqlc.arg(form_id) AND f.kind = 'proms' AND f.status = 'open'
  AND a.chapter_id = sqlc.arg(chapter_id) AND a.actor = 'patient' AND a.prefill IS NOT NULL AND NOT a.started
  AND a.data IS DISTINCT FROM sqlc.arg(data)::jsonb;

-- name: ClearUntouchedPromsPrefill :exec
-- The same, when the HQ's answers fill nothing any more: the set has no answers again.
DELETE FROM episode_answers a USING episode_forms f
WHERE f.id = a.episode_form_id AND f.id = sqlc.arg(form_id) AND f.kind = 'proms' AND f.status = 'open'
  AND a.chapter_id = sqlc.arg(chapter_id) AND a.actor = 'patient' AND a.prefill IS NOT NULL AND NOT a.started;

-- name: ListEpisodePromsForms :many
-- The episode's PROMs forms, oldest first, each with its instrument's one Question Set, the
-- patient's answers so far (with what was pre-filled), who sent it and its latest result: for the
-- HQ's form (asked with it), the patient's home and the episode's PROMs panel. A licensed
-- instrument has one Question Set; a check-in (S58) would give a row per set.
SELECT f.id, f.proms::text AS proms, f.proms_at::text AS proms_at, f.proms_days, f.status, f.submitted_at, f.created_at,
       q.name, c.id AS chapter_id, c.name AS chapter_name, c.content,
       a.data AS answers, coalesce(a.revision, 0)::int AS revision, a.prefill, a.prefill_choice, a.prefill_choice_at,
       coalesce(a.started, false)::boolean AS started, eu.name AS entered_by_name, su.name AS submitted_by_name,
       o.result, o.error AS result_error
FROM episode_forms f
JOIN questionnaire_versions v ON v.id = f.version_id
JOIN questionnaires q ON q.id = v.questionnaire_id
JOIN chapters c ON c.version_id = f.version_id
LEFT JOIN episode_answers a ON a.episode_form_id = f.id AND a.chapter_id = c.id AND a.actor = 'patient'
LEFT JOIN users eu ON eu.id = a.updated_by
LEFT JOIN users su ON su.id = f.submitted_by
LEFT JOIN LATERAL (SELECT x.result, x.error FROM form_outputs x WHERE x.episode_form_id = f.id ORDER BY x.id DESC LIMIT 1) o ON true
WHERE f.episode_id = $1 AND f.kind = 'proms'
ORDER BY f.created_at, f.proms_at, coalesce(f.proms_days, 0), f.proms, f.id, c.position;

-- name: SubmitPromsForm :execrows
-- Sends a PROMs form, freezing the patient's answers (SavePatientAnswers saves only while it's
-- open). submitted_by: staff on the patient's behalf, NULL for the patient. No row: already sent.
UPDATE episode_forms SET status = 'submitted', submitted_at = now(), submitted_by = sqlc.narg(submitted_by)
WHERE id = sqlc.arg(form_id) AND kind = 'proms' AND status = 'open';

-- name: PromsFormAnswers :one
-- The patient's answers to a PROMs form's one Question Set ('{}' with none), for its result.
SELECT coalesce((SELECT a.data FROM episode_answers a WHERE a.episode_form_id = f.id AND a.actor = 'patient' LIMIT 1), '{}'::jsonb)::jsonb AS data
FROM episode_forms f WHERE f.id = $1;

-- name: EpisodePromsPlan :one
-- The episode's copy of its plan, for its PROMs panel, with its hospital's name ("not at …").
SELECT e.proms_plan, e.proms_with_hq, h.name AS hospital_name
FROM episodes e JOIN hospitals h ON h.id = e.hospital_id WHERE e.id = $1;
