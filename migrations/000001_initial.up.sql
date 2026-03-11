-- =================================
-- USERS
-- =================================
CREATE TABLE users (
    id            VARCHAR(36) PRIMARY KEY,
    email         VARCHAR(255) NOT NULL UNIQUE,
    name          VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) COMMENT = 'Пользователи системы';

-- =================================
-- TEAMS
-- =================================
CREATE TABLE teams (
    id          VARCHAR(36) PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    created_by  VARCHAR(36) NOT NULL,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    CONSTRAINT fk_teams_created_by
        FOREIGN KEY (created_by) REFERENCES users(id)
        ON DELETE CASCADE
) COMMENT = 'Команды пользователей';

-- =================================
-- TEAM MEMBERS (M:N)
-- =================================
CREATE TABLE team_members (
    user_id   VARCHAR(36) NOT NULL,
    team_id   VARCHAR(36) NOT NULL,
    role      ENUM('member','manager','admin') DEFAULT 'member',
    joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (user_id, team_id),

    CONSTRAINT fk_team_members_user
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_team_members_team
        FOREIGN KEY (team_id) REFERENCES teams(id)
        ON DELETE CASCADE
) COMMENT = 'Связь пользователей и команд';

-- =================================
-- TASKS
-- =================================
CREATE TABLE tasks (
    id          VARCHAR(36) PRIMARY KEY,
    title       VARCHAR(255) NOT NULL,
    description TEXT,

    status   ENUM('todo','in_progress','review','done') DEFAULT 'todo',
    priority ENUM('low','medium','high','critical')     DEFAULT 'medium',

    team_id     VARCHAR(36) NOT NULL,
    assignee_id VARCHAR(36),
    created_by  VARCHAR(36) NOT NULL,

    due_date   DATE,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    CONSTRAINT fk_tasks_team
        FOREIGN KEY (team_id) REFERENCES teams(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_tasks_assignee
        FOREIGN KEY (assignee_id) REFERENCES users(id)
        ON DELETE SET NULL,

    CONSTRAINT fk_tasks_creator
        FOREIGN KEY (created_by) REFERENCES users(id)
        ON DELETE CASCADE
) COMMENT = 'Задачи';

-- =================================
-- TASK HISTORY (аудит изменений задач)
-- =================================
CREATE TABLE task_history (
    id         VARCHAR(36) PRIMARY KEY,
    task_id    VARCHAR(36) NOT NULL,
    changed_by VARCHAR(36) NOT NULL,

    field_name VARCHAR(64)  NOT NULL,
    old_value  VARCHAR(512),
    new_value  VARCHAR(512),

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_task_history_task
        FOREIGN KEY (task_id) REFERENCES tasks(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_task_history_user
        FOREIGN KEY (changed_by) REFERENCES users(id)
        ON DELETE CASCADE
) COMMENT = 'История изменений задач';

-- =================================
-- TASK COMMENTS
-- =================================
CREATE TABLE task_comments (
    id         VARCHAR(36) PRIMARY KEY,
    task_id    VARCHAR(36) NOT NULL,
    user_id    VARCHAR(36) NOT NULL,
    comment    TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    CONSTRAINT fk_task_comments_task
        FOREIGN KEY (task_id) REFERENCES tasks(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_task_comments_user
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON DELETE CASCADE
) COMMENT = 'Комментарии к задачам';

-- =================================
-- INDEXES
-- =================================
CREATE INDEX idx_tasks_team        ON tasks(team_id);
CREATE INDEX idx_tasks_assignee    ON tasks(assignee_id);
CREATE INDEX idx_tasks_created_by  ON tasks(created_by);
CREATE INDEX idx_tasks_due_date    ON tasks(due_date);
CREATE INDEX idx_tasks_team_status ON tasks(team_id, status);

CREATE INDEX idx_teams_created_by  ON teams(created_by);

CREATE INDEX idx_comments_task     ON task_comments(task_id);

CREATE INDEX idx_history_task      ON task_history(task_id);
CREATE INDEX idx_history_user      ON task_history(changed_by);
CREATE INDEX idx_history_created   ON task_history(created_at);