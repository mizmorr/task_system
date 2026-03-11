package redis

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
)

// getVersionKey возвращает имя ключа для версии задачи.
func versionKey(teamID uuid.UUID, status valobjects.TaskStatus) string {
	return fmt.Sprintf("version:%s:status:%s", teamID, status)
}

func versionedIndexKey(teamID uuid.UUID, status valobjects.TaskStatus, version int64) string {
	return fmt.Sprintf("team:%s:status:%s:v%d", teamID, status, version)
}

func taskKey(taskID uuid.UUID) string {
	return fmt.Sprintf("task:%s", taskID)
}
