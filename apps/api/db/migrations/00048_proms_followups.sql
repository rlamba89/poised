-- +goose Up
-- PROMs follow-ups after discharge (plan C9, session S58; PRM-03, PRM-04).
--
-- A procedure's plan may ask an instrument or one of the trust's check-ins N days after discharge,
-- open for a window of days (00047). **The forms are made when the episode is discharged** (S58
-- question 2): one per line the hospital may use that day, with its due date (the discharge date
-- plus N days, at the hospital's local date) and its closing date, worked out by
-- internal/proms.Dates. Undoing the discharge removes the ones nobody has started; discharging
-- again with another date moves the ones not yet opened.
--
-- The episode keeps its status: there is **no `recovery` status** (S58 question 1). It stays
-- Discharged, marked "PROMs follow-up" while one is open, on its own worklist, and auto-archive
-- waits for the last one (internal/episode.ArchiveDue).
--
-- A follow-up form ends in one of four ways, so `status` grows three values beside `open` and
-- `submitted`, with `closed_reason` saying why in words for staff:
--   missed     its window closed with no answer (PRM-03);
--   opted_out  the patient, or staff for them, stopped the follow-ups (PRM-04, question 4);
--   closed     the episode was cancelled or archived, or the account closed (question 6).
-- Only a follow-up may hold one: an HQ, an assessment and a baseline are open or submitted.
--
-- The job's state is on the form, not the job, so the schedule is pure (internal/proms.Decide):
--   opened_at    the job opened it on its due day, and dealt with its message then. Until then the
--                patient doesn't see it and staff see "Not due"; it's what the patient's home and
--                the worklist read, so they don't need the time (and follow the QA clock);
--   reminded_at  the one reminder was dealt with (sent, or passed before the form opened);
--   told_at      a message reached the patient. Opened with none is "Not told" (question 5): the
--                form still opens, and the episode is on the worklist so staff can ring.
ALTER TABLE episode_forms
    ADD COLUMN closed_reason text,
    ADD COLUMN opened_at   timestamptz,
    ADD COLUMN reminded_at timestamptz,
    ADD COLUMN told_at     timestamptz,
    DROP CONSTRAINT episode_forms_status_check,
    ADD CONSTRAINT episode_forms_status_check CHECK (status IN ('open', 'submitted', 'missed', 'opted_out', 'closed')),
    -- Only a follow-up ends without an answer, and only a follow-up has dates and message state.
    ADD CONSTRAINT episode_forms_followup_check CHECK (
        (kind = 'proms' AND proms_at = 'after_discharge') OR
        (status IN ('open', 'submitted') AND closed_reason IS NULL
         AND due_at IS NULL AND closes_at IS NULL
         AND opened_at IS NULL AND reminded_at IS NULL AND told_at IS NULL)),
    -- A follow-up always knows when it opens and closes.
    ADD CONSTRAINT episode_forms_window_check CHECK (
        proms_at IS DISTINCT FROM 'after_discharge' OR (due_at IS NOT NULL AND closes_at IS NOT NULL AND closes_at > due_at)),
    ADD CONSTRAINT episode_forms_closed_check CHECK ((closed_reason IS NOT NULL) = (status IN ('missed', 'opted_out', 'closed'))),
    -- The reminder is only ever dealt with for a form that opened, or in the same step as its open.
    ADD CONSTRAINT episode_forms_reminded_check CHECK (reminded_at IS NULL OR opened_at IS NOT NULL),
    ADD CONSTRAINT episode_forms_told_check CHECK (told_at IS NULL OR opened_at IS NOT NULL);
-- The follow-ups of an episode, for the home, the panel and the job.
CREATE INDEX episode_forms_followup_idx ON episode_forms (episode_id, due_at)
    WHERE kind = 'proms' AND proms_at = 'after_discharge';

-- Opting out of an episode's follow-ups (PRM-04; S58 question 4: per episode, not per patient, so
-- a patient may stop one operation's and keep another's). The patient stops them from their home
-- (no reason asked), or staff do on their behalf with a reason; staff can turn them back on at the
-- patient's request, which clears these three columns.
ALTER TABLE episodes
    ADD COLUMN proms_opted_out_at     timestamptz,
    ADD COLUMN proms_opted_out_by     uuid REFERENCES users, -- NULL with a date: the patient themselves
    ADD COLUMN proms_opted_out_reason text NOT NULL DEFAULT '',
    ADD CONSTRAINT episodes_proms_opt_out_check CHECK (
        proms_opted_out_at IS NOT NULL OR (proms_opted_out_by IS NULL AND proms_opted_out_reason = ''));

-- One follow-up job per episode, made at discharge and worked by internal/jobs.RunDue like the
-- HQ's reminders: it opens each form on its due day, sends the messages, reminds once after 7 days
-- and marks the window's end Missed. FinishEpisodeJobs (cancel, archive) ends it with the rest.
ALTER TABLE jobs
    DROP CONSTRAINT jobs_kind_check,
    ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('followup', 'auto_archive', 'proms_followup')),
    ADD CONSTRAINT jobs_proms_followup_check CHECK (kind <> 'proms_followup' OR episode_id IS NOT NULL);
CREATE UNIQUE INDEX jobs_proms_followup_key ON jobs (episode_id) WHERE kind = 'proms_followup' AND done_at IS NULL;

-- The follow-up's text and email (S58 question 3), recorded like the others (00040's 'file').
ALTER TABLE episode_messages DROP CONSTRAINT episode_messages_kind_check;
ALTER TABLE episode_messages ADD CONSTRAINT episode_messages_kind_check CHECK (kind IN ('invite', 'reminder', 'status', 'file', 'proms'));

