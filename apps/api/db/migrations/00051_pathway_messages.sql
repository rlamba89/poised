-- +goose Up
-- The care pathway's messages, the HQ on the timeline and the missed-questionnaire flag (session
-- S61; PB-741). The steps themselves are stored in pathways.steps and episodes.pathway, which take
-- the two new kinds (`message` and `hq`) and a form step's `flagIfMissed` with no change of shape;
-- what the new kinds need is a place to record that they have already happened.

-- A message step's own text and email (S61 answers 2), and the HQ step's invitation (answers 1),
-- are sent once each. The row is **claimed before the message is sent** (as S58's forms are), so
-- nothing goes twice if two runners decide together; sent says how it went, for the Pathway panel.
-- A failure is never retried: the General notes say so, and staff can Resend invite.
CREATE TABLE episode_step_messages (
    episode_id uuid NOT NULL REFERENCES episodes ON DELETE CASCADE,
    step       uuid NOT NULL,
    tried_at   timestamptz NOT NULL DEFAULT now(),
    sent       boolean NOT NULL DEFAULT false,
    PRIMARY KEY (episode_id, step)
);

-- episode_messages records what went to the patient (S17): a pathway message is its own kind, so
-- the undelivered list and the audit can tell it from an invite or a status message.
ALTER TABLE episode_messages DROP CONSTRAINT episode_messages_kind_check;
ALTER TABLE episode_messages ADD CONSTRAINT episode_messages_kind_check
    CHECK (kind IN ('invite', 'reminder', 'status', 'file', 'proms', 'pathway'));

-- The amber flag a questionnaire before the operation raises when its window closes unanswered
-- (S61 answers 4). It is one of S43's flags, so it behaves exactly as a rule's does — the same
-- route clears it, with a reason — but it comes from a pathway step, not a rule, and the step is
-- what keeps it from ever being raised twice (even once it has been cleared).
ALTER TABLE episode_flags
    ADD COLUMN pathway_step uuid,
    ALTER COLUMN rule DROP NOT NULL,
    ADD CONSTRAINT episode_flags_source_check CHECK (num_nonnulls(rule, pathway_step) = 1);
CREATE UNIQUE INDEX episode_flags_step_key ON episode_flags (episode_id, pathway_step) WHERE pathway_step IS NOT NULL;

-- +goose Down
DROP INDEX episode_flags_step_key;
DELETE FROM episode_flags WHERE pathway_step IS NOT NULL;
ALTER TABLE episode_flags
    DROP CONSTRAINT episode_flags_source_check,
    DROP COLUMN pathway_step,
    ALTER COLUMN rule SET NOT NULL;

DELETE FROM episode_messages WHERE kind = 'pathway';
ALTER TABLE episode_messages DROP CONSTRAINT episode_messages_kind_check;
ALTER TABLE episode_messages ADD CONSTRAINT episode_messages_kind_check
    CHECK (kind IN ('invite', 'reminder', 'status', 'file', 'proms'));

DROP TABLE episode_step_messages;
