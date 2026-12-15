-- +goose Up
-- The care-pathway timeline (session S60; PB-741, "Configurable care pathways"). It replaces
-- S57's PROMs plan, which could time only PROMs, and only from discharge.
--
-- A **pathway** is a trust's own list of timed steps (S60 answers 2: a library, so one pathway can
-- serve many procedures and a change reaches them all). A **step** is anchor + offset + kind:
--   anchor  baseline (with the HQ, S57), listing, poa, operation or discharge (answers 3);
--   days    from the anchor, negative before it ("14 days before the operation");
--   kind    form (an instrument or one of the trust's check-ins), information (a content library
--           item shown on its day, answers 4) or task (one for a team, S21).
-- internal/pathway checks the shape; internal/proms still works out the dates (S58's Dates,
-- Decide, NextSend, written over anchor + offset + window).
--
-- A procedure points to one pathway (procedures.pathway_id, optional). An episode copies the steps
-- when it's made (episodes.pathway), so a change reaches new episodes only; a change of procedure
-- swaps the copy, as S57 and S58 do.
CREATE TABLE pathways (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id        uuid NOT NULL REFERENCES orgs ON DELETE CASCADE,
    name          text NOT NULL CHECK (name <> ''),
    steps         jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(steps) = 'array'),
    -- How a baseline form is asked (S57 answers 4), which moves here with the steps: inside the HQ
    -- as its last sections, or separately once the HQ is sent.
    proms_with_hq boolean NOT NULL DEFAULT true,
    -- revision is bumped on every save, so of two tabs the second to save is told (409 "stale"),
    -- as a document template's is (S54).
    revision      integer NOT NULL DEFAULT 1,
    retired       boolean NOT NULL DEFAULT false,
    updated_by    uuid REFERENCES users,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
