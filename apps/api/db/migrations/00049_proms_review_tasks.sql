-- +goose Up
-- The PROMs review task (plan C9, session S59; PRM-05, S59 answers 2).
--
-- A follow-up much worse than the patient's baseline — a fall of the trust's threshold or more
-- (the trust setting proms.thresholds) — adds **one task** for the hospital's review team
-- (proms.reviewTeam, the nurse team by default), with an automatic General notes line. No flag and
-- no message to the patient: flags are the pre-operative rules' language, and a discharged episode
-- needs someone to look, which is a task.
--
-- The task names the follow-up form it came from, so:
--   * the Tasks panel can say "Added automatically from the PROMs results" rather than naming a
--     rule, which is what tasks.created_by_rule means (S43);
--   * it can never be made twice for the same questionnaire. A follow-up can only be sent once
--     (SubmitPromsForm), so this is a belt-and-braces guard, as S43's "not again while that rule's
--     task is open" is.
-- ON DELETE SET NULL keeps the task if its form ever went: a submitted follow-up is never deleted
-- (DeleteUnstartedFollowupForms takes only unstarted ones), so this is for safety alone.
ALTER TABLE tasks
    ADD COLUMN created_by_proms uuid REFERENCES episode_forms ON DELETE SET NULL,
    -- 00022's check was "a person or a rule"; now a task is added by a person, by a rule (S43) or
    -- by the PROMs results (S59), and by exactly one of them.
    DROP CONSTRAINT tasks_creator_check,
    ADD CONSTRAINT tasks_creator_check CHECK (num_nonnulls(created_by, created_by_rule, created_by_proms) = 1);
CREATE UNIQUE INDEX tasks_proms_review_key ON tasks (created_by_proms) WHERE created_by_proms IS NOT NULL;

-- +goose Down
DROP INDEX tasks_proms_review_key;
DELETE FROM tasks WHERE created_by_proms IS NOT NULL;
ALTER TABLE tasks
    DROP CONSTRAINT tasks_creator_check,
    ADD CONSTRAINT tasks_creator_check CHECK ((created_by IS NULL) <> (created_by_rule IS NULL)),
    DROP COLUMN created_by_proms;
