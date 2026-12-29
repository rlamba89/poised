-- Patient records belong to the trust (org_id); an episode is at one of its hospitals. Every
-- episode lookup is scoped to the hospital, or to the hospitals the caller can see.

-- name: ListPublishedVersions :many
-- The HQs an episode can be given: each questionnaire's published version (never a check-in, S56).
SELECT v.id AS version_id, v.version_no, q.name, q.id AS questionnaire_id
FROM questionnaire_versions v
JOIN questionnaires q ON q.id = v.questionnaire_id
WHERE q.org_id = sqlc.arg(org_id)::uuid AND (q.hospital_id IS NULL OR q.hospital_id = sqlc.arg(hospital_id)::uuid)
  AND v.status = 'published' AND NOT q.checkin
ORDER BY q.name;

-- name: CreateEpisode :one
-- The episode and its HQ form on the version, in one statement (S18). Creates nothing (no row)
-- unless the patient is the trust's and the version is published and one this hospital uses.
WITH e AS (
    INSERT INTO episodes (org_id, hospital_id, patient_id, procedure_id, planned_date, poa_date, anaesthetic, consultant,
                          hospital_number, created_by)
    SELECT sqlc.arg(org_id), sqlc.arg(hospital_id), p.id, sqlc.arg(procedure_id), sqlc.arg(planned_date), sqlc.arg(poa_date),
           sqlc.arg(anaesthetic), sqlc.arg(consultant), sqlc.arg(hospital_number), sqlc.arg(created_by)
    FROM patients p, questionnaire_versions v
    JOIN questionnaires q ON q.id = v.questionnaire_id
    WHERE p.id = sqlc.arg(patient_id) AND p.org_id = sqlc.arg(org_id)
      AND v.id = sqlc.arg(version_id) AND v.status = 'published'
      AND q.org_id = sqlc.arg(org_id)::uuid AND (q.hospital_id IS NULL OR q.hospital_id = sqlc.arg(hospital_id)::uuid)
      AND NOT q.checkin -- a check-in is never an episode's HQ (S56)
    RETURNING id
), hq AS (
    INSERT INTO episode_forms (episode_id, version_id, kind)
    SELECT e.id, sqlc.arg(version_id), 'hq' FROM e
)
SELECT id FROM e;