-- in_worklist (S21, S22, S33) with "PROMs follow-up" (EPI-02; S58 question 1): an episode with a
-- follow-up the patient has been asked for and hasn't answered. It reads opened_at, not the time,
-- so the tab's count and its list agree whatever the clock says, and a "Not told" one is in it.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION in_worklist(worklist text, episode_id uuid, status text, not_responding_at timestamptz,
                                       planned_date date, today date, soon_days int) RETURNS boolean
LANGUAGE sql STABLE PARALLEL SAFE AS $$
    SELECT CASE worklist
        WHEN 'ready_for_review' THEN status = 'ready_for_review'
        WHEN 'auto_triaged' THEN status NOT IN ('cancelled', 'archived') AND EXISTS (
            SELECT 1 FROM episodes x WHERE x.id = in_worklist.episode_id AND x.triaged_at IS NOT NULL AND x.triage_checked_at IS NULL)
        WHEN 'not_responding' THEN status = 'hq_not_complete' AND not_responding_at IS NOT NULL
        WHEN 'anaesthetic_review' THEN status NOT IN ('cancelled', 'archived') AND EXISTS (
            SELECT 1 FROM tasks t WHERE t.episode_id = in_worklist.episode_id AND t.done_at IS NULL AND t.team = 'anaesthetist')
        WHEN 'procedure_soon' THEN status NOT IN ('ready_for_admission', 'admitted', 'discharged', 'cancelled', 'archived')
            AND planned_date BETWEEN today AND today + soon_days
        WHEN 'on_hold' THEN status = 'on_hold'
        WHEN 'open_tasks' THEN status NOT IN ('cancelled', 'archived') AND EXISTS (
            SELECT 1 FROM tasks t WHERE t.episode_id = in_worklist.episode_id AND t.done_at IS NULL)
        WHEN 'proms_followup' THEN status NOT IN ('cancelled', 'archived') AND EXISTS (
            SELECT 1 FROM episode_forms f WHERE f.episode_id = in_worklist.episode_id AND f.kind = 'proms'
              AND f.proms_at = 'after_discharge' AND f.status = 'open' AND f.opened_at IS NOT NULL)
        ELSE false
    END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION in_worklist(worklist text, episode_id uuid, status text, not_responding_at timestamptz,
                                       planned_date date, today date, soon_days int) RETURNS boolean
LANGUAGE sql STABLE PARALLEL SAFE AS $$
    SELECT CASE worklist
        WHEN 'ready_for_review' THEN status = 'ready_for_review'
        WHEN 'auto_triaged' THEN status NOT IN ('cancelled', 'archived') AND EXISTS (
            SELECT 1 FROM episodes x WHERE x.id = in_worklist.episode_id AND x.triaged_at IS NOT NULL AND x.triage_checked_at IS NULL)
        WHEN 'not_responding' THEN status = 'hq_not_complete' AND not_responding_at IS NOT NULL
        WHEN 'anaesthetic_review' THEN status NOT IN ('cancelled', 'archived') AND EXISTS (
            SELECT 1 FROM tasks t WHERE t.episode_id = in_worklist.episode_id AND t.done_at IS NULL AND t.team = 'anaesthetist')
        WHEN 'procedure_soon' THEN status NOT IN ('ready_for_admission', 'admitted', 'discharged', 'cancelled', 'archived')
            AND planned_date BETWEEN today AND today + soon_days
        WHEN 'on_hold' THEN status = 'on_hold'
        WHEN 'open_tasks' THEN status NOT IN ('cancelled', 'archived') AND EXISTS (
            SELECT 1 FROM tasks t WHERE t.episode_id = in_worklist.episode_id AND t.done_at IS NULL)
        ELSE false
    END
$$;
-- +goose StatementEnd

ALTER TABLE episode_messages DROP CONSTRAINT episode_messages_kind_check;
DELETE FROM episode_messages WHERE kind = 'proms';
ALTER TABLE episode_messages ADD CONSTRAINT episode_messages_kind_check CHECK (kind IN ('invite', 'reminder', 'status', 'file'));

DROP INDEX jobs_proms_followup_key;
DELETE FROM jobs WHERE kind = 'proms_followup';
ALTER TABLE jobs
    DROP CONSTRAINT jobs_proms_followup_check,
    DROP CONSTRAINT jobs_kind_check,
    ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('followup', 'auto_archive'));

ALTER TABLE episodes
    DROP CONSTRAINT episodes_proms_opt_out_check,
    DROP COLUMN proms_opted_out_reason,
    DROP COLUMN proms_opted_out_by,
    DROP COLUMN proms_opted_out_at;

DELETE FROM episode_forms WHERE kind = 'proms' AND proms_at = 'after_discharge';
DROP INDEX episode_forms_followup_idx;
ALTER TABLE episode_forms
    DROP CONSTRAINT episode_forms_told_check,
    DROP CONSTRAINT episode_forms_reminded_check,
    DROP CONSTRAINT episode_forms_closed_check,
    DROP CONSTRAINT episode_forms_window_check,
    DROP CONSTRAINT episode_forms_followup_check,
    DROP CONSTRAINT episode_forms_status_check,
    ADD CONSTRAINT episode_forms_status_check CHECK (status IN ('open', 'submitted')),
    DROP COLUMN told_at,
    DROP COLUMN reminded_at,
    DROP COLUMN opened_at,
    DROP COLUMN closed_reason;
