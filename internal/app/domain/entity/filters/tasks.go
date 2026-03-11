package filters

import (
	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
)

type ListTasksFilter struct {
	Status     *valobjects.TaskStatus
	AssigneeID *uuid.UUID

	BaseFilters
}