-- name: ListEpisodes :many
-- One trust's episodes: at every hospital when all_hospitals (a trust-wide member's "All
-- hospitals", STF-03), else only at the hospitals listed. Optionally of one status, and of one
-- worklist (S21, EPI-02: in_worklist, migration 00022), whose "procedure within N days" counts
-- from today at each episode's hospital (its time zone, else default_zone) and uses the hospital's
-- worklists.soonDays setting (its own, else its trust's, else soon_days, the platform default).
-- open_tasks: how many of its tasks are still open (TSK-01); flags: the rules' standing flags (S43).
-- Archived episodes (S22, EPI-04) are left out unless include_archived, or the status asked for
-- is archived; no worklist has them (in_worklist).
SELECT e.id, e.hospital_id, h.name AS hospital_name, e.status, coalesce(pr.name, '')::text AS procedure,
       e.planned_date, e.poa_date, e.created_at,
       e.patient_id, p.first_name, p.last_name, e.hospital_number,
       q.name AS questionnaire_name, v.version_no,
       (SELECT count(*) FROM tasks t WHERE t.episode_id = e.id AND t.done_at IS NULL)::int AS open_tasks,
       -- each name once, though two rules may add the same one (verification 1, finding 4)
       ARRAY(SELECT fl.name FROM episode_flags fl WHERE fl.episode_id = e.id AND fl.cleared_at IS NULL
             AND fl.pathway_step IS NULL
             GROUP BY fl.name ORDER BY min(fl.created_at), fl.name)::text[] AS flags,
       -- S61 answers 4: a pathway step's flag is amber, not red — a questionnaire nobody answered
       -- isn't the clinical risk a rule's flag is.
       ARRAY(SELECT fl.name FROM episode_flags fl WHERE fl.episode_id = e.id AND fl.cleared_at IS NULL
             AND fl.pathway_step IS NOT NULL
             GROUP BY fl.name ORDER BY min(fl.created_at), fl.name)::text[] AS amber_flags
FROM episodes e
JOIN hospitals h ON h.id = e.hospital_id
JOIN orgs o ON o.id = e.org_id
JOIN patients p ON p.id = e.patient_id
LEFT JOIN procedures pr ON pr.id = e.procedure_id
JOIN episode_forms f ON f.episode_id = e.id AND f.kind = 'hq'
JOIN questionnaire_versions v ON v.id = f.version_id
JOIN questionnaires q ON q.id = v.questionnaire_id
WHERE e.org_id = sqlc.arg(org_id) AND h.status = 'active' -- a suspended hospital's are kept, not shown (ORG-03)
  AND (sqlc.arg(all_hospitals)::boolean OR e.hospital_id = ANY (sqlc.arg(hospital_ids)::uuid[]))
  AND (sqlc.arg(status)::text = '' OR e.status = sqlc.arg(status))
  AND (e.status <> 'archived' OR sqlc.arg(include_archived)::boolean OR sqlc.arg(status)::text = 'archived')
  AND (sqlc.arg(worklist)::text = '' OR in_worklist(sqlc.arg(worklist)::text, e.id, e.status, e.not_responding_at, e.planned_date,
      (sqlc.arg(now)::timestamptz AT TIME ZONE coalesce(h.timezone, sqlc.arg(default_zone)::text))::date,
      coalesce((h.settings->>'worklists.soonDays')::int, (o.settings->>'worklists.soonDays')::int, sqlc.arg(soon_days)::int)))
ORDER BY e.created_at DESC;

-- name: CountWorklists :many
-- How many episodes each worklist has (S21): the episodes ListEpisodes would list for it, with the
-- same scope and the same arguments. A worklist with none has no row.
SELECT w.key::text AS worklist, count(*)::int AS episodes
FROM episodes e
JOIN hospitals h ON h.id = e.hospital_id
JOIN orgs o ON o.id = e.org_id
CROSS JOIN unnest(sqlc.arg(worklists)::text[]) AS w(key)
WHERE e.org_id = sqlc.arg(org_id) AND h.status = 'active'
  AND (sqlc.arg(all_hospitals)::boolean OR e.hospital_id = ANY (sqlc.arg(hospital_ids)::uuid[]))
  AND in_worklist(w.key, e.id, e.status, e.not_responding_at, e.planned_date,
      (sqlc.arg(now)::timestamptz AT TIME ZONE coalesce(h.timezone, sqlc.arg(default_zone)::text))::date,
      coalesce((h.settings->>'worklists.soonDays')::int, (o.settings->>'worklists.soonDays')::int, sqlc.arg(soon_days)::int))
GROUP BY w.key;

-- name: GetEpisode :one
-- With its HQ form (S18): the version, the patient's submit and who sent it keep their names
-- from before forms, so the episode's JSON is unchanged; hq_form_id holds the answers.
SELECT e.id, e.status, e.procedure_id, coalesce(pr.name, '')::text AS procedure, e.planned_date, e.poa_date,
       e.anaesthetic, e.consultant, e.nurse_asa,
       ag.grade AS anaesthetist_asa,
       f.submitted_at AS patient_submitted_at, e.review_completed_at, e.created_at, f.version_id, e.hospital_number,
       e.invited_at, e.reminders_sent, e.not_responding_at, -- the follow-up (S16)
       e.revision, e.admitted_at, e.discharged_at, e.cancel_reason, -- S20
       e.archived_from, -- S22: the status un-archive goes back to
       reviewer.name AS review_completed_by_name, submitter.name AS patient_submitted_by_name,
       p.id AS patient_id, p.first_name, p.last_name, p.date_of_birth, p.sex, p.national_id, p.national_id_type,
       p.mobile, p.email,
       q.name AS questionnaire_name, v.version_no, f.id AS hq_form_id,
       v.logic AS version_logic, -- S66: the clinical logic the version was published with
       -- S42: the auto-triage while it stands, and who checked it
       e.triage_rule, e.triage_summary, e.triaged_at, e.triage_message_pending, e.triage_checked_at, checker.name AS triage_checked_by_name,
       -- S43: the rule requiring the anaesthetist's ASA grade, and the statuses the rules suggest
       e.anaesthetist_asa_required_by, e.rule_suggestions,
       -- S44a: the hospital's time zone (NULL: the deployment's), for the age on the day of sending
       h.timezone AS hospital_time_zone,
       -- S58: the "PROMs follow-up" mark while one is open (question 1), and the opt-out (PRM-04)
       EXISTS (SELECT 1 FROM episode_forms pf WHERE pf.episode_id = e.id AND pf.kind = 'proms'
               AND pf.proms_at = 'discharge' AND pf.status = 'open')::boolean AS proms_follow_up,
       e.proms_opted_out_at
