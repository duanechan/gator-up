-- name: CreateUser :one
INSERT INTO users (name)
VALUES ($1)
RETURNING *;

-- name: GetUser :one
SELECT id, name FROM users
WHERE name = $1;

-- name: DeleteAll :exec
DELETE FROM users;

-- name: GetUsers :many
SELECT id, name FROM users;