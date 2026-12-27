-- Scheduled jobs (S16): internal/jobs. Only follow-ups exist so far: an episode's reminders and
-- "not responding".

-- name: StartFollowup :exec
-- The first invite that reaches the patient starts the follow-up: the reminder days count from
-- it. Later invites (Resend) change nothing.
WITH invited AS (
    UPDATE episodes SET invited_at = sqlc.arg(now)
    WHERE episodes.id = sqlc.arg(episode_id) AND invited_at IS NULL
    RETURNING episodes.id
)
INSERT INTO jobs (kind, episode_id, run_at)
SELECT 'followup', invited.id, sqlc.arg(now) FROM invited
ON CONFLICT DO NOTHING;

-- name: ClaimDueJob :one
-- Takes one due job: its run_at moves to lease_until, so no other runner sees it as due while
-- this one runs it (FOR UPDATE SKIP LOCKED: a row another runner is taking at the same moment is
-- skipped). If this runner dies, the job is due again at lease_until. Nothing stays locked while
-- the job runs, so a runner holds one database connection at a time.
UPDATE jobs SET run_at = sqlc.arg(lease_until)
-- The hospitals' auto-archives go first (S22 test report 1, F-2): they decide on the activity
-- there has been, before a reminder due in the same run would make an idle episode look active.
WHERE id = (SELECT j.id FROM jobs j WHERE j.done_at IS NULL AND j.run_at <= sqlc.arg(now)
            ORDER BY (j.kind <> 'auto_archive'), j.run_at LIMIT 1 FOR UPDATE SKIP LOCKED)
RETURNING id, kind, episode_id, hospital_id, attempts;

-- name: RescheduleJob :exec
-- The job ran: look again at run_at.
UPDATE jobs SET run_at = sqlc.arg(run_at), attempts = 0, last_error = '' WHERE id = sqlc.arg(id);

-- name: FinishJob :exec
UPDATE jobs SET done_at = sqlc.arg(now)::timestamptz, attempts = 0, last_error = '' WHERE id = sqlc.arg(id);

-- name: FailJob :exec
-- The job failed: try again at run_at.
UPDATE jobs SET run_at = sqlc.arg(run_at), attempts = attempts + 1, last_error = sqlc.arg(last_error)
WHERE id = sqlc.arg(id);

-- name: GetFollowup :one
-- What the follow-up decides on: the episode's state, whether the patient has started (saved
-- any answers on the HQ form, or staff for them, or answered a pre-filled set's card; a
-- pre-filled set untouched doesn't count, S25), and the hospital's zone and settings.
SELECT e.id, e.invited_at, e.reminders_sent, e.not_responding_at, f.submitted_at AS patient_submitted_at,
       EXISTS (SELECT 1 FROM episode_answers a WHERE a.episode_form_id = f.id AND a.actor = 'patient' AND a.started)::boolean AS started,
       EXISTS (SELECT 1 FROM login_links l WHERE l.episode_id = e.id AND l.kind = 'invite'
               AND l.revoked_at IS NULL AND l.locked_at IS NOT NULL)::boolean AS locked,
       (o.status = 'active' AND h.status = 'active')::boolean AS open,
       h.timezone, h.settings AS hospital_settings, o.settings AS org_settings
FROM episodes e
JOIN episode_forms f ON f.episode_id = e.id AND f.kind = 'hq'
JOIN hospitals h ON h.id = e.hospital_id
JOIN orgs o ON o.id = e.org_id
WHERE e.id = $1 AND e.status NOT IN ('cancelled', 'archived'); -- a cancelled (S20 answers 5) or archived (S22) episode's follow-up stops

-- name: CountReminder :execrows
-- Takes reminder number `count` for the episode before it's sent, so it's sent at most once even
-- if two runners decide at once. No row: it was already taken, the HQ has been sent, or the
-- episode was cancelled or archived meanwhile.
UPDATE episodes e SET reminders_sent = sqlc.arg(count)
WHERE e.id = sqlc.arg(id) AND e.reminders_sent < sqlc.arg(count) AND e.status NOT IN ('cancelled', 'archived')
  AND EXISTS (SELECT 1 FROM episode_forms f WHERE f.episode_id = e.id AND f.kind = 'hq' AND f.status = 'open');