FROM episodes e
JOIN hospitals h ON h.id = e.hospital_id
JOIN patients p ON p.id = e.patient_id
JOIN episode_forms f ON f.episode_id = e.id AND f.kind = 'hq'
JOIN questionnaire_versions v ON v.id = f.version_id
JOIN questionnaires q ON q.id = v.questionnaire_id
LEFT JOIN procedures pr ON pr.id = e.procedure_id
LEFT JOIN users reviewer ON reviewer.id = e.review_completed_by
LEFT JOIN users submitter ON submitter.id = f.submitted_by
LEFT JOIN users checker ON checker.id = e.triage_checked_by
LEFT JOIN anaesthetist_asa_grades ag ON ag.id = ( -- S44b: the anaesthetist's ASA grade that counts: the latest not entered in error
    SELECT g.id FROM anaesthetist_asa_grades g WHERE g.episode_id = e.id AND g.error_at IS NULL
    ORDER BY g.given_at DESC, g.id DESC LIMIT 1)
WHERE e.id = $1 AND e.hospital_id = $2;

-- name: UpdateEpisode :execrows
-- The details staff edit (the status has its own routes, S20). Changes nothing if the episode's
-- revision is no longer the one the caller's page loaded: someone, or the workflow, changed it
-- since.
UPDATE episodes
SET procedure_id = sqlc.arg(procedure_id), planned_date = sqlc.arg(planned_date),
    poa_date = sqlc.arg(poa_date), anaesthetic = sqlc.arg(anaesthetic),
    consultant = sqlc.arg(consultant), nurse_asa = sqlc.arg(nurse_asa),
    revision = revision + 1
WHERE id = sqlc.arg(id) AND revision = sqlc.arg(revision);

-- name: LockEpisodeStatus :one
-- Taken before a status change (S20), so two changes at once are applied one after the other,
-- each checking the revision and the table against the status as it is.
-- The hospital's time zone is for the dates' "not in the future". archived_from is un-archive's
-- target (S22); the cancel reason is kept when a cancelled episode is archived. S43: a rule's
-- requirement of the anaesthetist's ASA grade before Ready for admission. S44b: the grade that counts
-- is read after the lock, by CountingAnaesthetistGrade (a statement of its own sees the grades as
-- they are once the lock is held; the grade routes hold this lock while they add or mark one).
SELECT e.status, e.revision, e.admitted_at, e.discharged_at, e.cancel_reason, e.archived_from, h.timezone,
       e.anaesthetist_asa_required_by
FROM episodes e JOIN hospitals h ON h.id = e.hospital_id
WHERE e.id = $1 FOR UPDATE OF e;

-- name: SetEpisodeStatus :exec
-- A status change, with what goes with it: the dates, the cancel reason, and for a re-open
-- (EPI-07) the review stamp cleared, which unlocks the clinician's answers (they're saved only
-- while the episode is Ready for review). The caller holds LockEpisodeStatus.
-- archived_from: the status it's archived from when archiving (S22), else NULL.
-- A re-open also ends an auto-triage (S42): a person reviews the HQ now, so it leaves the
-- Auto-triaged worklist and its stamp goes. A change that sends its own message (end_wait), and a
-- re-open, end a message still waiting for Checked (S44a, S42 verification), so Checked never sends
-- a second. Any other change keeps it held (S44c, Rahul 28 Oct): an Undo or an un-archive back to the
-- auto-triaged status, not yet Checked, leaves Checked to send it (triageChecked sends it only while
-- the episode is at that status). The status history and the General notes keep what happened.
UPDATE episodes
SET status = sqlc.arg(status), admitted_at = sqlc.arg(admitted_at), discharged_at = sqlc.arg(discharged_at),
    cancel_reason = sqlc.narg(cancel_reason), archived_from = sqlc.narg(archived_from),
    review_completed_by = CASE WHEN sqlc.arg(reopen)::boolean THEN NULL ELSE review_completed_by END,
    review_completed_at = CASE WHEN sqlc.arg(reopen)::boolean THEN NULL ELSE review_completed_at END,
    triage_rule = CASE WHEN sqlc.arg(reopen)::boolean THEN NULL ELSE triage_rule END,
    triage_summary = CASE WHEN sqlc.arg(reopen)::boolean THEN NULL ELSE triage_summary END,
    triaged_at = CASE WHEN sqlc.arg(reopen)::boolean THEN NULL ELSE triaged_at END,
    triage_message_pending = triage_message_pending AND NOT (sqlc.arg(reopen)::boolean OR sqlc.arg(end_wait)::boolean),
    triage_checked_by = CASE WHEN sqlc.arg(reopen)::boolean THEN NULL ELSE triage_checked_by END,
    triage_checked_at = CASE WHEN sqlc.arg(reopen)::boolean THEN NULL ELSE triage_checked_at END,
    -- S64: the day the retention clock starts. Set exactly while archived, so un-archiving clears
    -- it and the trust's years run again from the next archive (episodes_archived_at_check).
    archived_at = CASE WHEN sqlc.arg(status)::text = 'archived' THEN now() END,
    revision = revision + 1
