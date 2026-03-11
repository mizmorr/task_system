-- name: CreateTeam :exec
INSERT INTO teams (id, name, description, created_by)
    VALUES (?, ?, ?, ?);

-- name: GetTeamByID :one
SELECT
    id,
    name,
    description,
    created_by,
    created_at,
    updated_at
FROM
    teams
WHERE
    id = ?;

-- name: ListTeamsByUser :many
SELECT
    t.id,
    t.name,
    t.description,
    t.created_by,
    t.created_at,
    t.updated_at
FROM
    teams t
    JOIN team_members tm ON tm.team_id = t.id
WHERE
    tm.user_id = ?
ORDER BY
    t.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountTeamsByUser :one
SELECT COUNT(*) FROM teams t
JOIN team_members tm ON tm.team_id = t.id
WHERE tm.user_id = ?;

-- name: UpdateTeam :exec
UPDATE
    teams
SET
    name = ?,
    description = ?
WHERE
    id = ?;

-- name: DeleteTeam :exec
DELETE FROM teams
WHERE id = ?;

