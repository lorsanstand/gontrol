-- name: GetUserByID :one
SELECT id, username, is_admin, created_at FROM Users
WHERE id = $1;

-- name: GetUserByUsername :one
SELECT id, username, password_hash, is_admin, created_at
FROM Users
WHERE username = $1;

-- name: GetUsers :many
SELECT id, username, is_admin, created_at FROM Users
    ORDER BY id
        LIMIT $1 OFFSET $2;

-- name: DeleteUserByID :execresult
DELETE FROM Users
    WHERE id=$1;

-- name: AddUser :one
INSERT INTO Users(id, username, is_admin, password_hash)
    VALUES ($1, $2, $3, $4)
        RETURNING id, username, is_admin, created_at;