WHERE id = sqlc.arg(id);

-- name: AutoTriageEpisode :execrows
-- The HQ's rules move the episode on (S42), in the send's transaction, right after SubmitPatientHQ
-- moved it to Ready for review: to the rule's target, stamped with the rule and its words.
-- message_pending: the patient's status message waits for Checked (the HQ's setting).
UPDATE episodes
SET status = sqlc.arg(status), triage_rule = sqlc.arg(rule), triage_summary = sqlc.arg(summary), triaged_at = now(),
    triage_message_pending = sqlc.arg(message_pending), triage_checked_by = NULL, triage_checked_at = NULL,
    revision = revision + 1
WHERE id = sqlc.arg(id) AND status = 'ready_for_review';

-- name: LockEpisodeTriage :one
-- Taken before Checked (S42), as LockEpisodeStatus before a status change.
SELECT status, revision, triaged_at, triage_checked_at, triage_message_pending
FROM episodes WHERE id = $1 FOR UPDATE;

-- name: CheckEpisodeTriage :exec
-- A clinician clicked Checked (S42 answers 1): who and when; it leaves the Auto-triaged worklist.
UPDATE episodes
SET triage_checked_by = sqlc.arg(user_id), triage_checked_at = now(), triage_message_pending = false, revision = revision + 1
WHERE id = sqlc.arg(id);

-- name: AddStatusEvent :exec
-- One status change in the history (EPI-03). rule names an automatic change's rule (the daily
-- auto-archive, S22), with no user. at: when, for a job run as of its own time (S22 test report 1,
-- F-2); NULL is now.
INSERT INTO episode_status_events (episode_id, move, from_status, to_status, reason, user_id, rule, created_at)
VALUES (sqlc.arg(episode_id), sqlc.arg(move), sqlc.narg(from_status), sqlc.arg(to_status), sqlc.arg(reason), sqlc.narg(user_id),
        sqlc.narg(rule), coalesce(sqlc.narg(at)::timestamptz, now()));

-- name: LatestUndoable :one
-- The newest change that isn't an undo and hasn't been undone: what an undo would step back
-- (episode.UndoTarget decides whether it can). No row: none.
SELECT id, move, coalesce(from_status, '')::text AS from_status, to_status
FROM episode_status_events
WHERE episode_id = $1 AND move <> 'undo' AND undone_at IS NULL
ORDER BY seq DESC LIMIT 1;

-- name: MarkUndone :exec
UPDATE episode_status_events SET undone_at = now() WHERE id = $1;

-- name: ListStatusEvents :many
-- The status history, oldest first. user_name is NULL for the patient's submit and automatic changes.
SELECT ev.id, ev.move, ev.from_status, ev.to_status, ev.reason, ev.rule, ev.undone_at, ev.created_at, u.name AS user_name
FROM episode_status_events ev
LEFT JOIN users u ON u.id = ev.user_id
WHERE ev.episode_id = $1
ORDER BY ev.seq;

-- name: RevokeEpisodeInvites :exec
-- Cancelling (S20 answers 5): the episode's invite links stop working, and with them the patient
-- sessions opened from them (TouchPatientSession checks the link).
UPDATE login_links SET revoked_at = now()
WHERE episode_id = $1 AND kind = 'invite' AND revoked_at IS NULL;

-- name: FinishEpisodeJobs :exec
-- Cancelling or archiving (S22): the episode's follow-up (reminders, "not responding") stops.
UPDATE jobs SET done_at = now() WHERE episode_id = $1 AND done_at IS NULL;

-- name: AddEpisodeEvent :exec
INSERT INTO episode_events (episode_id, kind, text, user_id) VALUES ($1, $2, $3, $4);

-- name: AddAutomaticEpisodeEvent :exec
-- An entry written by the jobs (S16): a reminder, "not responding", an auto-archive (S22); or by
-- an undelivered report (S17). at is the run's time (S22 test report 1, F-2): a job run "as of" a
-- later time writes as of then.
INSERT INTO episode_events (episode_id, kind, text, automatic, created_at)
VALUES (sqlc.arg(episode_id), 'event', sqlc.arg(text), true, sqlc.arg(at)::timestamptz);

