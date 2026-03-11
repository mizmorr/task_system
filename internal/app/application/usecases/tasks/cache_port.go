package tasks

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
)

// Cache — порт кэша задач.
//
// Два уровня хранения:
//   - Индексы:  team:{teamID}:status:{status} → []uuid.UUID
//   - Объекты:  task:{taskID}                 → *domain.Task
//
// Инвалидация при мутации задачи — точечная (O(1)):
// удалить ID из старого индекса, добавить в новый, обновить объект.
type Cache interface {
	// ── Индексы ──────────────────────────────────────────────

	// GetStatusIndex возвращает список ID задач команды с данным статусом.
	// found=false — cache miss.
	GetStatusIndex(
		ctx context.Context,
		teamID uuid.UUID,
		status valobjects.TaskStatus,
	) (ids []uuid.UUID, found bool, err error)

	// SetStatusIndex сохраняет список ID задач для индекса team+status.
	SetStatusIndex(
		ctx context.Context,
		teamID uuid.UUID,
		status valobjects.TaskStatus,
		ids []uuid.UUID,
	) error

	// MoveTaskInIndex перекладывает taskID из индекса oldStatus в newStatus
	MoveTaskInIndex(
		ctx context.Context,
		teamID uuid.UUID,
		taskID uuid.UUID,
		task *domain.Task, // ← добавить параметр
		oldStatus valobjects.TaskStatus,
		newStatus valobjects.TaskStatus,
	) error

	// RemoveFromIndex удаляет taskID из индекса team+status.
	// Используется при удалении задачи.
	RemoveFromIndex(
		ctx context.Context,
		teamID uuid.UUID,
		taskID uuid.UUID,
		status valobjects.TaskStatus,
	) error

	// ── Объекты ──────────────────────────────────────────────

	// GetTask возвращает закэшированную задачу по ID.
	// found=false — cache miss.
	GetTask(ctx context.Context, taskID uuid.UUID) (task *domain.Task, found bool, err error)

	// GetTasks возвращает задачи по списку ID.
	GetTasks(ctx context.Context, ids []uuid.UUID) ([]*domain.Task, []uuid.UUID, error)

	// SetTask сохраняет задачу в кэш.
	SetTask(ctx context.Context, task *domain.Task) error

	// DeleteTask удаляет задачу из кэша объектов.
	DeleteTask(ctx context.Context, taskID uuid.UUID) error
}
