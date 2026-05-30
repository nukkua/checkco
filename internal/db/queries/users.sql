-- name: CreateUser :one
INSERT INTO users (email, password_hash, display_name)
VALUES (?, ?, ?)
RETURNING id, email, password_hash, display_name, created_at;

-- name: GetUserByID :one
SELECT id, email, password_hash, display_name, created_at
FROM users
WHERE id = ?;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, display_name, created_at
FROM users
WHERE email = ?;