-- name: AddAutomaticEpisodeEventNow :exec
-- An automatic entry written by a request, at the transaction's time, so it sits after the status
-- event the same request wrote (S41: "The automatic checks didn't run…"; test report 1, F-1).
INSERT INTO episode_events (episode_id, kind, text, automatic) VALUES (sqlc.arg(episode_id), 'event', sqlc.arg(text), true);

-- name: ListEpisodeEvents :many
-- user_name is NULL for the patient's entries and the automatic ones.
SELECT ev.id, ev.kind, ev.text, ev.created_at, u.name AS user_name, ev.automatic
FROM episode_events ev
LEFT JOIN users u ON u.id = ev.user_id
WHERE ev.episode_id = $1
ORDER BY ev.created_at, ev.seq; -- seq: notes written at the same time, in the order written (S22)

-- name: GetEpisodeForm :one
-- An episode's HQ form as the patient fills it in: for the patient's session (the handler checks
-- the episode is theirs) or staff completing it on their behalf (it checks the hospital).
-- S57: with form_id, one of its PROMs forms instead (kind 'proms', proms naming the instrument),
-- filled in through the same routes; the episode's HQ comes with it (hq_…), as a baseline is
-- pre-filled from it (PRM-02).
SELECT e.id, e.status, e.archived_from, -- S29: archived from Cancelled still says cancelled
       f.submitted_at AS patient_submitted_at, f.version_id, f.id AS form_id, f.prefilled_at,
       f.kind, f.proms, f.proms_at, f.proms_days, e.proms_with_hq,
       -- S58: a follow-up opens only on its due day, and ends Missed, Opted out or Closed.
       f.status AS form_status, f.opened_at AS form_opened_at, f.closes_at AS form_closes_at,
       f.closed_reason, e.proms_opted_out_at,
       hq.id AS hq_form_id, hq.version_id AS hq_version_id, hq.submitted_at AS hq_submitted_at, hqq.name AS hq_name,
       e.org_id, e.hospital_id, e.patient_id, p.account_id, -- for the checks and the audit log, never sent to the patient
       e.procedure_id, v.rules AS version_rules, -- for the evaluate service on send (S41)
       v.logic AS version_logic, -- S66: the clinical logic the version was published with
       p.first_name, p.last_name, p.date_of_birth, p.sex,
       q.name AS questionnaire_name, h.name AS hospital_name, h.timezone,
       (o.status = 'active' AND h.status = 'active')::boolean AS open -- false while suspended (ORG-03)
FROM episodes e
JOIN orgs o ON o.id = e.org_id
JOIN hospitals h ON h.id = e.hospital_id
JOIN patients p ON p.id = e.patient_id
JOIN episode_forms hq ON hq.episode_id = e.id AND hq.kind = 'hq'
JOIN questionnaire_versions hqv ON hqv.id = hq.version_id
JOIN questionnaires hqq ON hqq.id = hqv.questionnaire_id
JOIN episode_forms f ON f.episode_id = e.id
    AND CASE WHEN sqlc.narg(form_id)::uuid IS NULL THEN f.kind = 'hq' ELSE f.id = sqlc.narg(form_id)::uuid AND f.kind = 'proms' END
JOIN questionnaire_versions v ON v.id = f.version_id
JOIN questionnaires q ON q.id = v.questionnaire_id
WHERE e.id = sqlc.arg(id);

-- name: ListVersionChapters :many
SELECT id, name, description, icon, audience, content
FROM chapters WHERE version_id = $1
ORDER BY position, name;

-- name: GetVersionChapter :one
SELECT id, audience, content FROM chapters WHERE id = $1 AND version_id = $2;

-- name: ListEpisodeAnswers :many
-- One form's answers, both actors', with where the patient's pre-filled answers came from (S25),
-- and who pressed the pre-fill card's button when staff did it for the patient (S26).
SELECT a.chapter_id, a.actor, a.data, a.updated_at, a.validated_at, a.revision, u.name AS updated_by_name,
       a.prefill, a.prefill_choice, a.prefill_choice_at, a.started, cu.name AS prefill_choice_by_name
FROM episode_answers a
LEFT JOIN users u ON u.id = a.updated_by
LEFT JOIN users cu ON cu.id = a.prefill_choice_by
WHERE a.episode_form_id = $1;

