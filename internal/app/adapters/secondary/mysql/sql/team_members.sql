-- name: AddTeamMember :exec
INSERT INTO team_members (user_id, team_id, role)
    VALUES (?, ?, ?)
    ON DUPLICATE KEY UPDATE role = VALUES(role);

-- name: GetTeamMember :one
SELECT
    user_id,
    team_id,
    ROLE,
    joined_at
FROM
    team_members
WHERE
    user_id = ?
    AND team_id = ?;

-- name: ListTeamMembers :many
SELECT
    user_id,
    team_id,
    role,
    joined_at
FROM
    team_members
WHERE
    team_id = ?
ORDER BY
    joined_at;

-- name: UpdateMemberRole :exec
UPDATE
    team_members
SET
    ROLE = ?
WHERE
    user_id = ?
    AND team_id = ?;

-- name: RemoveTeamMember :exec
DELETE FROM team_members
WHERE user_id = ?
    AND team_id = ?;
