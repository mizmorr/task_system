package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"slices"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
)

func (c *Cache) GetStatusIndex(
	ctx context.Context,
	teamID uuid.UUID,
	status valobjects.TaskStatus,
) ([]uuid.UUID, bool, error) {
	ver, err := c.getCurrentVersion(ctx, teamID, status)
	if err != nil {
		return nil, false, fmt.Errorf("redis GetStatusIndex version: %w", err)
	}

	data, err := c.client.Get(ctx, versionedIndexKey(teamID, status, ver))
	if err != nil {
		return nil, false, fmt.Errorf("redis GetStatusIndex: %w", err)
	}
	if data == nil {
		return nil, false, nil // cache miss
	}

	var ids []uuid.UUID
	if err = json.Unmarshal(data, &ids); err != nil {
		return nil, false, fmt.Errorf("redis GetStatusIndex unmarshal: %w", err)
	}
	return ids, true, nil
}

func (c *Cache) SetStatusIndex(
	ctx context.Context,
	teamID uuid.UUID,
	status valobjects.TaskStatus,
	ids []uuid.UUID,
) error {
	ver, err := c.getCurrentVersion(ctx, teamID, status)
	if err != nil {
		return fmt.Errorf("redis SetStatusIndex version: %w", err)
	}

	data, err := json.Marshal(ids)
	if err != nil {
		return fmt.Errorf("redis SetStatusIndex marshal: %w", err)
	}

	vKey := versionKey(teamID, status)
	iKey := versionedIndexKey(teamID, status, ver)

	return c.client.Pipeline(ctx, func(pipe redis.Pipeliner) error {
		pipe.Set(ctx, vKey, ver, ttl) // TTL на счётчик версии
		pipe.Set(ctx, iKey, data, ttl)
		return nil
	})
}

func (c *Cache) RemoveFromIndex(
	ctx context.Context,
	teamID uuid.UUID,
	taskID uuid.UUID,
	status valobjects.TaskStatus,
) error {
	vKey := versionKey(teamID, status)

	for range retries {
		err := c.client.Watch(ctx, func(tx *redis.Tx) error {
			ver, err := tx.Get(ctx, vKey).Int64()
			if err != nil && !errors.Is(err, redis.Nil) {
				return fmt.Errorf("get version: %w", err)
			}

			indexKey := versionedIndexKey(teamID, status, ver)
			data, err := tx.Get(ctx, indexKey).Bytes()
			if err != nil && !errors.Is(err, redis.Nil) {
				return fmt.Errorf("get index: %w", err)
			}

			if len(data) == 0 {
				return nil // индекса нет — удалять нечего
			}

			var ids []uuid.UUID
			if err := json.Unmarshal(data, &ids); err != nil {
				return fmt.Errorf("unmarshal index: %w", err)
			}

			ids = slices.DeleteFunc(ids, func(id uuid.UUID) bool {
				return id == taskID
			})

			newData, err := json.Marshal(ids)
			if err != nil {
				return fmt.Errorf("marshal index: %w", err)
			}

			_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
				pipe.Set(ctx, vKey, ver+1, ttl)
				pipe.Set(ctx, versionedIndexKey(teamID, status, ver+1), newData, ttl)
				return nil
			})
			return err
		}, vKey)

		if err == nil {
			return nil
		}
		if !errors.Is(err, redis.TxFailedErr) {
			return fmt.Errorf("redis RemoveFromIndex: %w", err)
		}
	}
	return fmt.Errorf("redis RemoveFromIndex: exceeded %d retries", retries)
}

func (c *Cache) MoveTaskInIndex(
	ctx context.Context,
	teamID uuid.UUID,
	taskID uuid.UUID,
	task *domain.Task,
	oldStatus valobjects.TaskStatus,
	newStatus valobjects.TaskStatus,
) error {
	oldVKey := versionKey(teamID, oldStatus)
	newVKey := versionKey(teamID, newStatus)

	taskData, err := json.Marshal(toDTO(task))
	if err != nil {
		return fmt.Errorf("redis MoveTaskInIndex marshal task: %w", err)
	}

	for range retries {
		err := c.client.Watch(ctx, func(tx *redis.Tx) error {
			// ── старый индекс ──────────────────────────────
			oldVer, err := tx.Get(ctx, oldVKey).Int64()
			if err != nil && !errors.Is(err, redis.Nil) {
				return fmt.Errorf("get old version: %w", err)
			}

			oldData, err := tx.Get(ctx, versionedIndexKey(teamID, oldStatus, oldVer)).Bytes()
			if err != nil && !errors.Is(err, redis.Nil) {
				return fmt.Errorf("get old index: %w", err)
			}

			var oldIDs []uuid.UUID
			if len(oldData) > 0 {
				if err := json.Unmarshal(oldData, &oldIDs); err != nil {
					return fmt.Errorf("unmarshal old index: %w", err)
				}
			}
			oldIDs = slices.DeleteFunc(oldIDs, func(id uuid.UUID) bool {
				return id == taskID
			})

			// ── новый индекс ───────────────────────────────
			newVer, err := tx.Get(ctx, newVKey).Int64()
			if err != nil && !errors.Is(err, redis.Nil) {
				return fmt.Errorf("get new version: %w", err)
			}

			newData, err := tx.Get(ctx, versionedIndexKey(teamID, newStatus, newVer)).Bytes()
			if err != nil && !errors.Is(err, redis.Nil) {
				return fmt.Errorf("get new index: %w", err)
			}

			newIDs := make([]uuid.UUID, 0, len(oldIDs))
			if len(newData) > 0 {
				if err := json.Unmarshal(newData, &newIDs); err != nil {
					return fmt.Errorf("unmarshal new index: %w", err)
				}
			}
			newIDs = append(newIDs, taskID)

			// ── marshal ────────────────────────────────────
			oldIDsData, err := json.Marshal(oldIDs)
			if err != nil {
				return fmt.Errorf("marshal old index: %w", err)
			}
			newIDsData, err := json.Marshal(newIDs)
			if err != nil {
				return fmt.Errorf("marshal new index: %w", err)
			}

			// ── pipeline ───────────────────────────────────
			_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
				pipe.Set(ctx, oldVKey, oldVer+1, ttl)
				pipe.Set(ctx, versionedIndexKey(teamID, oldStatus, oldVer+1), oldIDsData, ttl)
				pipe.Set(ctx, newVKey, newVer+1, ttl)
				pipe.Set(ctx, versionedIndexKey(teamID, newStatus, newVer+1), newIDsData, ttl)
				pipe.Set(ctx, taskKey(taskID), taskData, ttl)
				return nil
			})
			return err
		}, oldVKey, newVKey)

		if err == nil {
			return nil
		}
		if !errors.Is(err, redis.TxFailedErr) {
			return fmt.Errorf("redis MoveTaskInIndex: %w", err)
		}
	}
	return fmt.Errorf("redis MoveTaskInIndex: exceeded %d retries", retries)
}
