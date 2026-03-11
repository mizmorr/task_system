package tasks

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/application/authz"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

type UpdateTaskInput struct {
	Title        *string
	Description  *string
	Priority     *valobjects.TaskPriority
	AssigneeID   *uuid.UUID // не nil → назначить
	UnassignID   bool       // true → снять назначение
	DueDate      *time.Time // не nil → установить
	ClearDueDate bool       // true → очистить
}

type UseCase struct {
	db    Database
	authz authz.Authorizer
	cache Cache
	log   *slog.Logger
}

func NewUseCase(db Database, authz authz.Authorizer, log *slog.Logger) *UseCase {
	//nolint:exhaustruct
	return &UseCase{db: db, authz: authz, log: log}
}

func (uc *UseCase) WithCache(c Cache) *UseCase {
	uc.cache = c
	return uc
}

// ── CreateTask ────────────────────────────────────────────────

func (uc *UseCase) CreateTask(
	ctx context.Context,
	caller common.Caller,
	title string,
	description string,
	priority valobjects.TaskPriority,
	teamID uuid.UUID,
	dueDate *time.Time,
	assigneeID *uuid.UUID,
) (*domain.Task, error) {
	if err := uc.authz.RequireTeamRole(ctx, caller.UserID, teamID, valobjects.TeamRoleMember); err != nil {
		return nil, err
	}

	task, err := domain.NewTask(title, description, priority, teamID, caller.UserID, dueDate)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInvalidArgument, "create task", err)
	}

	if assigneeID != nil {
		if err := uc.authz.RequireTeamRole(ctx, *assigneeID, teamID, valobjects.TeamRoleMember); err != nil {
			return nil, domainerrors.New(domainerrors.CodeInvalidArgument, "assignee is not a member of the task's team")
		}
		task.Assign(*assigneeID)
	}

	conn, err := uc.db.GetTasksConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()
	conn, f, err := conn.StartTasksTransaction(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "start transaction", err)
	}
	defer func() {
		if _, err := f.Rollback(); err != nil {
			uc.log.WarnContext(ctx, "transaction rollback failed", slog.String("error", err.Error()))
		}
	}()

	if err := conn.CreateTask(ctx, task); err != nil {
		return nil, err
	}
	if _, err := f.Commit(ctx); err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "commit", err)
	}
	uc.updateCache(ctx, task, nil)
	return task, nil
}

// ── GetTask ───────────────────────────────────────────────────

func (uc *UseCase) GetTask(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	if uc.cache != nil {
		task, found, err := uc.cache.GetTask(ctx, id)
		if err != nil {
			uc.log.WarnContext(ctx, "cache GetTask failed", slog.String("error", err.Error()))
		}
		if found {
			return task, nil
		}
	}

	conn, err := uc.db.GetTasksConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	task, err := conn.GetTaskByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if uc.cache != nil {
		if err := uc.cache.SetTask(ctx, task); err != nil {
			uc.log.WarnContext(ctx, "cache SetTask failed", slog.String("error", err.Error()))
		}
	}
	return task, nil
}

// ── ListTasks ─────────────────────────────────────────────────

