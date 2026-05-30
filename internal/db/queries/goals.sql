-- name: CreateGoal :one
INSERT INTO goals (user_id, title, description, period)
VALUES (?, ?, ?, ?)
RETURNING id, user_id, title, description, period, is_active, created_at;

-- name: GetGoal :one
SELECT id, user_id, title, description, period, is_active, created_at
FROM goals
WHERE id = ?;

-- name: ListGoalsForUser :many
SELECT id, user_id, title, description, period, is_active, created_at
FROM goals
WHERE user_id = ? AND period = ? AND is_active = TRUE
ORDER BY created_at DESC;

-- name: UpdateGoal :one
UPDATE goals
SET title = ?, description = ?, period = ?
WHERE id = ? AND user_id = ?
RETURNING id, user_id, title, description, period, is_active, created_at;

-- name: DeactivateGoal :exec
UPDATE goals
SET is_active = FALSE
WHERE id = ? AND user_id = ?;

-- name: CompleteGoal :exec
INSERT INTO goal_completions (goal_id, user_id, period_key)
VALUES (?, ?, ?)
ON CONFLICT(goal_id, user_id, period_key) DO NOTHING;

-- name: UncompleteGoal :exec
DELETE FROM goal_completions
WHERE goal_id = ? AND user_id = ? AND period_key = ?;

-- name: ListGoalCompletionsForUser :many
SELECT id, goal_id, user_id, period_key, completed_at
FROM goal_completions
WHERE user_id = ? AND period_key = ?;
