-- +goose Up
-- PROMs plans and the baseline (plan C9, session S57; PRM-01, PRM-02).
--
-- A procedure's plan (procedures.proms_plan, S19's empty list) is now its lines: an instrument
-- (internal/proms) or one of the trust's check-ins, at baseline or N days after discharge
-- (internal/proms.ReadPlan checks the shape). proms_with_hq is how the baseline is asked: inside
-- the HQ, as its last sections with one Send (the default), or separately once the HQ is sent
-- (S57 answers 4).
--
-- An episode keeps the plan it was made with (S57 answers 2): its copy, each line marked where the
-- hospital couldn't use it (answers 3). S58's follow-ups are made from the copy.
--
-- Each baseline line the hospital may use is one form of kind 'proms' (00019 allowed the kind),
-- on the instrument's platform questionnaire (questionnaires.proms, 00046): proms names the line's
-- questionnaire (the instrument's id, or checkin:<id> for a trust's check-in, S58), proms_at and
-- proms_days its time point. One form per line.
ALTER TABLE procedures ADD COLUMN proms_with_hq boolean NOT NULL DEFAULT true;

ALTER TABLE episodes
    ADD COLUMN proms_plan jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(proms_plan) = 'array'),
    ADD COLUMN proms_with_hq boolean NOT NULL DEFAULT true;

ALTER TABLE episode_forms
    ADD COLUMN proms text CHECK (proms ~ '^([a-z0-9]{1,40}|checkin:[0-9a-f-]{36})$'),
    ADD COLUMN proms_at text CHECK (proms_at IN ('baseline', 'after_discharge')),
    ADD COLUMN proms_days int CHECK (proms_days BETWEEN 1 AND 730),
    ADD CONSTRAINT episode_forms_proms_line_check CHECK (
        (kind = 'proms') = (proms IS NOT NULL)
        AND (kind = 'proms') = (proms_at IS NOT NULL)
        AND (proms_at = 'after_discharge') = (proms_days IS NOT NULL));
CREATE UNIQUE INDEX episode_forms_proms_key ON episode_forms (episode_id, proms, proms_at, coalesce(proms_days, 0))
    WHERE kind = 'proms';

-- +goose Down
DELETE FROM episode_forms WHERE kind = 'proms';
DROP INDEX episode_forms_proms_key;
ALTER TABLE episode_forms DROP CONSTRAINT episode_forms_proms_line_check,
    DROP COLUMN proms_days, DROP COLUMN proms_at, DROP COLUMN proms;
ALTER TABLE episodes DROP COLUMN proms_with_hq, DROP COLUMN proms_plan;
ALTER TABLE procedures DROP COLUMN proms_with_hq;
UPDATE procedures SET proms_plan = '[]';
