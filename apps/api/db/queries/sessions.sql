-- Staff sessions held in the database (session S63; NFR-04, NFR-05). The cookie carries a random
-- token and only its SHA-256 is stored, so the row is what counts: Sign out, an admin's "Sign out
-- everywhere" and losing the last access all end it, whoever holds a copy of the cookie.

-- name: StartStaffSession :one
-- A new session for a staff member who has just proved who they are (the dev login, or Cognito's
-- managed login). expires_at is the absolute end: auth.StaffLife from now.
INSERT INTO staff_sessions (user_id, token_hash, created_at, last_seen_at, expires_at)
VALUES (sqlc.arg(user_id), sqlc.arg(token_hash), sqlc.arg(now), sqlc.arg(now), sqlc.arg(expires_at))
RETURNING id;

-- name: TouchStaffSession :one
-- Every staff request: who the session belongs to, if it is live (not ended, seen since
-- idle_since, and not past its absolute end). It counts as activity. No row: the session has ended.
UPDATE staff_sessions s SET last_seen_at = sqlc.arg(now)
FROM users u
WHERE s.token_hash = sqlc.arg(token_hash) AND u.id = s.user_id
  AND s.ended_at IS NULL
  AND s.last_seen_at > sqlc.arg(idle_since)::timestamptz
  AND s.expires_at > sqlc.arg(now)
RETURNING s.user_id, u.name;

-- name: EndStaffSession :exec
-- Sign out: the one session whose cookie was sent.
UPDATE staff_sessions SET ended_at = sqlc.arg(now)
WHERE token_hash = sqlc.arg(token_hash) AND ended_at IS NULL;

-- name: EndStaffSessionsOf :one
-- Every session one person has open: an admin's "Sign out everywhere", and losing their last
-- access (S63 answers 2). It closes every row still open, but counts only the ones that were
-- really live, by TouchStaffSession's own rules (seen since idle_since, not past their absolute
-- end), so the page says how many browsers were signed in. A session that died of the 30-minute
-- or the 12-hour limit is never marked ended_at -- tidying those rows is S64 -- and counting them
-- told an admin "171 browsers" for someone signed in nowhere (test report 2, F-1).
WITH ended AS (
    UPDATE staff_sessions SET ended_at = sqlc.arg(now)
    WHERE user_id = sqlc.arg(user_id) AND ended_at IS NULL
    RETURNING last_seen_at, expires_at
)
SELECT count(*) FROM ended
WHERE last_seen_at > sqlc.arg(idle_since)::timestamptz AND expires_at > sqlc.arg(now);

-- name: HasAnyAccess :one
-- Whether the person can still reach anything: a membership of any trust, or being one of
-- Preopsis's platform admins, who belong to no trust (A-21). Removing their last access ends
-- every session they have (S63 answers 2).
SELECT EXISTS (
    SELECT 1 FROM memberships m WHERE m.user_id = sqlc.arg(person)::uuid
    UNION ALL
    SELECT 1 FROM platform_admins p WHERE p.user_id = sqlc.arg(person)::uuid
);