-- name: MarkNotResponding :execrows
-- No row: already marked, the HQ has been sent, or the episode was cancelled.
UPDATE episodes e SET not_responding_at = sqlc.arg(now)::timestamptz
WHERE e.id = sqlc.arg(id) AND e.not_responding_at IS NULL AND e.status NOT IN ('cancelled', 'archived')
  AND EXISTS (SELECT 1 FROM episode_forms f WHERE f.episode_id = e.id AND f.kind = 'hq' AND f.status = 'open');

-- name: GetQAJobsClock :one
-- MESSAGING=capture only: how far ahead of real time the jobs timer runs, and its last run.
SELECT offset_minutes, last_tick_at, last_tick_as_of FROM qa_jobs_clock;

-- name: SetQAJobsClock :exec
UPDATE qa_jobs_clock SET offset_minutes = $1;

-- name: NoteQAJobsTick :exec
UPDATE qa_jobs_clock SET last_tick_at = sqlc.arg(at)::timestamptz, last_tick_as_of = sqlc.arg(as_of)::timestamptz;

-- The daily auto-archive (S22, EPI-05): one job per hospital, at 02:00 there.

-- name: HospitalsWithoutAutoArchive :many
-- Hospitals that have no auto-archive job yet (new ones, or a fresh database): the runner adds
-- one for each, at its next 02:00.
SELECT h.id, h.timezone FROM hospitals h
WHERE NOT EXISTS (SELECT 1 FROM jobs j WHERE j.kind = 'auto_archive' AND j.hospital_id = h.id AND j.done_at IS NULL);

-- name: AddAutoArchiveJob :exec
INSERT INTO jobs (kind, hospital_id, run_at) VALUES ('auto_archive', sqlc.arg(hospital_id), sqlc.arg(run_at))
ON CONFLICT DO NOTHING;

-- name: MakeAutoArchivesDue :exec
-- MESSAGING=capture only: the testers' "run as of" runs every hospital's auto-archive (S22).
UPDATE jobs SET run_at = sqlc.arg(as_of)::timestamptz
WHERE kind = 'auto_archive' AND done_at IS NULL AND run_at > sqlc.arg(as_of)::timestamptz;

-- name: GetArchivePolicy :one
-- What the hospital's auto-archive decides with: its zone, its and its trust's settings, and
-- whether both are active (nothing is archived while either is suspended, ORG-03).
SELECT h.timezone, h.settings AS hospital_settings, o.settings AS org_settings,
       (o.status = 'active' AND h.status = 'active')::boolean AS open
FROM hospitals h JOIN orgs o ON o.id = h.org_id
WHERE h.id = $1;

-- name: ListArchiveCandidates :many
-- The hospital's episodes either rule could archive (episode.ArchiveDue decides): discharged,
-- before admission, or cancelled. unarchived_at: the latest un-archive, if any. proms_open: one of
-- its PROMs follow-ups is still open, so auto-archive waits for it (S58 question 1).
SELECT e.id, e.status, e.discharged_at, e.last_activity_at, u.created_at AS unarchived_at,
       EXISTS (SELECT 1 FROM episode_forms f WHERE f.episode_id = e.id AND f.kind = 'proms'
               AND f.proms_at <> 'baseline' AND f.status = 'open')::boolean AS proms_open
FROM episodes e
LEFT JOIN episode_status_events u ON u.episode_id = e.id AND u.move = 'unarchive'
    AND NOT EXISTS (SELECT 1 FROM episode_status_events v WHERE v.episode_id = e.id AND v.move = 'unarchive' AND v.seq > u.seq)
WHERE e.hospital_id = $1 AND e.status NOT IN ('admitted', 'archived')
ORDER BY e.created_at, e.id;

-- name: AutoArchiveEpisode :execrows
-- Archives the episode, if nothing has changed it since it was read (the same status, and no
-- write since: last_activity_at). No row: it changed meanwhile, and the next run decides again.
-- archived_at is the run's own time (S64), so a run "as of" a later date starts the retention clock
-- then, as its status history and General notes line are dated then.
UPDATE episodes SET archived_from = status, status = 'archived', archived_at = sqlc.arg(now)::timestamptz, revision = revision + 1
WHERE id = sqlc.arg(id) AND status = sqlc.arg(status) AND last_activity_at = sqlc.arg(last_activity_at);

