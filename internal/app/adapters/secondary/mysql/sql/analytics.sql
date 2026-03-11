-- name: TeamStatsByID :one
SELECT
    t.id AS team_id,
    t.name AS team_name,
    COUNT(DISTINCT tm.user_id) AS member_count,
    COUNT(DISTINCT CASE WHEN tk.status = 'done'
            AND tk.updated_at >= DATE_SUB(NOW(), INTERVAL 7 DAY) THEN
            tk.id
        END) AS done_last_7_days
FROM
    teams t
    LEFT JOIN team_members tm ON tm.team_id = t.id
    LEFT JOIN tasks tk ON tk.team_id = t.id
WHERE
    t.id = ?
GROUP BY
    t.id,
    t.name;

-- name: TopCreatorsByTeam :many
SELECT
    user_id,
    user_name,
    tasks_created,
    rn
FROM (
    SELECT
        u.id AS user_id,
        u.name AS user_name,
        COUNT(tk.id) AS tasks_created,
        ROW_NUMBER() OVER (ORDER BY COUNT(tk.id) DESC) AS rn
    FROM
        tasks tk
        JOIN users u ON u.id = tk.created_by
    WHERE
        tk.team_id = ?
        AND tk.created_at >= DATE_SUB(NOW(), INTERVAL 1 MONTH)
    GROUP BY
        u.id,
        u.name) ranked
WHERE
    rn <= 3
ORDER BY
    rn;

-- name: TasksWithInvalidAssignee :many
SELECT
    tk.id AS task_id,
    tk.title AS task_title,
    tk.team_id,
    tk.assignee_id,
    u.name AS assignee_name,
    t.name AS team_name
FROM
    tasks tk
    JOIN users u ON u.id = tk.assignee_id
    JOIN teams t ON t.id = tk.team_id
WHERE
    tk.assignee_id IS NOT NULL
    AND NOT EXISTS (
        SELECT
            1
        FROM
            team_members tm
        WHERE
            tm.user_id = tk.assignee_id
            AND tm.team_id = tk.team_id);