-- name: ListPrefillSources :many
-- Pre-fill's earlier answers (S25): every submitted HQ form of the patient's in ONE trust, newest
-- submit first, with each of its version's Question Sets and the answers to use from it: the
-- clinician's validated copy, and the patient's. The patient's are the records joined to their
-- account (any episode status: answers never expire, A-9), or with no account the record only.
-- org_id is the form's own trust, or (S26) another trust (ListPrefillTrusts): one trust at a time,
-- never more. The questionnaire's and hospital's names
-- go into the pre-fill map, so the clinician's marker never reads the other trust's records.
SELECT f.id AS form_id, f.submitted_at, e.id AS episode_id, e.patient_id, e.hospital_id, q.name AS questionnaire_name,
       h.name AS hospital_name, c.id AS chapter_id, c.audience, c.content,
       pa.data AS patient_data, ca.data AS clinician_data
FROM episode_forms f
JOIN episodes e ON e.id = f.episode_id
JOIN patients p ON p.id = e.patient_id
JOIN hospitals h ON h.id = e.hospital_id
JOIN questionnaire_versions v ON v.id = f.version_id
JOIN questionnaires q ON q.id = v.questionnaire_id
JOIN chapters c ON c.version_id = f.version_id
LEFT JOIN episode_answers pa ON pa.episode_form_id = f.id AND pa.chapter_id = c.id AND pa.actor = 'patient'
LEFT JOIN episode_answers ca ON ca.episode_form_id = f.id AND ca.chapter_id = c.id AND ca.actor = 'clinician'
    AND ca.validated_at IS NOT NULL
WHERE e.org_id = sqlc.arg(org_id) AND p.org_id = sqlc.arg(org_id) AND f.kind = 'hq' AND f.status = 'submitted'
  AND f.id <> sqlc.arg(form_id)
  AND (e.patient_id = sqlc.arg(patient_id) OR p.account_id = sqlc.narg(account_id))
ORDER BY f.submitted_at DESC, f.id, c.position, c.name;

-- name: LockFormPrefill :one
-- The form, locked while its first open pre-fills it (S28 answers 3: once per form), so a second
-- open at the same moment waits and then finds it done. NO KEY UPDATE: saves of other sets
-- (their answer rows' foreign key) don't wait.
SELECT (prefilled_at IS NOT NULL)::boolean AS done FROM episode_forms WHERE id = $1 FOR NO KEY UPDATE;

-- name: MarkFormPrefilled :exec
UPDATE episode_forms SET prefilled_at = now() WHERE id = $1 AND prefilled_at IS NULL;

-- name: PrefillPatientAnswers :execrows
-- Stores one Question Set's pre-filled answers as the patient's (S25), only while the form is open
-- and only if the patient (or staff for them) has no answers there yet: nothing typed is ever
-- overwritten, and it runs once per set. No row: answers were saved there first. Revision 1, so a
-- tab that loaded the set before it was pre-filled (it sends 0) gets the stale 409 (S26).
INSERT INTO episode_answers (episode_form_id, chapter_id, actor, data, prefill, revision)
SELECT f.id, sqlc.arg(chapter_id), 'patient', sqlc.arg(data), sqlc.arg(prefill), 1
FROM episode_forms f WHERE f.id = sqlc.arg(form_id) AND f.status = 'open'
ON CONFLICT (episode_form_id, chapter_id, actor) DO NOTHING;

-- name: RecordPrefillChoice :execrows
-- The opening card's button for one pre-filled Question Set (PRE-02, S25 answers 5): the first one
-- pressed is kept. by: staff on the patient's behalf, NULL for the patient. No row: the form was
-- sent, the set wasn't pre-filled, or a button was already recorded. shown: the answers the card
-- showed, for a PROMs form (filled again from its HQ until a button is pressed); no row if they
-- aren't the stored ones (S57 test report 4, F1). NULL on the HQ, which is filled once.
UPDATE episode_answers a SET prefill_choice = sqlc.arg(choice)::text, prefill_choice_at = now(), prefill_choice_by = sqlc.narg(by)
FROM episode_forms f
WHERE a.episode_form_id = sqlc.arg(form_id) AND a.chapter_id = sqlc.arg(chapter_id) AND a.actor = 'patient'
  AND f.id = a.episode_form_id AND f.status = 'open'
  AND a.prefill IS NOT NULL AND a.prefill <> '{}'::jsonb AND a.prefill_choice IS NULL
  AND (sqlc.narg(shown)::jsonb IS NULL OR a.data = sqlc.narg(shown)::jsonb);

-- name: PatientSetAnswers :one
-- S52: the patient's saved answers for one Question Set, locked until the save commits (no row: none
-- yet), so a save can tell which files its answers no longer name.
SELECT data FROM episode_answers
WHERE episode_form_id = sqlc.arg(form_id) AND chapter_id = sqlc.arg(chapter_id) AND actor = 'patient'
FOR UPDATE;

