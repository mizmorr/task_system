-- name: CreateTaskHistory :exec
INSERT INTO task_history (id, task_id, changed_by, field_name, old_value, new_value)
    VALUES (?, ?, ?, ?, ?, ?);

-- name: ListTaskHistory :many
SELECT
    th.id,
    th.task_id,
    th.changed_by,
    th.field_name,
    th.old_value,
    th.new_value,
    th.created_at,
    u.name AS changed_by_name
FROM
    task_history th
    JOIN users u ON u.id = th.changed_by
WHERE
    th.task_id = ?
ORDER BY
    th.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountTaskHistory :one
SELECT
    COUNT(*) AS total
FROM
    task_history
WHERE
    task_id = ?;

