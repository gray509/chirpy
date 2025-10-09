-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, email)
VALUES (
    gen_random_uuid(),
    NOw(),
    NOW(),
    $1
)
RETURNING *;

-- name: ResetUsersTable :exec
DELETE FROM users;