-- name: SavePatientAnswers :one
-- entered_by is the staff member completing the HQ on the patient's behalf (PAT-09), NULL for the
-- patient. Once staff have entered a set's answers it stays marked with the last of them, even if
-- the patient saves it again, so the answers never look all the patient's own.
-- Returns the new revision, or no row if nothing was saved:
--   - once the form has been submitted, the patient's answers are frozen;
--   - `revision` must be the row's current one, or 0 if there's no row yet (see SaveClinicianAnswers).
INSERT INTO episode_answers (episode_form_id, chapter_id, actor, data, updated_by, revision)
SELECT f.id, sqlc.arg(chapter_id), 'patient', sqlc.arg(data), sqlc.arg(entered_by), 1
FROM episode_forms f WHERE f.id = sqlc.arg(form_id) AND f.status = 'open'
  AND sqlc.arg(revision)::int = coalesce((SELECT a.revision FROM episode_answers a
      WHERE a.episode_form_id = f.id AND a.chapter_id = sqlc.arg(chapter_id) AND a.actor = 'patient'), 0)
ON CONFLICT (episode_form_id, chapter_id, actor) DO UPDATE
SET data = EXCLUDED.data, updated_at = now(), revision = episode_answers.revision + 1,
    updated_by = coalesce(EXCLUDED.updated_by, episode_answers.updated_by),
    -- S44c (answer 8): the form's own save that only removes answers (`cleared`, and the new
    -- answers are contained in the old) is counted, so Start fresh still sees the set unchanged.
    cleared_saves = episode_answers.cleared_saves
        + CASE WHEN sqlc.arg(cleared)::boolean AND EXCLUDED.data <@ episode_answers.data THEN 1 ELSE 0 END
WHERE episode_answers.revision = sqlc.arg(revision)
RETURNING revision;

