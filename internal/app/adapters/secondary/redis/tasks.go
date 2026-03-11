package redis

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
)

// getCurrentVersion возвращает текущую версию индекса.
// Если ключ отсутствует (found=false) — возвращает 0, это нормальное начальное состояние.
func (c *Cache) getCurrentVersion(ctx context.Context, teamID uuid.UUID, status valobjects.TaskStatus) (int64, error) {
	ver, _, err := c.client.GetInt(ctx, versionKey(teamID, status))
	return ver, err
}

func (c *Cache) GetTask(ctx context.Context, taskID uuid.UUID) (*domain.Task, bool, error) {
	data, err := c.client.Get(ctx, taskKey(taskID))
	if err != nil {
		return nil, false, fmt.Errorf("redis GetTask: %w", err)
	}
	if data == nil {
		return nil, false, nil // cache miss
	}

	var dto taskDTO
	if err = json.Unmarshal(data, &dto); err != nil {
		return nil, false, fmt.Errorf("redis GetTask unmarshal: %w", err)
	}
	return toDomain(dto), true, nil
}

func (c *Cache) SetTask(ctx context.Context, task *domain.Task) error {
	data, err := json.Marshal(toDTO(task))
	if err != nil {
		return fmt.Errorf("redis SetTask marshal: %w", err)
	}
	return c.client.Set(ctx, taskKey(task.ID()), data, ttl)
}

func (c *Cache) DeleteTask(ctx context.Context, taskID uuid.UUID) error {
	return c.client.Del(ctx, taskKey(taskID))
}

// GetTasks возвращает задачи по списку ID.
// Второй возвращаемый срез — ID которых не оказалось в кэше (partial miss).
func (c *Cache) GetTasks(ctx context.Context, ids []uuid.UUID) ([]*domain.Task, []uuid.UUID, error) {
	if len(ids) == 0 {
		return nil, nil, nil
	}

	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = taskKey(id)
	}

	data, err := c.client.MGet(ctx, keys...)
	if err != nil {
		return nil, nil, fmt.Errorf("redis GetTasks: %w", err)
	}

	tasks := make([]*domain.Task, 0, len(ids))
	missed := make([]uuid.UUID, 0, len(ids)) // cap=len(ids) worst case

	for i, raw := range data {
		if raw == nil {
			missed = append(missed, ids[i])
			continue
		}
		var dto taskDTO
		if err := json.Unmarshal(raw, &dto); err != nil {
			return nil, nil, fmt.Errorf("redis GetTasks unmarshal id=%s: %w", ids[i], err)
		}
		tasks = append(tasks, toDomain(dto))
	}

	return tasks, missed, nil
}
