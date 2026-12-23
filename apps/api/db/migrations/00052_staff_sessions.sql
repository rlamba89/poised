-- +goose Up
-- Staff sessions held in the database (session S63; NFR-04, NFR-05). Until now a staff session was
-- only a signed token in a cookie with no row on the server, so Sign out cleared it in that browser
-- alone and a copied cookie worked until it expired. Patients' sessions have been rows since S14;
-- staff's are now too, and the cookie holds a random token whose SHA-256 is all that is stored, so
-- the database alone can't sign anyone in.
--
--   * last_seen_at is touched by every request: a session ends 30 minutes after the last one
--     (auth.StaffIdle, Rahul 22 Dec, answers 1).
--   * expires_at is the absolute end, 12 hours after signing in (auth.StaffLife): a session can't
--     be kept alive for ever by clicking.
--   * ended_at is Sign out, an admin's "Sign out everywhere", or losing the last access to every
--     trust (answers 2). An ended row is kept, never deleted, so a copy of its cookie stays refused.
CREATE TABLE staff_sessions (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    token_hash   bytea NOT NULL UNIQUE,
    created_at   timestamptz NOT NULL,
    last_seen_at timestamptz NOT NULL,
    expires_at   timestamptz NOT NULL,
    ended_at     timestamptz
);

-- "Sign out everywhere" and losing the last access both end one person's open sessions.
CREATE INDEX staff_sessions_open_idx ON staff_sessions (user_id) WHERE ended_at IS NULL;

-- +goose Down
DROP TABLE staff_sessions;
