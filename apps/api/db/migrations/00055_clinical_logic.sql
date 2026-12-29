-- +goose Up
-- The clinical logic number (plan C10, session S66; OPS-04, NFR-14, Rahul 27 Oct and 29 Dec 2026).
--
-- Our clinical logic (the suggested ASA, the scores, the disclosures, the ASA rules and
-- auto-triage) is code in packages/clinical, so a release could change what a live HQ gives: it
-- happened in S39, with the "E" rule. A published version now records the number of the logic it
-- was published with, and keeps it until its trust publishes again — except for a rule of ours
-- found to be unsafe, which reaches every live HQ at once and is named in the release notes
-- (S66 answers 1). Nothing already stored is ever rewritten.
--
-- It is set at publish, from packages/clinical's CURRENT_LOGIC (Go's internal/logic). A draft's
-- number is never read: a draft is always worked out by the build the author is using.
-- Every version that exists now counts as 1, the number this code is (internal/logic First).
ALTER TABLE questionnaire_versions ADD COLUMN logic int NOT NULL DEFAULT 1 CHECK (logic >= 1);

-- Each stored result already names the build that worked it out (evaluator_version, S41); it now
-- names the clinical logic too, as the evaluate service itself reports it. Both are NULL together
-- with the result, when the call failed. Nothing ever updates a row here: a release never rewrites
-- a result saved before it.
ALTER TABLE form_outputs ADD COLUMN logic int;
UPDATE form_outputs SET logic = 1 WHERE result IS NOT NULL; -- worked out by the logic this code is
ALTER TABLE form_outputs ADD CONSTRAINT form_outputs_logic_with_result CHECK ((result IS NULL) = (logic IS NULL));

-- +goose Down
ALTER TABLE form_outputs DROP CONSTRAINT form_outputs_logic_with_result;
ALTER TABLE form_outputs DROP COLUMN logic;
ALTER TABLE questionnaire_versions DROP COLUMN logic;
