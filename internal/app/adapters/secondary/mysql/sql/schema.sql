CREATE TABLE users (
    id char(36) NOT NULL PRIMARY KEY,
    email varchar(255) NOT NULL UNIQUE,
    name varchar(255) NOT NULL,
    password_hash varchar(255) NOT NULL,
    created_at timestamp DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP) COMMENT = 'Пользователи системы';

CREATE TABLE teams (
    id char(36) NOT NULL PRIMARY KEY,
    name varchar(255) NOT NULL,
    description text,
    created_by char(36) NOT NULL,
    created_at timestamp DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_teams_created_by FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE CASCADE) COMMENT = 'Команды пользователей';

CREATE TABLE team_members (
    user_id char(36) NOT NULL,
    team_id char(36) NOT NULL,
    ROLE ENUM ('member', 'manager', 'admin') DEFAULT 'member',
    joined_at timestamp DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, team_id),
    CONSTRAINT fk_team_members_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_team_members_team FOREIGN KEY (team_id) REFERENCES teams (id) ON DELETE CASCADE) COMMENT = 'Связь пользователей и команд';

CREATE TABLE tasks (
    id char(36) NOT NULL PRIMARY KEY,
    title varchar(255) NOT NULL,
    description text,
    status ENUM ('todo', 'in_progress', 'review', 'done') DEFAULT 'todo',
    priority ENUM ('low', 'medium', 'high', 'critical') DEFAULT 'medium',
    team_id char(36) NOT NULL,
    assignee_id char(36),
    created_by char(36) NOT NULL,
    due_date date,
    created_at timestamp DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_tasks_team FOREIGN KEY (team_id) REFERENCES teams (id) ON DELETE CASCADE,
    CONSTRAINT fk_tasks_assignee FOREIGN KEY (assignee_id) REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT fk_tasks_creator FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE CASCADE) COMMENT = 'Задачи';

CREATE TABLE task_history (
    id char(36) NOT NULL PRIMARY KEY,
    task_id char(36) NOT NULL,
    changed_by char(36) NOT NULL,
    field_name varchar(64) NOT NULL,
    old_value varchar(512),
    new_value varchar(512),
    created_at timestamp DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_task_history_task FOREIGN KEY (task_id) REFERENCES tasks (id) ON DELETE CASCADE,
    CONSTRAINT fk_task_history_user FOREIGN KEY (changed_by) REFERENCES users (id) ON DELETE CASCADE) COMMENT = 'История изменений задач';

CREATE TABLE task_comments (
    id char(36) NOT NULL PRIMARY KEY,
    task_id char(36) NOT NULL,
    user_id char(36) NOT NULL,
    comment text NOT NULL,
    created_at timestamp DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_task_comments_task FOREIGN KEY (task_id) REFERENCES tasks (id) ON DELETE CASCADE,
    CONSTRAINT fk_task_comments_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE) COMMENT = 'Комментарии к задачам';



-- tasks: составной (team_id, status) покрывает ListByTeam + ListByTeamAndStatus
CREATE INDEX idx_tasks_team_status ON tasks (team_id, status);

-- tasks: составной (team_id, assignee_id) для ListByAssignee внутри команды
-- + покрывает UnassignTasksInTeam (WHERE team_id AND assignee_id)
CREATE INDEX idx_tasks_team_assignee ON tasks (team_id, assignee_id);

-- tasks: для FOR UPDATE по assignee в exclude-транзакции
-- assignee_id одиночный нужен для FK constraint check при ON DELETE SET NULL
CREATE INDEX idx_tasks_assignee ON tasks (assignee_id);

-- teams
CREATE INDEX idx_teams_created_by ON teams (created_by);

-- task_comments
CREATE INDEX idx_comments_task ON task_comments (task_id);

-- task_history: составной покрывает WHERE task_id ORDER BY created_at
CREATE INDEX idx_history_task_time ON task_history (task_id, created_at);

-- task_history: для аналитики по автору изменений
CREATE INDEX idx_history_user ON task_history (changed_by);