-- The pathway job (S58's PROMs follow-up job, widened in S60): one per episode. It opens each
-- scheduled form on its due day with its message, reminds once 7 days later, marks the window's end
-- Missed (internal/proms.Decide decides; the job does what it says), and makes each task step's
-- task on its day (S60).

-- name: AddPathwayJob :exec
-- The episode's pathway job, made or brought forward whenever its steps are scheduled again (a new
-- date can make the first one earlier).
INSERT INTO jobs (kind, episode_id, run_at) VALUES ('pathway', sqlc.arg(episode_id), sqlc.arg(run_at))
ON CONFLICT (episode_id) WHERE kind = 'pathway' AND done_at IS NULL
DO UPDATE SET run_at = least(jobs.run_at, EXCLUDED.run_at), attempts = 0, last_error = '';

-- name: FinishPathwayJob :exec
-- Nothing is left to do (the discharge was undone, or every step is finished).
UPDATE jobs SET done_at = now() WHERE episode_id = $1 AND kind = 'pathway' AND done_at IS NULL;

-- name: GetPathwayEpisode :one
-- What the pathway job decides on: its steps and anchor dates, whether the patient has opted out of
-- the questionnaires (PRM-04), the hospital's zone and settings (the instrument must still be
-- allowed there, PRM-08) and whether both the trust and the hospital are active. No row: cancelled
-- or archived, so its steps have ended.
SELECT e.id, e.org_id, e.hospital_id, e.proms_opted_out_at, e.pathway,
       e.created_at, e.poa_date, e.planned_date, e.discharged_at,
       -- S61: the HQ step sends the invite on its day, so the job needs to know whether one has
       -- already reached the patient (invited_at) and whether the HQ has been sent anyway (staff
       -- can fill it in for them without an invite).
       e.invited_at, f.submitted_at AS hq_submitted_at,
       (o.status = 'active' AND h.status = 'active')::boolean AS open,
       h.timezone, h.settings AS hospital_settings, o.settings AS org_settings
FROM episodes e
JOIN hospitals h ON h.id = e.hospital_id
JOIN orgs o ON o.id = e.org_id
JOIN episode_forms f ON f.episode_id = e.id AND f.kind = 'hq'
WHERE e.id = $1 AND e.status NOT IN ('cancelled', 'archived');

-- name: ListFollowupForms :many
-- The episode's scheduled forms as the schedule reads them, earliest first (every anchor but the
-- baseline, which has no dates).
SELECT f.id, f.proms::text AS proms, f.proms_at::text AS proms_at, f.proms_days, f.status, f.due_at, f.closes_at,
       f.opened_at, f.reminded_at, f.told_at, q.name
FROM episode_forms f
JOIN questionnaire_versions v ON v.id = f.version_id
JOIN questionnaires q ON q.id = v.questionnaire_id
WHERE f.episode_id = $1 AND f.kind = 'proms' AND f.proms_at <> 'baseline'
ORDER BY f.due_at, f.proms, f.id;

-- name: OpenFollowupForm :execrows
-- Takes the form's open step before its message is sent, so it goes at most once even if two
-- runners decide together. reminded: the reminder day had passed too, so it's dealt with now and
-- the patient gets one message, not two. No row: another runner took it, or it isn't open.
UPDATE episode_forms SET opened_at = sqlc.arg(now)::timestamptz,
       reminded_at = CASE WHEN sqlc.arg(reminded)::boolean THEN sqlc.arg(now)::timestamptz ELSE NULL END
WHERE id = sqlc.arg(id) AND kind = 'proms' AND proms_at <> 'baseline' AND status = 'open' AND opened_at IS NULL;

-- name: RemindFollowupForm :execrows
-- The same for the one reminder. No row: already sent, or the form isn't open any more.
UPDATE episode_forms SET reminded_at = sqlc.arg(now)::timestamptz
WHERE id = sqlc.arg(id) AND kind = 'proms' AND proms_at <> 'baseline' AND status = 'open'
  AND opened_at IS NOT NULL AND reminded_at IS NULL;

-- name: TellFollowupForm :exec
-- A message reached the patient. Without this the episode shows "Not told" (S58 question 5).
UPDATE episode_forms SET told_at = sqlc.arg(now)::timestamptz
WHERE id = sqlc.arg(id) AND kind = 'proms' AND proms_at <> 'baseline' AND told_at IS NULL;

-- name: MissFollowupForm :execrows
-- The window closed with no answer (PRM-03). No row: it was answered or ended meanwhile.
UPDATE episode_forms SET status = 'missed', closed_reason = sqlc.arg(reason)
WHERE id = sqlc.arg(id) AND kind = 'proms' AND proms_at <> 'baseline' AND status = 'open';