func (uc *UseCase) ListTasks(
	ctx context.Context,
	caller common.Caller,
	teamID uuid.UUID,
	f filters.ListTasksFilter,
) (common.Paginated[[]*domain.Task], error) {
	var dummy common.Paginated[[]*domain.Task]

	if err := uc.authz.RequireTeamRole(ctx, caller.UserID, teamID, valobjects.TeamRoleMember); err != nil {
		return dummy, err
	}

	if uc.cache != nil && f.Status != nil {
		ids, found, err := uc.cache.GetStatusIndex(ctx, teamID, *f.Status)
		if err == nil && found && len(ids) > 0 {
			total := int64(len(ids))
			start, end := common.PageSlice(ids, f.Limit, f.Offset)
			pageIDs := ids[start:end]

			cached, missed, err := uc.cache.GetTasks(ctx, pageIDs)
			if err == nil {
				if len(missed) == 0 {
					return common.NewPaginated(cached, total, f.Limit, f.Offset), nil
				}
				conn, err := uc.db.GetTasksConnection(ctx)
				if err != nil {
					return dummy, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
				}
				defer conn.Close()

				fromDB, err := conn.GetTasksByIDs(ctx, missed)
				if err != nil {
					return dummy, err
				}
				go func() {
					for _, t := range fromDB {
						_ = uc.cache.SetTask(context.WithoutCancel(ctx), t)
					}
				}()
				return common.NewPaginated(append(cached, fromDB...), total, f.Limit, f.Offset), nil
			}
		}
	}

	conn, err := uc.db.GetTasksConnection(ctx)
	if err != nil {
		return dummy, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()

	result, err := conn.ListTasks(ctx, teamID, f)
	if err != nil {
		return dummy, err
	}
	if uc.cache != nil && f.Status != nil {
		go uc.warmStatusIndex(context.WithoutCancel(ctx), teamID, *f.Status, result.Items)
	}
	return result, nil
}

// ── UpdateTask ────────────────────────────────────────────────

// UpdateTask атомарно применяет все переданные изменения задачи в одной транзакции.
func (uc *UseCase) UpdateTask(
	ctx context.Context,
	caller common.Caller,
	taskID uuid.UUID,
	title *string,
	description *string,
	priority *valobjects.TaskPriority,
	assigneeID *uuid.UUID,
	unassign bool,
	dueDate *time.Time,
	clearDueDate bool,
) (*domain.Task, error) {
	conn, err := uc.db.GetTasksConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()
	conn, f, err := conn.StartTasksTransaction(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "start transaction", err)
	}
	defer func() {
		if _, err := f.Rollback(); err != nil {
			uc.log.WarnContext(ctx, "transaction rollback failed", slog.String("error", err.Error()))
		}
	}()

	task, err := conn.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if err := uc.authz.RequireOwnerOrRole(ctx, caller.UserID, task.CreatedBy(), task.TeamID(), valobjects.TeamRoleManager); err != nil {
		return nil, err
	}

	var history []*domain.TaskHistory

	if title != nil {
		old := task.Title()
		if err := task.UpdateTitle(*title); err != nil {
			return nil, domainerrors.Wrap(domainerrors.CodeInvalidArgument, "update title", err)
		}
		history = append(history, domain.NewTaskHistory(taskID, caller.UserID, "title", old, *title))
	}
	if description != nil {
		old := task.Description()
		task.UpdateDescription(*description)
		history = append(history, domain.NewTaskHistory(taskID, caller.UserID, "description", old, *description))
	}
	if priority != nil {
		old := task.Priority()
		task.UpdatePriority(*priority)
		history = append(history, domain.NewTaskHistory(taskID, caller.UserID, "priority", old.String(), priority.String()))
	}
	if unassign {
		old := common.NullableUUIDToStr(task.AssigneeID())
		task.Unassign()
		history = append(history, domain.NewTaskHistory(taskID, caller.UserID, "assignee_id", old, ""))
	} else if assigneeID != nil {
		if err := uc.authz.RequireTeamRole(ctx, *assigneeID, task.TeamID(), valobjects.TeamRoleMember); err != nil {
			return nil, domainerrors.New(domainerrors.CodeInvalidArgument, "assignee is not a member of the task's team")
		}
		old := common.NullableUUIDToStr(task.AssigneeID())
		task.Assign(*assigneeID)
		history = append(history, domain.NewTaskHistory(taskID, caller.UserID, "assignee_id", old, assigneeID.String()))
	}
	if clearDueDate {
		old := common.NullableTimeToStr(task.DueDate())
		task.UpdateDueDate(nil)
		history = append(history, domain.NewTaskHistory(taskID, caller.UserID, "due_date", old, ""))
	} else if dueDate != nil {
		old := common.NullableTimeToStr(task.DueDate())
		task.UpdateDueDate(dueDate)
		history = append(history, domain.NewTaskHistory(taskID, caller.UserID, "due_date", old, common.NullableTimeToStr(dueDate)))
	}

	if err := conn.UpdateTask(ctx, task); err != nil {
		return nil, err
	}
	for _, h := range history {
		if err := conn.CreateTaskHistory(ctx, h); err != nil {
			return nil, err
		}
	}
	if _, err := f.Commit(ctx); err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "commit", err)
	}
	uc.updateCache(ctx, task, nil)
	return task, nil
}

// ── ChangeStatus ──────────────────────────────────────────────

