-- name: CreateTask :exec
INSERT INTO tasks (id, title, description, status, priority, team_id, assignee_id, created_by, due_date)
    VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetTaskByID :one
SELECT
    id,
    title,
    description,
    status,
    priority,
    team_id,
    assignee_id,
    created_by,
    due_date,
    created_at,
    updated_at
FROM
    tasks
WHERE
    id = ?;

-- name: UpdateTask :exec
UPDATE
    tasks
SET
    title = ?,
    description = ?,
    status = ?,
    priority = ?,
    assignee_id = ?,
    due_date = ?
WHERE
    id = ?;

-- name: DeleteTask :exec
DELETE FROM tasks
WHERE id = ?;

-- Эксклюзивный lock на задачу при assign внутри транзакции.
-- Гарантирует что concurrent exclude не снимет назначение
-- между проверкой членства и записью assignee_id.
-- name: GetTaskForUpdate :one
SELECT
    id,
    title,
    description,
    status,
    priority,
    team_id,
    assignee_id,
    created_by,
    due_date,
    created_at,
    updated_at
FROM
    tasks
WHERE
    id = ?
FOR UPDATE;

-- name: UnassignTask :exec
UPDATE
    tasks
SET
    assignee_id = NULL
WHERE
    id = ?;

-- name: UnassignTasksInTeam :exec
UPDATE
    tasks
SET
    assignee_id = NULL
WHERE
    team_id = ?
    AND assignee_id = ?;