-- name: ListPrefillTrusts :many
-- The other trusts whose answers pre-fill this person's HQ at trust org_id (S26; S27: always,
-- with no setting and no question): each active trust, other than org_id, where one of the
-- account's records has a sent HQ, newest first. Only the person's own records, and no answers:
-- those are read one trust at a time (ListPrefillSources, with that trust's org_id).
SELECT e.org_id
FROM episode_forms f
JOIN episodes e ON e.id = f.episode_id
JOIN patients p ON p.id = e.patient_id
JOIN orgs o ON o.id = e.org_id
WHERE p.account_id = sqlc.arg(account_id) AND p.org_id = e.org_id AND e.org_id <> sqlc.arg(org_id) AND o.status = 'active'
  AND f.kind = 'hq' AND f.status = 'submitted'
GROUP BY e.org_id
ORDER BY max(f.submitted_at) DESC;

-- name: StartFreshPrefill :execrows
-- The opening card's Start fresh (S27 answers 1–2) for one Question Set holding another trust's
-- answers: its pre-filled answers are cleared, so it opens empty, and the button is recorded like
-- the other two (by: staff on the patient's behalf, NULL for the patient). The prefill map stays:
-- it's what was copied, for the clinician. Only while the form is open, no button has been
-- pressed, and the set is as Go filled it (revision 1: nothing changed since, apart from the form's
-- own clearing saves, cleared_saves, S44c answer 8). The revision moves
-- on, so a tab still showing the answers can't save them back. No row: refused (the caller says why).
UPDATE episode_answers a SET data = '{}'::jsonb, revision = a.revision + 1, updated_at = now(),
    prefill_choice = 'start_fresh', prefill_choice_at = now(), prefill_choice_by = sqlc.narg(by)
FROM episode_forms f
WHERE a.episode_form_id = sqlc.arg(form_id) AND a.chapter_id = sqlc.arg(chapter_id) AND a.actor = 'patient'
  AND f.id = a.episode_form_id AND f.status = 'open'
  AND a.prefill_choice IS NULL AND a.revision = 1 + a.cleared_saves
  AND jsonb_path_exists(a.prefill, '$.* ? (@.otherTrust == true)');

-- name: KeepSentAnswers :exec
-- On send (S44a, Rahul 27 Oct): the patient's frozen answers to one Question Set become only what
-- their form showed. Go passes the saved answers less those the evaluate service says a condition
-- hid; where each dropped answer came from (prefill) goes with it ('{}' stays '{}', so `started`
-- doesn't change). The revision stays: a sent form's answers can't be saved again. A set left with
-- no answers names no one who entered them (S44a test report 1, F1: staff filled it in for the
-- patient, but none of it was sent).
UPDATE episode_answers a SET data = sqlc.arg(data),
    updated_by = CASE WHEN sqlc.arg(data)::jsonb = '{}'::jsonb THEN NULL ELSE a.updated_by END,
    prefill = CASE WHEN a.prefill IS NULL THEN NULL
        ELSE coalesce((SELECT jsonb_object_agg(p.key, p.value) FROM jsonb_each(a.prefill) p WHERE sqlc.arg(data)::jsonb ? p.key), '{}'::jsonb) END
WHERE a.episode_form_id = sqlc.arg(form_id) AND a.chapter_id = sqlc.arg(chapter_id) AND a.actor = 'patient';

-- name: SubmitPatientHQ :execrows
-- Submits the HQ form, freezing the patient's answers, and moves its episode to Ready for review.
-- submitted_by: the staff member who sent it on the patient's behalf (PAT-09), NULL for the patient.
-- No row: the form was already submitted.
-- Only while the episode is HQ not complete (S20: the transition table; not once cancelled).
WITH submitted AS (
    UPDATE episode_forms hq SET status = 'submitted', submitted_at = now(), submitted_by = sqlc.arg(submitted_by)
    WHERE hq.id = sqlc.arg(form_id) AND hq.kind = 'hq' AND hq.status = 'open'
      AND EXISTS (SELECT 1 FROM episodes x WHERE x.id = hq.episode_id AND x.status = 'hq_not_complete')
    RETURNING hq.episode_id
)
UPDATE episodes e SET status = 'ready_for_review', revision = e.revision + 1 FROM submitted WHERE e.id = submitted.episode_id;

-- name: SaveClinicianAnswers :one
-- The clinician's copy of a Question Set's answers, which is final. `validated` stamps it
-- ("Validated by … on …"); a later save without it clears the stamp. Returns the new revision, or
-- no row if nothing was saved:
--   - unless the episode is Ready for review: before that the patient is still filling in, after
--     it the review is complete;
--   - unless `revision` is the one the caller started from: the row's current revision, or 0 if
--     there's no row yet. The SELECT checks it against the rows as they were when the statement
--     started; ON CONFLICT … WHERE checks it again against the row as it is now, so of two saves
--     sent at once from the same revision, only the first is applied.
-- It takes the episode's row (S44a, S44 verification), so a save waits for a Complete review in
-- progress (which holds it FOR UPDATE) and is then refused, and a Complete review waits for a save
-- in progress and then sees its stamp. NO KEY UPDATE, not SHARE: the touch trigger updates the
-- episode's row in the same statement, and two saves each holding SHARE would deadlock there.
INSERT INTO episode_answers (episode_form_id, chapter_id, actor, data, updated_by, validated_at, revision)
SELECT f.id, sqlc.arg(chapter_id), 'clinician', sqlc.arg(data), sqlc.arg(updated_by),
       CASE WHEN sqlc.arg(validated)::boolean THEN now() END, 1
FROM episode_forms f JOIN episodes e ON e.id = f.episode_id
WHERE f.id = sqlc.arg(form_id) AND e.status = 'ready_for_review'
  AND sqlc.arg(revision)::int = coalesce((SELECT a.revision FROM episode_answers a
      WHERE a.episode_form_id = f.id AND a.chapter_id = sqlc.arg(chapter_id) AND a.actor = 'clinician'), 0)
FOR NO KEY UPDATE OF e
ON CONFLICT (episode_form_id, chapter_id, actor) DO UPDATE
SET data = EXCLUDED.data, updated_by = EXCLUDED.updated_by, updated_at = now(), validated_at = EXCLUDED.validated_at,
    revision = episode_answers.revision + 1
WHERE episode_answers.revision = sqlc.arg(revision)
RETURNING revision;

-- name: CompleteReview :execrows
UPDATE episodes SET status = 'ready_for_poa', review_completed_by = $2, review_completed_at = now(), revision = revision + 1
WHERE id = $1 AND status = 'ready_for_review';

-- name: AddFormOutput :exec
-- What the evaluate service gave for a sent form (S41): its result, the build and the clinical
-- logic number it worked it out with (S66), or the error. Nothing ever updates one of these rows.
INSERT INTO form_outputs (episode_form_id, result, evaluator_version, logic, error)
VALUES (sqlc.arg(form_id), sqlc.narg(result), sqlc.narg(evaluator_version), sqlc.narg(logic), sqlc.narg(error));

-- name: GetFormChecks :one
-- What the automatic checks of a form say about themselves (S66): the build and the clinical logic
-- number of the latest result stored for it, for the clinician's view. No row: nothing was sent yet.
SELECT evaluator_version, logic FROM form_outputs
WHERE episode_form_id = $1 ORDER BY id DESC LIMIT 1;
