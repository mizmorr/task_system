-- filepath: /home/ilyasafonov/user_project/migrations/000001_initial.down.sql
-- Rollback migration: drop all tables in reverse order

-- =================================
-- DROP INDEXES
-- =================================
DROP INDEX IF EXISTS idx_history_created   ON task_history;
DROP INDEX IF EXISTS idx_history_user      ON task_history;
DROP INDEX IF EXISTS idx_history_task      ON task_history;
DROP INDEX IF EXISTS idx_comments_task     ON task_comments;
DROP INDEX IF EXISTS idx_teams_created_by  ON teams;
DROP INDEX IF EXISTS idx_tasks_team_status ON tasks;
DROP INDEX IF EXISTS idx_tasks_due_date    ON tasks;
DROP INDEX IF EXISTS idx_tasks_created_by  ON tasks;
DROP INDEX IF EXISTS idx_tasks_assignee    ON tasks;
DROP INDEX IF EXISTS idx_tasks_team        ON tasks;

-- =================================
-- DROP TABLES (reverse order of creation)
-- =================================
DROP TABLE IF EXISTS task_comments;
DROP TABLE IF EXISTS task_history;
DROP TABLE IF EXISTS tasks;
DROP TABLE IF EXISTS team_members;
DROP TABLE IF EXISTS teams;
DROP TABLE IF EXISTS users;

-- =================================
-- DROP DATABASE
-- =================================
DROP DATABASE IF EXISTS task_tracker;