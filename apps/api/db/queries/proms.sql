-- PROMs on an episode (plan C9, session S57; PRM-01, PRM-02): the plan copied from its procedure,
-- the baseline forms, and the platform questionnaires of the licensed instruments (migration 00046:
-- no trust or author, `proms` naming the instrument), published from Go's locked JSON as the
-- assessments are (assessments.sql).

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
-- It is stamped with this build's clinical logic number (S66), as a trust's publish is.
WITH v AS (
    INSERT INTO questionnaire_versions (questionnaire_id, version_no, status, logic)
    SELECT sqlc.arg(questionnaire_id), coalesce(max(version_no), 0) + 1, 'published', sqlc.arg(logic)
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

-- name: DeleteUnstartedBaselineForms :exec
-- A change of procedure (S57 answers 2): the baseline PROMs forms nobody has started go (their
-- pre-filled answers with them); a started or sent one stays.
-- Only the baselines: the follow-ups after discharge are a schedule of their own, remade from the
-- new plan by DeleteUnstartedFollowupForms and makeFollowups (verification 3, finding 1), so
-- sweeping them up here left a discharged episode with none at all.
DELETE FROM episode_forms f
WHERE f.episode_id = $1 AND f.kind = 'proms' AND f.proms_at = 'baseline' AND f.status = 'open'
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
-- instrument has one Question Set; a check-in (S58) gives a row per set. S58 adds a follow-up's
-- dates and what has been sent (due_at, closes_at, opened_at, reminded_at, told_at), so the panel
-- and the home can say which time point it is and where it has got to.
SELECT f.id, f.proms::text AS proms, f.proms_at::text AS proms_at, f.proms_days, f.status, f.submitted_at, f.created_at,
       f.due_at, f.closes_at, f.opened_at, f.reminded_at, f.told_at, f.closed_reason, -- S58's follow-ups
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
-- open). submitted_by: staff on the patient's behalf, NULL for the patient. No row: already sent,
-- or a follow-up whose window has closed (verification 2, finding 2: the job may not have marked
-- it Missed yet, and a late answer isn't a 6-month score). A baseline has no window.
UPDATE episode_forms SET status = 'submitted', submitted_at = now(), submitted_by = sqlc.narg(submitted_by)
WHERE id = sqlc.arg(form_id) AND kind = 'proms' AND status = 'open'
  AND (closes_at IS NULL OR closes_at > now());

-- name: PromsFormAnswers :one
-- The patient's answers to a PROMs form's one Question Set ('{}' with none), for its result.
SELECT coalesce((SELECT a.data FROM episode_answers a WHERE a.episode_form_id = f.id AND a.actor = 'patient' LIMIT 1), '{}'::jsonb)::jsonb AS data
FROM episode_forms f WHERE f.id = $1;

-- PROMs follow-ups after discharge (session S58; PRM-03, PRM-04). The forms are made when the
-- episode is discharged (question 2), with their due and closing dates from internal/proms.Dates;
-- internal/jobs opens each one on its due day, reminds once and marks the window's end Missed.

-- name: PublishedCheckInVersion :one
-- The trust's check-in's newest published version, for a plan line that asks one after discharge.
-- No row: it has none published, so that line can't be asked.
SELECT v.id AS version_id, q.name
FROM questionnaires q
JOIN questionnaire_versions v ON v.questionnaire_id = q.id AND v.status = 'published'
WHERE q.id = sqlc.arg(id) AND q.org_id = sqlc.arg(org_id)::uuid AND q.checkin
  AND (q.hospital_id IS NULL OR q.hospital_id = sqlc.arg(hospital_id)::uuid)
ORDER BY v.version_no DESC
LIMIT 1;

-- name: AddFollowupForm :execrows
-- One follow-up form, made at discharge. Discharging again with another date moves one the patient
-- has never been asked for (question 2: "a changed discharge date moves them"), whatever its
-- status: a follow-up means "N days after **this** discharge", so a row made by a discharge that
-- has been undone and redated belongs to the new date, and gets the new discharge's status and
-- reason as well (verification 5, finding 1). One already open for the patient, or finished, keeps
-- its dates, and no row is counted, so the General notes say only what was really scheduled
-- (verification 1, finding 2). status is 'open', or 'opted_out' with its reason while the
-- episode's follow-ups are stopped (PRM-04): nothing may be asked for, and a resume brings them
-- back.
INSERT INTO episode_forms (episode_id, version_id, kind, proms, proms_at, proms_days, due_at, closes_at, status, closed_reason)
VALUES (sqlc.arg(episode_id), sqlc.arg(version_id), 'proms', sqlc.arg(proms), sqlc.arg(at), sqlc.arg(days),
        sqlc.arg(due_at), sqlc.arg(closes_at), sqlc.arg(status), sqlc.narg(reason))
ON CONFLICT (episode_id, proms, proms_at, coalesce(proms_days, 0)) WHERE kind = 'proms'
DO UPDATE SET version_id = EXCLUDED.version_id, due_at = EXCLUDED.due_at, closes_at = EXCLUDED.closes_at,
              status = EXCLUDED.status, closed_reason = EXCLUDED.closed_reason
WHERE episode_forms.opened_at IS NULL AND episode_forms.status <> 'submitted'
  -- Only when its **dates** really move (S60; test report 1, F5). The episode's steps are written
  -- again whenever any one of its dates moves, so a discharge re-writes the steps counted from the
  -- operation too; taking the status from the new discharge there put a questionnaire that was
  -- already over — Missed before the patient could be asked — back to Not due, and said in the
  -- General notes that it had just been scheduled. A row the schedule leaves where it is counts no
  -- row either, so a change that didn't touch the questionnaires says nothing about them.
  AND (episode_forms.version_id, episode_forms.due_at, episode_forms.closes_at)
      IS DISTINCT FROM (EXCLUDED.version_id, EXCLUDED.due_at, EXCLUDED.closes_at);

-- name: DeleteUnstartedFollowupForms :many
-- Undoing the discharge (question 2), and the first half of a change of procedure (answer 9): the
-- follow-up forms nobody has started go; a started or finished one stays, with its answers.
--
-- "Nobody has started" is still open, **or** never asked for at all, whatever its status
-- (verification 5, finding 1): a follow-up means "N days after **this** discharge", so one left
-- Opted out by a stop, or Closed or Missed before the patient could be asked, was dated from the
-- discharge being undone and must go with it. Taking only `open` rows left those behind for a
-- resume months later to revive, and nothing could ever re-date them. One the patient has been
-- asked for and that has finished keeps its row, because it records that they were asked.
--
-- keep names the lines the caller is about to write, as '<proms>:<anchor>:<days>' (verification 6,
-- finding 1): one of those stays as it is, because the schedule still asks the very same
-- questionnaire at the very same time point, and AddFollowupForm then re-dates it in place if its
-- dates have moved and leaves it alone if they haven't. Without it a change of procedure threw away
-- opened_at and told_at and asked the patient a second time for the same questionnaire; keeping
-- only the rows already asked for threw away one that was over before anyone could be asked and
-- started it again (S60 test report 1, F4 and F5). The undo passes none: every unstarted form goes
-- with the discharge that dated it.
--
-- It returns what it removed, so the General notes can say whether those were follow-ups after
-- discharge or questionnaires at another time point (test report 1, F7).
DELETE FROM episode_forms f
WHERE f.episode_id = $1 AND f.kind = 'proms' AND f.proms_at <> 'baseline'
  AND f.status <> 'submitted' AND (f.status = 'open' OR f.opened_at IS NULL)
  AND (f.proms || ':' || f.proms_at || ':' || coalesce(f.proms_days, 0)) <> ALL (coalesce(sqlc.arg(keep)::text[], '{}'::text[]))
  AND NOT EXISTS (SELECT 1 FROM episode_answers a WHERE a.episode_form_id = f.id AND a.actor = 'patient' AND a.started)
RETURNING f.proms_at::text AS proms_at, coalesce(f.proms_days, 0)::int AS proms_days;

-- name: CloseOpenFollowups :many
-- Every open follow-up of the episode ends without an answer: opted out (question 4), or closed
-- because the episode was cancelled or archived, or the account closed (question 6). It returns
-- each one's time point, because the General notes line calls a questionnaire asked before the
-- operation a questionnaire, not a "PROMs follow-up" (S61 test report 1, F4).
UPDATE episode_forms SET status = sqlc.arg(status), closed_reason = sqlc.arg(reason)
WHERE episode_id = sqlc.arg(episode_id) AND kind = 'proms' AND proms_at <> 'baseline' AND status = 'open'
RETURNING proms_at::text AS proms_at, coalesce(proms_days, 0)::int AS proms_days;

-- name: CloseFollowupForm :execrows
-- One follow-up ends without an answer: its window closed while the hospital couldn't ask for it
-- (PRM-08). No row: it was answered or ended meanwhile.
UPDATE episode_forms SET status = 'closed', closed_reason = sqlc.arg(reason)
WHERE id = sqlc.arg(id) AND kind = 'proms' AND proms_at <> 'baseline' AND status = 'open';

-- name: ReopenFollowups :many
-- Staff turn the follow-ups back on at the patient's request (question 4): the ones opted out
-- whose window hasn't closed are open again, keeping what was already sent, so no message repeats.
-- It returns each one's time point, for the General notes line's wording (S61 test report 1, F4).
UPDATE episode_forms SET status = 'open', closed_reason = NULL
WHERE episode_id = sqlc.arg(episode_id) AND kind = 'proms' AND proms_at <> 'baseline'
  AND status = 'opted_out' AND closes_at > sqlc.arg(now)::timestamptz
RETURNING proms_at::text AS proms_at, coalesce(proms_days, 0)::int AS proms_days;

-- name: OptOutEpisodeProms :execrows
-- The patient stops this episode's follow-ups (by NULL), or staff do for them with a reason.
-- No row: they were already stopped.
UPDATE episodes SET proms_opted_out_at = sqlc.arg(now)::timestamptz, proms_opted_out_by = sqlc.narg(user_id),
       proms_opted_out_reason = sqlc.arg(reason)
WHERE id = sqlc.arg(id) AND proms_opted_out_at IS NULL;

-- name: ResumeEpisodeProms :execrows
-- Staff turn them back on. No row: they weren't stopped.
UPDATE episodes SET proms_opted_out_at = NULL, proms_opted_out_by = NULL, proms_opted_out_reason = ''
WHERE id = sqlc.arg(id) AND proms_opted_out_at IS NOT NULL;

-- PROMs results (session S59; PRM-05): the change from baseline.

-- name: PromsBaselineResult :one
-- The episode's baseline result for one instrument, as the evaluate service worked it out
-- (form_outputs, latest first). No row: the patient never completed a baseline for it, so there is
-- nothing to compare a follow-up with (S59 question 3).
SELECT o.result
FROM episode_forms f
JOIN LATERAL (SELECT x.result FROM form_outputs x WHERE x.episode_form_id = f.id ORDER BY x.id DESC LIMIT 1) o ON true
WHERE f.episode_id = sqlc.arg(episode_id) AND f.kind = 'proms' AND f.proms_at = 'baseline'
  AND f.proms = sqlc.arg(proms) AND f.status = 'submitted'
LIMIT 1;

-- name: PromsReportForms :many
-- The PROMs report (session S59; PRM-06, answers 4): one row per follow-up form of the trust's
-- episodes on one procedure, discharged in a date range, with its own result and the episode's
-- baseline result for the same instrument. Go groups them per hospital and time point and works out
-- the counts and averages, so the measure (which number is compared, and how it's rounded) stays in
-- one place (internal/proms) instead of being written again in SQL.
--
-- Only follow-ups: what is asked after discharge or after the operation (S62: a pathway asks some
-- before it too, S60). The baseline is a comparison, not a time point of its own. An episode of the
-- trust is always at one of its hospitals, so the grouping is by hospital.
SELECT e.id AS episode_id, e.hospital_id, h.name AS hospital_name,
       f.proms::text AS proms, f.proms_at::text AS proms_at, coalesce(f.proms_days, 0)::int AS days, qn.name,
       f.status, (f.opened_at IS NOT NULL)::boolean AS asked,
       o.result, b.result AS baseline_result
FROM episodes e
JOIN hospitals h ON h.id = e.hospital_id
JOIN episode_forms f ON f.episode_id = e.id AND f.kind = 'proms'
     AND (f.proms_at = 'discharge' OR (f.proms_at = 'operation' AND f.proms_days > 0))
JOIN questionnaire_versions v ON v.id = f.version_id
JOIN questionnaires qn ON qn.id = v.questionnaire_id
LEFT JOIN LATERAL (SELECT x.result FROM form_outputs x WHERE x.episode_form_id = f.id ORDER BY x.id DESC LIMIT 1) o ON true
LEFT JOIN LATERAL (
    SELECT y.result
    FROM episode_forms bf
    JOIN LATERAL (SELECT z.result FROM form_outputs z WHERE z.episode_form_id = bf.id ORDER BY z.id DESC LIMIT 1) y ON true
    WHERE bf.episode_id = e.id AND bf.kind = 'proms' AND bf.proms_at = 'baseline'
      AND bf.proms = f.proms AND bf.status = 'submitted'
    LIMIT 1) b ON true
WHERE e.org_id = sqlc.arg(org_id) AND e.procedure_id = sqlc.arg(procedure_id)
  AND e.discharged_at >= sqlc.arg(from_day)::date AND e.discharged_at <= sqlc.arg(to_day)::date
ORDER BY lower(h.name), h.id, f.proms_at, days, f.proms, e.id;
