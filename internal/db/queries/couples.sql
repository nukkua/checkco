-- name: CreateCouple :one
INSERT INTO couples DEFAULT VALUES
RETURNING id, created_at;

-- name: AddCoupleMember :exec
INSERT INTO couple_members (couple_id, user_id, role)
VALUES (?, ?, ?);

-- name: GetCoupleForUser :one
SELECT couples.id, couples.created_at
FROM couples
JOIN couple_members ON couple_members.couple_id = couples.id
WHERE couple_members.user_id = ?;

-- name: ListCoupleMembers :many
SELECT users.id, users.email, users.display_name, couple_members.role, couple_members.joined_at
FROM couple_members
JOIN users ON users.id = couple_members.user_id
WHERE couple_members.couple_id = ?
ORDER BY couple_members.joined_at;
