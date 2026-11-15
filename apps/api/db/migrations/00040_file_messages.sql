-- +goose Up
-- The "file shared" message to the patient (plan C8, session S51; FIL-01): when staff share a file
-- with the patient (added as shared, or shared later), the patient is texted and emailed that the
-- hospital has shared a document, never which one. It's recorded with the other messages to the
-- patient (kind 'file'), so one that isn't delivered shows on the episode as a status message's does.
--
-- file_message_at is when the latest "file shared" message was claimed: several files shared within
-- a few minutes of each other send one message (S51 answers 1). The claim is one UPDATE, so two
-- shares at once can't both send.
ALTER TABLE episode_messages DROP CONSTRAINT episode_messages_kind_check;
ALTER TABLE episode_messages ADD CONSTRAINT episode_messages_kind_check CHECK (kind IN ('invite', 'reminder', 'status', 'file'));
ALTER TABLE episodes ADD COLUMN file_message_at timestamptz;

-- +goose Down
ALTER TABLE episodes DROP COLUMN file_message_at;
DELETE FROM episode_messages WHERE kind = 'file';
ALTER TABLE episode_messages DROP CONSTRAINT episode_messages_kind_check;
ALTER TABLE episode_messages ADD CONSTRAINT episode_messages_kind_check CHECK (kind IN ('invite', 'reminder', 'status'));