-- Names are unique in the trust, in any case, retired ones included (as procedures' are).
CREATE UNIQUE INDEX pathways_name_key ON pathways (org_id, lower(name));

-- A pathway is only ever a pathway of the trust that owns the procedure, so the reference carries
-- the trust (as procedures' own hospital reference does).
CREATE UNIQUE INDEX pathways_org_key ON pathways (org_id, id);
ALTER TABLE procedures ADD COLUMN pathway_id uuid,
    ADD CONSTRAINT procedures_pathway_fkey FOREIGN KEY (org_id, pathway_id) REFERENCES pathways (org_id, id) ON DELETE SET NULL;
CREATE INDEX procedures_pathway_idx ON procedures (pathway_id) WHERE pathway_id IS NOT NULL;

-- Each procedure with a PROMs plan gets its own pathway, named after it, and points to it (S60
-- answers 2). Its lines become form steps: baseline keeps its name, N days after discharge becomes
-- the discharge anchor with the same days and window.
WITH made AS (
    INSERT INTO pathways (org_id, name, steps, proms_with_hq, updated_by)
    SELECT p.org_id, p.name, s.steps, p.proms_with_hq, p.updated_by
    FROM procedures p
    CROSS JOIN LATERAL (
        SELECT coalesce(jsonb_agg(jsonb_strip_nulls(jsonb_build_object(
            'id', gen_random_uuid(),
            'kind', 'form',
            'anchor', CASE WHEN l.value->>'at' = 'baseline' THEN 'baseline' ELSE 'discharge' END,
            'days', (l.value->>'days')::int,
            'window', (l.value->>'window')::int,
            'instrument', l.value->>'instrument',
            'checkIn', l.value->>'checkIn'
        )) ORDER BY l.ord), '[]'::jsonb) AS steps
        FROM jsonb_array_elements(p.proms_plan) WITH ORDINALITY AS l(value, ord)
    ) s
    WHERE jsonb_array_length(p.proms_plan) > 0
    RETURNING id, org_id, name
)
UPDATE procedures p SET pathway_id = made.id FROM made WHERE made.org_id = p.org_id AND made.name = p.name;

ALTER TABLE procedures DROP COLUMN proms_plan, DROP COLUMN proms_with_hq;

-- The episode's own copy of the steps, in place of its copy of the plan. Every existing line moves,
-- S57's baselines and S58's after-discharge lines alike, keeping notAllowed (answers 3).
ALTER TABLE episodes ADD COLUMN pathway jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(pathway) = 'array');
UPDATE episodes e SET pathway = (
    SELECT coalesce(jsonb_agg(jsonb_strip_nulls(jsonb_build_object(
        'id', gen_random_uuid(),
        'kind', 'form',
        'anchor', CASE WHEN l.value->>'at' = 'baseline' THEN 'baseline' ELSE 'discharge' END,
        'days', (l.value->>'days')::int,
        'window', (l.value->>'window')::int,
        'instrument', l.value->>'instrument',
        'checkIn', l.value->>'checkIn',
        'notAllowed', (l.value->>'notAllowed')::boolean
    )) ORDER BY l.ord), '[]'::jsonb)
    FROM jsonb_array_elements(e.proms_plan) WITH ORDINALITY AS l(value, ord))
WHERE jsonb_array_length(e.proms_plan) > 0;
ALTER TABLE episodes DROP COLUMN proms_plan;

-- A form's time point is now its anchor: 'after_discharge' becomes 'discharge', and the other
-- anchors join it. Its days may be negative (before the anchor) or 0 (on the day).
ALTER TABLE episode_forms
    DROP CONSTRAINT episode_forms_proms_line_check,
    DROP CONSTRAINT episode_forms_followup_check,
    DROP CONSTRAINT episode_forms_window_check;
DROP INDEX episode_forms_followup_idx;
ALTER TABLE episode_forms DROP CONSTRAINT episode_forms_proms_at_check, DROP CONSTRAINT episode_forms_proms_days_check;
UPDATE episode_forms SET proms_at = 'discharge' WHERE proms_at = 'after_discharge';
ALTER TABLE episode_forms
    ADD CONSTRAINT episode_forms_proms_at_check CHECK (proms_at IN ('baseline', 'listing', 'poa', 'operation', 'discharge')),
    ADD CONSTRAINT episode_forms_proms_days_check CHECK (proms_days BETWEEN -730 AND 730),
    ADD CONSTRAINT episode_forms_proms_line_check CHECK (
        (kind = 'proms') = (proms IS NOT NULL)
        AND (kind = 'proms') = (proms_at IS NOT NULL)
        AND (proms_at IS NOT NULL AND proms_at <> 'baseline') = (proms_days IS NOT NULL)),
    -- Only a scheduled form (every anchor but the baseline) ends without an answer, has dates, or
    -- has message state.
    ADD CONSTRAINT episode_forms_followup_check CHECK (
        (kind = 'proms' AND proms_at <> 'baseline') OR
        (status IN ('open', 'submitted') AND closed_reason IS NULL
         AND due_at IS NULL AND closes_at IS NULL
         AND opened_at IS NULL AND reminded_at IS NULL AND told_at IS NULL)),
    ADD CONSTRAINT episode_forms_window_check CHECK (
        proms_at IS NULL OR proms_at = 'baseline' OR (due_at IS NOT NULL AND closes_at IS NOT NULL AND closes_at > due_at));
-- The scheduled forms of an episode, for the home, the Pathway panel and the job.
CREATE INDEX episode_forms_followup_idx ON episode_forms (episode_id, due_at)
    WHERE kind = 'proms' AND proms_at <> 'baseline';

-- An information step's item on the episode (S60 answers 4): it appears on the patient's home on
-- its day and not before, quietly — no text and no email in S60. shown_from NULL is S36's
-- behaviour, shown at once; pathway_step names the step it came from, so a step adds its item once
-- and a change of the dates finds it again.
ALTER TABLE episode_info_items
    ADD COLUMN pathway_step uuid,
    ADD COLUMN shown_from   date,
    ADD CONSTRAINT episode_info_items_step_check CHECK (pathway_step IS NULL OR (from_procedure AND shown_from IS NOT NULL));
CREATE UNIQUE INDEX episode_info_items_step_key ON episode_info_items (episode_id, pathway_step) WHERE pathway_step IS NOT NULL;

-- A task step's task (S60): made by the job on its day, once. created_by_step names the step, so
-- it can never be made twice for one episode.
ALTER TABLE tasks
    ADD COLUMN created_by_step uuid,
    -- 00049's check was "a person, a rule or the PROMs results"; now a pathway step too.
    DROP CONSTRAINT tasks_creator_check,
    ADD CONSTRAINT tasks_creator_check CHECK (num_nonnulls(created_by, created_by_rule, created_by_proms, created_by_step) = 1);
CREATE UNIQUE INDEX tasks_pathway_step_key ON tasks (episode_id, created_by_step) WHERE created_by_step IS NOT NULL;

-- The job does every kind of step now, not only the PROMs follow-ups, so it is the episode's
-- pathway job.
ALTER TABLE jobs DROP CONSTRAINT jobs_kind_check, DROP CONSTRAINT jobs_proms_followup_check;
UPDATE jobs SET kind = 'pathway' WHERE kind = 'proms_followup';
ALTER TABLE jobs
    ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('followup', 'auto_archive', 'pathway')),
    ADD CONSTRAINT jobs_pathway_check CHECK (kind <> 'pathway' OR episode_id IS NOT NULL);
