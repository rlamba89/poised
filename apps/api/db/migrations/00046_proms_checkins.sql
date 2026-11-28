-- +goose Up
-- The PROMs library (plan C9, session S56; PRM-07).
--
-- A trust's recovery check-in (S56 answers 5) is a questionnaire like an HQ, built in the same
-- editor with versions and Publish, marked `checkin`. It's for patients only: Publish refuses
-- clinician-only content (a Calculation, its optional score, is allowed), and it has no ASA rules
-- (its versions' rules stay NULL). It's never an HQ: it isn't offered for an episode, a procedure's
-- default HQ or the hospital's default HQ. Which episodes get one is S57's PROMs plan.
--
-- A licensed instrument (EQ-5D-5L, the Oxford scores) will be a platform questionnaire like an
-- assessment (00038): no trust or author, `proms` naming it (internal/proms), published from Go's
-- locked JSON the first time an episode needs it (S57). One column each, beside `assessment`, rather
-- than one `kind` column replacing it: nothing that reads `assessment` changes.
ALTER TABLE questionnaires
    ADD COLUMN checkin boolean NOT NULL DEFAULT false,
    ADD COLUMN proms text CHECK (proms ~ '^[a-z0-9]{1,40}$'),
    DROP CONSTRAINT questionnaires_owner_check,
    ADD CONSTRAINT questionnaires_owner_check CHECK (
        (assessment IS NULL AND proms IS NULL AND org_id IS NOT NULL AND created_by IS NOT NULL)
        OR (num_nonnulls(assessment, proms) = 1 AND NOT checkin
            AND org_id IS NULL AND hospital_id IS NULL AND created_by IS NULL));
CREATE UNIQUE INDEX questionnaires_proms_key ON questionnaires (proms) WHERE proms IS NOT NULL;

-- +goose Down
DROP INDEX questionnaires_proms_key;
DELETE FROM questionnaires WHERE proms IS NOT NULL;
DELETE FROM questionnaires WHERE checkin;
ALTER TABLE questionnaires
    DROP CONSTRAINT questionnaires_owner_check,
    DROP COLUMN proms,
    DROP COLUMN checkin,
    ADD CONSTRAINT questionnaires_owner_check CHECK (
        (assessment IS NULL AND org_id IS NOT NULL AND created_by IS NOT NULL)
        OR (assessment IS NOT NULL AND org_id IS NULL AND hospital_id IS NULL AND created_by IS NULL));
