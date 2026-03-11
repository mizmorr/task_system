package tasks

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

type Database interface {
	GetTasksConnection(ctx context.Context) (Connection, error)
}

type Connection interface {
	StartTasksTransaction(ctx context.Context) (Connection, common.Finalizer, error)
	Close()

	// Tasks CRUD
	CreateTask(ctx context.Context, task *domain.Task) error
	GetTaskByID(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	UpdateTask(ctx context.Context, task *domain.Task) error
	DeleteTask(ctx context.Context, id uuid.UUID) error
	GetTasksByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.Task, error)
	// Tasks list — count вызывается внутри, возвращает Paginated или NotFound
	ListTasks(ctx context.Context, teamID uuid.UUID, f filters.ListTasksFilter) (common.Paginated[[]*domain.Task], error)

	// History — count вызывается внутри
	CreateTaskHistory(ctx context.Context, h *domain.TaskHistory) error
	ListTaskHistory(ctx context.Context, taskID uuid.UUID, f filters.TaskHistoryFilters) (common.Paginated[[]*domain.TaskHistory], error)
}