DROP INDEX jobs_proms_followup_key;
CREATE UNIQUE INDEX jobs_pathway_key ON jobs (episode_id) WHERE kind = 'pathway' AND done_at IS NULL;

-- in_worklist's "PROMs follow-up" is unchanged in meaning (S60 brief): a questionnaire asked after
-- discharge that the patient was asked for and hasn't answered.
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
              AND f.proms_at = 'discharge' AND f.status = 'open' AND f.opened_at IS NOT NULL)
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
        WHEN 'proms_followup' THEN status NOT IN ('cancelled', 'archived') AND EXISTS (
            SELECT 1 FROM episode_forms f WHERE f.episode_id = in_worklist.episode_id AND f.kind = 'proms'
              AND f.proms_at = 'after_discharge' AND f.status = 'open' AND f.opened_at IS NOT NULL)
        ELSE false
    END
$$;
-- +goose StatementEnd

DROP INDEX jobs_pathway_key;
ALTER TABLE jobs DROP CONSTRAINT jobs_pathway_check, DROP CONSTRAINT jobs_kind_check;
UPDATE jobs SET kind = 'proms_followup' WHERE kind = 'pathway';
ALTER TABLE jobs
    ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('followup', 'auto_archive', 'proms_followup')),
    ADD CONSTRAINT jobs_proms_followup_check CHECK (kind <> 'proms_followup' OR episode_id IS NOT NULL);
CREATE UNIQUE INDEX jobs_proms_followup_key ON jobs (episode_id) WHERE kind = 'proms_followup' AND done_at IS NULL;

DROP INDEX tasks_pathway_step_key;
DELETE FROM tasks WHERE created_by_step IS NOT NULL;
ALTER TABLE tasks
    DROP CONSTRAINT tasks_creator_check,
    ADD CONSTRAINT tasks_creator_check CHECK (num_nonnulls(created_by, created_by_rule, created_by_proms) = 1),
    DROP COLUMN created_by_step;

DROP INDEX episode_info_items_step_key;
DELETE FROM episode_info_items WHERE pathway_step IS NOT NULL;
ALTER TABLE episode_info_items
    DROP CONSTRAINT episode_info_items_step_check,
    DROP COLUMN shown_from,
    DROP COLUMN pathway_step;

DELETE FROM episode_forms WHERE kind = 'proms' AND proms_at NOT IN ('baseline', 'discharge');
ALTER TABLE episode_forms
    DROP CONSTRAINT episode_forms_window_check,
    DROP CONSTRAINT episode_forms_followup_check,
    DROP CONSTRAINT episode_forms_proms_line_check,
    DROP CONSTRAINT episode_forms_proms_days_check,
    DROP CONSTRAINT episode_forms_proms_at_check;
