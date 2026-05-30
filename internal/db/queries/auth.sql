-- name: CreateSession :one
INSERT INTO sessions (id, user_id, expires_at)
VALUES (?, ?, ?)
RETURNING id, user_id, expires_at, created_at;

-- name: GetSession :one
SELECT sessions.id, sessions.user_id, sessions.expires_at, sessions.created_at,
       users.email, users.display_name
FROM sessions
JOIN users ON users.id = sessions.user_id
WHERE sessions.id = ?;

-- name: DeleteSession :exec
DELETE FROM sessions
WHERE id = ?;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions
WHERE expires_at <= CURRENT_TIMESTAMP;
