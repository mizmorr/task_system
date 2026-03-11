package mysql

import (
	"context"
	"database/sql"
	"strings"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/converters"
	"github.com/mizmorr/task_system/internal/app/adapters/secondary/mysql/gen"
	"github.com/mizmorr/task_system/internal/app/application/usecases/tasks"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
	"github.com/mizmorr/task_system/internal/pkg/common"
	"github.com/mizmorr/task_system/internal/pkg/sqlit"
)

func (db *Database) GetTasksConnection(ctx context.Context) (tasks.Connection, error) {
	return db.conn.getConnection(ctx)
}

func (c *connector) StartTasksTransaction(ctx context.Context) (tasks.Connection, common.Finalizer, error) {
	return c.startTransaction(ctx)
}

var _ tasks.Connection = (*connector)(nil)

func (c *connector) CreateTask(ctx context.Context, task *domain.Task) error {
	if err := c.queries().CreateTask(ctx, converters.TaskToCreateParams(task)); err != nil {
		return c.taskErrorMapper(err)
	}
	return nil
}

func (c *connector) GetTaskByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	row, err := c.queries().GetTaskByID(ctx, id.String())
	if err != nil {
		return nil, c.taskErrorMapper(err)
	}
	task, err := converters.TaskFromGen(row)
	if err != nil {
		return nil, c.taskErrorMapper(err)
	}
	return task, nil
}

func (c *connector) UpdateTask(ctx context.Context, task *domain.Task) error {
	if err := c.queries().UpdateTask(ctx, converters.TaskToUpdateParams(task)); err != nil {
		return c.taskErrorMapper(err)
	}
	return nil
}

func (c *connector) DeleteTask(ctx context.Context, id uuid.UUID) error {
	if err := c.queries().DeleteTask(ctx, id.String()); err != nil {
		return c.taskErrorMapper(err)
	}
	return nil
}

// ── Tasks list ────────────────────────────────────────────────

// listTasksWhere — единственное место где строится WHERE clause.
// Строки захардкожены в коде, значения только через ? — injection невозможен.
func listTasksWhere(teamID uuid.UUID, f filters.ListTasksFilter) (where string, args []any) {
	where = "team_id = ?"
	args = []any{teamID.String()}

	if f.Status != nil {
		where += " AND status = ?"
		args = append(args, string(*f.Status))
	}
	if f.AssigneeID != nil {
		where += " AND assignee_id = ?"
		args = append(args, f.AssigneeID.String())
	}
	return where, args
}

func (c *connector) countTasks(ctx context.Context, teamID uuid.UUID, f filters.ListTasksFilter) (int64, error) {
	where, args := listTasksWhere(teamID, f)
	//nolint:gosec // where строится только из захардкоженных констант выше
	var total int64
	err := c.con.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks WHERE "+where, args...).Scan(&total)
	if err != nil {
		return 0, c.taskErrorMapper(err)
	}
	return total, nil
}

func scanTask(rows *sql.Rows) (*domain.Task, error) {
	var row gen.Task
	if err := rows.Scan(
		&row.ID, &row.Title, &row.Description, &row.Status, &row.Priority,
		&row.TeamID, &row.AssigneeID, &row.CreatedBy, &row.DueDate,
		&row.CreatedAt, &row.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return converters.TaskFromGen(row)
}

func (c *connector) ListTasks(
	ctx context.Context,
	teamID uuid.UUID,
	f filters.ListTasksFilter,
) (common.Paginated[[]*domain.Task], error) {
	var dummy common.Paginated[[]*domain.Task]

	total, err := c.countTasks(ctx, teamID, f)
	if err != nil {
		return dummy, err
	}
	if total == 0 {
		return dummy, domainerrors.New(domainerrors.CodeNotFound, "tasks not found")
	}

	where, args := listTasksWhere(teamID, f)
	args = append(args, f.Limit, f.Offset)

	//nolint:gosec // where строится только из захардкоженных констант выше
	rows, err := c.con.QueryContext(ctx, `
		SELECT id, title, description, status, priority,
		       team_id, assignee_id, created_by, due_date,
		       created_at, updated_at
		FROM tasks
		WHERE `+where+`
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return dummy, c.taskErrorMapper(err)
	}

	var result []*domain.Task
	for task, err := range sqlit.Rows(rows, scanTask) {
		if err != nil {
			return dummy, c.taskErrorMapper(err)
		}
		result = append(result, task)
	}

	return common.NewPaginated(result, total, f.Limit, f.Offset), nil
}

// ── History ───────────────────────────────────────────────────

func (c *connector) CreateTaskHistory(ctx context.Context, h *domain.TaskHistory) error {
	if err := c.queries().CreateTaskHistory(ctx, converters.TaskHistoryToCreateParams(h)); err != nil {
		return c.historyErrorMapper(err)
	}
	return nil
}

func (c *connector) ListTaskHistory(
	ctx context.Context,
	taskID uuid.UUID,
	f filters.TaskHistoryFilters,
) (common.Paginated[[]*domain.TaskHistory], error) {
	var dummy common.Paginated[[]*domain.TaskHistory]
	total, err := c.queries().CountTaskHistory(ctx, taskID.String())
	if err != nil {
		return dummy, c.historyErrorMapper(err)
	}
	if total == 0 {
		return dummy, domainerrors.New(domainerrors.CodeNotFound, "task history not found")
	}

	genRows, err := c.queries().ListTaskHistory(ctx, gen.ListTaskHistoryParams{
		TaskID: taskID.String(),
		Limit:  f.Limit,
		Offset: f.Offset,
	})
	if err != nil {
		return dummy, c.historyErrorMapper(err)
	}

	result, err := sqlit.Collect(sqlit.Slice(genRows, converters.TaskHistoryFromGenRow))
	if err != nil {
		return dummy, c.historyErrorMapper(err)
	}

	return common.NewPaginated(result, total, f.Limit, f.Offset), nil
}

func (c *connector) GetTasksByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.Task, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	placeholders := strings.Repeat("?,", len(ids))
	placeholders = placeholders[:len(placeholders)-1] // убираем trailing comma

	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id.String()
	}

	//nolint:gosec // placeholders строятся только из ?, значения через args
	rows, err := c.con.QueryContext(ctx, `
        SELECT id, title, description, status, priority,
               team_id, assignee_id, created_by, due_date,
               created_at, updated_at
        FROM tasks
        WHERE id IN (`+placeholders+`)`,
		args...,
	)
	if err != nil {
		return nil, c.taskErrorMapper(err)
	}

	var result []*domain.Task
	for task, err := range sqlit.Rows(rows, scanTask) {
		if err != nil {
			return nil, c.taskErrorMapper(err)
		}
		result = append(result, task)
	}
	return result, nil
}

// ── Error mappers ─────────────────────────────────────────────

func (c *connector) taskErrorMapper(err error) error {
	return fromSQL(err, "task", c.log)
}

func (c *connector) historyErrorMapper(err error) error {
	return fromSQL(err, "task_history", c.log)
}
