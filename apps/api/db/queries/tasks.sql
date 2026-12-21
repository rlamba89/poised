-- An episode's tasks (plan C3, session S21; TSK-01). The handlers have checked the episode is the
-- caller's hospital's, and hold LockEpisodeStatus while they change one.

-- name: ListTasks :many
-- Oldest first. The names are NULL where nobody is named: a rule's task, an open or never
-- re-opened one.
SELECT t.id, t.title, t.team, t.created_at, creator.name AS created_by_name, t.created_by_rule,
       (t.created_by_proms IS NOT NULL)::boolean AS from_proms, -- S59: added from the PROMs results, not by a rule
       (t.created_by_step IS NOT NULL)::boolean AS from_step,   -- S61: the care pathway's own task step (S60)
       t.done_at, doer.name AS done_by_name, t.reopened_at, reopener.name AS reopened_by_name
FROM tasks t
LEFT JOIN users creator ON creator.id = t.created_by
LEFT JOIN users doer ON doer.id = t.done_by
LEFT JOIN users reopener ON reopener.id = t.reopened_by
WHERE t.episode_id = $1
ORDER BY t.created_at, t.id;

-- name: CreateTask :one
INSERT INTO tasks (episode_id, title, team, created_by) VALUES ($1, $2, $3, $4) RETURNING id;

-- name: GetTask :one
SELECT id, title, team, done_at FROM tasks WHERE id = $1 AND episode_id = $2;

-- name: CompleteTask :execrows
-- No row: it's already done.
UPDATE tasks SET done_by = $2, done_at = now() WHERE id = $1 AND done_at IS NULL;

-- name: ReopenTask :execrows
-- No row: it's already open.
UPDATE tasks SET done_by = NULL, done_at = NULL, reopened_by = $2, reopened_at = now() WHERE id = $1 AND done_at IS NOT NULL;

-- name: BumpEpisodeRevision :exec
-- A change to the episode's tasks is a change to the episode (S20's revision): another tab's
-- page is then stale, as after a status move.
UPDATE episodes SET revision = revision + 1 WHERE id = $1;

-- name: CreateRuleTask :execrows
-- A task a rule made on a send (S43), naming its rule. No row: the episode already has this rule's
-- task for this team open (the rule fired again on a later send), so it isn't added twice. The
-- same title for another team is another task (verification 1, finding 1).
INSERT INTO tasks (episode_id, title, team, created_by_rule)
SELECT sqlc.arg(episode_id), sqlc.arg(title), sqlc.arg(team), sqlc.arg(rule)::text
WHERE NOT EXISTS (SELECT 1 FROM tasks t WHERE t.episode_id = sqlc.arg(episode_id) AND t.created_by_rule = sqlc.arg(rule)::text
                  AND t.title = sqlc.arg(title) AND t.team = sqlc.arg(team) AND t.done_at IS NULL);

-- name: CreatePromsReviewTask :execrows
-- The review task a follow-up much worse than baseline needs (S59, PRM-05, answers 2): for the
-- hospital's review team, naming the follow-up form so it can never be made twice (a follow-up can
-- only be sent once, so this is a belt-and-braces guard). No row: it's already there.
INSERT INTO tasks (episode_id, title, team, created_by_proms)
VALUES (sqlc.arg(episode_id), sqlc.arg(title), sqlc.arg(team), sqlc.arg(form_id))
ON CONFLICT (created_by_proms) WHERE created_by_proms IS NOT NULL DO NOTHING;