func (uc *UseCase) ChangeStatus(ctx context.Context, caller common.Caller, taskID uuid.UUID, next valobjects.TaskStatus) (*domain.Task, error) {
	conn, err := uc.db.GetTasksConnection(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()
	conn, f, err := conn.StartTasksTransaction(ctx)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "start transaction", err)
	}
	defer func() {
		if _, err := f.Rollback(); err != nil {
			uc.log.WarnContext(ctx, "transaction rollback failed", slog.String("error", err.Error()))
		}
	}()

	task, err := conn.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := uc.authz.RequireOwnerOrRole(ctx, caller.UserID, task.CreatedBy(), task.TeamID(), valobjects.TeamRoleMember); err != nil {
		return nil, err
	}

	old := task.Status()
	if err := task.TransitionTo(next); err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeConflict, "invalid status transition", err)
	}
	if err := conn.UpdateTask(ctx, task); err != nil {
		return nil, err
	}
	h := domain.NewTaskHistory(taskID, caller.UserID, "status", old.String(), next.String())
	if err := conn.CreateTaskHistory(ctx, h); err != nil {
		return nil, err
	}
	if _, err := f.Commit(ctx); err != nil {
		return nil, domainerrors.Wrap(domainerrors.CodeInternal, "commit", err)
	}
	uc.updateCache(ctx, task, &old)
	return task, nil
}

// ── DeleteTask ────────────────────────────────────────────────

func (uc *UseCase) DeleteTask(ctx context.Context, caller common.Caller, id uuid.UUID) error {
	conn, err := uc.db.GetTasksConnection(ctx)
	if err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()
	conn, f, err := conn.StartTasksTransaction(ctx)
	if err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "start transaction", err)
	}
	defer func() {
		if _, err := f.Rollback(); err != nil {
			uc.log.WarnContext(ctx, "transaction rollback failed", slog.String("error", err.Error()))
		}
	}()

	task, err := conn.GetTaskByID(ctx, id)
	if err != nil {
		return err
	}
	if err := uc.authz.RequireOwnerOrRole(ctx, caller.UserID, task.CreatedBy(), task.TeamID(), valobjects.TeamRoleManager); err != nil {
		return err
	}
	if err := conn.DeleteTask(ctx, id); err != nil {
		return err
	}
	if _, err := f.Commit(ctx); err != nil {
		return domainerrors.Wrap(domainerrors.CodeInternal, "commit", err)
	}
	uc.deleteFromCache(ctx, task)
	return nil
}

// ── ListTaskHistory ───────────────────────────────────────────

func (uc *UseCase) ListTaskHistory(
	ctx context.Context,
	taskID uuid.UUID,
	f filters.TaskHistoryFilters,
) (common.Paginated[[]*domain.TaskHistory], error) {
	conn, err := uc.db.GetTasksConnection(ctx)
	if err != nil {
		return common.Paginated[[]*domain.TaskHistory]{}, domainerrors.Wrap(domainerrors.CodeInternal, "get connection", err)
	}
	defer conn.Close()
	return conn.ListTaskHistory(ctx, taskID, f)
}

// ── helpers ───────────────────────────────────────────────────

func (uc *UseCase) warmStatusIndex(ctx context.Context, teamID uuid.UUID, status valobjects.TaskStatus, tasks []*domain.Task) {
	ids := make([]uuid.UUID, len(tasks))
	for i, t := range tasks {
		ids[i] = t.ID()
		_ = uc.cache.SetTask(ctx, t)
	}
	_ = uc.cache.SetStatusIndex(ctx, teamID, status, ids)
}

func (uc *UseCase) deleteFromCache(ctx context.Context, task *domain.Task) {
	if uc.cache == nil {
		return
	}
	if err := uc.cache.RemoveFromIndex(ctx, task.TeamID(), task.ID(), task.Status()); err != nil {
		uc.log.WarnContext(ctx, "cache RemoveFromIndex failed", slog.String("error", err.Error()))
	}
	if err := uc.cache.DeleteTask(ctx, task.ID()); err != nil {
		uc.log.WarnContext(ctx, "cache DeleteTask failed", slog.String("error", err.Error()))
	}
}

func (uc *UseCase) updateCache(ctx context.Context, task *domain.Task, oldStatus *valobjects.TaskStatus) {
	if uc.cache == nil {
		return
	}
	if err := uc.cache.SetTask(ctx, task); err != nil {
		uc.log.WarnContext(ctx, "cache SetTask failed", slog.String("error", err.Error()))
	}
	if oldStatus != nil && *oldStatus != task.Status() {
		if err := uc.cache.MoveTaskInIndex(ctx, task.TeamID(), task.ID(), task, *oldStatus, task.Status()); err != nil {
			uc.log.WarnContext(ctx, "cache MoveTaskInIndex failed", slog.String("error", err.Error()))
		}
	}
}
