-- name: CreateUser :exec
INSERT INTO users (id, email, name, password_hash)
    VALUES (?, ?, ?, ?);

-- name: GetUserByID :one
SELECT
    id,
    email,
    name,
    password_hash,
    created_at,
    updated_at
FROM
    users
WHERE
    id = ?;

-- name: GetUserByEmail :one
SELECT
    id,
    email,
    name,
    password_hash,
    created_at,
    updated_at
FROM
    users
WHERE
    email = ?;

-- name: UpdateUser :exec
UPDATE
    users
SET
    name = ?,
    email = ?
WHERE
    id = ?;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = ?;

