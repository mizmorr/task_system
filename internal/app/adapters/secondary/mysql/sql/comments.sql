-- name: CreateComment :exec
INSERT INTO task_comments (id, task_id, user_id, comment)
    VALUES (?, ?, ?, ?);

-- name: GetCommentByID :one
SELECT
    id,
    task_id,
    user_id,
    comment,
    created_at,
    updated_at
FROM
    task_comments
WHERE
    id = ?;

-- name: ListCommentsByTask :many
SELECT
    tc.id,
    tc.task_id,
    tc.user_id,
    tc.comment,
    tc.created_at,
    tc.updated_at,
    u.name AS user_name
FROM
    task_comments tc
    JOIN users u ON u.id = tc.user_id
WHERE
    tc.task_id = ?
ORDER BY
    tc.created_at ASC
LIMIT ? OFFSET ?;

-- name: UpdateComment :execrows
UPDATE
    task_comments
SET
    comment = ?,
    updated_at = ?
WHERE
    id = ?
    AND user_id = ?;

-- name: DeleteComment :execrows
DELETE FROM task_comments
WHERE id = ?
    AND user_id = ?;

-- name: CountCommentsByTask :one
SELECT
    COUNT(*) AS total
FROM
    task_comments
WHERE
    task_id = ?;