DROP INDEX episode_forms_followup_idx;
UPDATE episode_forms SET proms_at = 'after_discharge' WHERE proms_at = 'discharge';
ALTER TABLE episode_forms
    ADD CONSTRAINT episode_forms_proms_at_check CHECK (proms_at IN ('baseline', 'after_discharge')),
    ADD CONSTRAINT episode_forms_proms_days_check CHECK (proms_days BETWEEN 1 AND 730),
    ADD CONSTRAINT episode_forms_proms_line_check CHECK (
        (kind = 'proms') = (proms IS NOT NULL)
        AND (kind = 'proms') = (proms_at IS NOT NULL)
        AND (proms_at = 'after_discharge') = (proms_days IS NOT NULL)),
    ADD CONSTRAINT episode_forms_followup_check CHECK (
        (kind = 'proms' AND proms_at = 'after_discharge') OR
        (status IN ('open', 'submitted') AND closed_reason IS NULL
         AND due_at IS NULL AND closes_at IS NULL
         AND opened_at IS NULL AND reminded_at IS NULL AND told_at IS NULL)),
    ADD CONSTRAINT episode_forms_window_check CHECK (
        proms_at IS DISTINCT FROM 'after_discharge' OR (due_at IS NOT NULL AND closes_at IS NOT NULL AND closes_at > due_at));
CREATE INDEX episode_forms_followup_idx ON episode_forms (episode_id, due_at)
    WHERE kind = 'proms' AND proms_at = 'after_discharge';

ALTER TABLE episodes ADD COLUMN proms_plan jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(proms_plan) = 'array');
UPDATE episodes e SET proms_plan = (
    SELECT coalesce(jsonb_agg(jsonb_strip_nulls(jsonb_build_object(
        'at', CASE WHEN s.value->>'anchor' = 'baseline' THEN 'baseline' ELSE 'after_discharge' END,
        'days', (s.value->>'days')::int,
        'window', (s.value->>'window')::int,
        'instrument', s.value->>'instrument',
        'checkIn', s.value->>'checkIn',
        'notAllowed', (s.value->>'notAllowed')::boolean
    )) ORDER BY s.ord), '[]'::jsonb)
    FROM jsonb_array_elements(e.pathway) WITH ORDINALITY AS s(value, ord)
    WHERE s.value->>'kind' = 'form' AND s.value->>'anchor' IN ('baseline', 'discharge'))
WHERE jsonb_array_length(e.pathway) > 0;
UPDATE episodes SET proms_plan = '[]' WHERE proms_plan IS NULL;
ALTER TABLE episodes DROP COLUMN pathway;

ALTER TABLE procedures
    ADD COLUMN proms_plan    jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(proms_plan) = 'array'),
    ADD COLUMN proms_with_hq boolean NOT NULL DEFAULT true;
UPDATE procedures p SET proms_with_hq = w.proms_with_hq, proms_plan = coalesce((
    SELECT jsonb_agg(jsonb_strip_nulls(jsonb_build_object(
        'at', CASE WHEN s.value->>'anchor' = 'baseline' THEN 'baseline' ELSE 'after_discharge' END,
        'days', (s.value->>'days')::int,
        'window', (s.value->>'window')::int,
        'instrument', s.value->>'instrument',
        'checkIn', s.value->>'checkIn'
    )) ORDER BY s.ord)
    FROM jsonb_array_elements(w.steps) WITH ORDINALITY AS s(value, ord)
    WHERE s.value->>'kind' = 'form' AND s.value->>'anchor' IN ('baseline', 'discharge')), '[]'::jsonb)
FROM pathways w WHERE w.id = p.pathway_id;

DROP INDEX procedures_pathway_idx;
ALTER TABLE procedures DROP CONSTRAINT procedures_pathway_fkey, DROP COLUMN pathway_id;
DROP INDEX pathways_org_key;
DROP TABLE pathways;
