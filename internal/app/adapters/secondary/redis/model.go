package redis

import (
	"time"

	"github.com/google/uuid"

	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
)

// taskDTO — сериализуемое представление задачи для Redis.
type taskDTO struct {
	ID          uuid.UUID               `json:"id"`
	Title       string                  `json:"title"`
	Description string                  `json:"description"`
	Status      valobjects.TaskStatus   `json:"status"`
	Priority    valobjects.TaskPriority `json:"priority"`
	TeamID      uuid.UUID               `json:"team_id"`
	AssigneeID  *uuid.UUID              `json:"assignee_id,omitempty"`
	CreatedBy   uuid.UUID               `json:"created_by"`
	DueDate     *time.Time              `json:"due_date,omitempty"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`
}

func toDTO(t *domain.Task) taskDTO {
	return taskDTO{
		ID:          t.ID(),
		Title:       t.Title(),
		Description: t.Description(),
		Status:      t.Status(),
		Priority:    t.Priority(),
		TeamID:      t.TeamID(),
		AssigneeID:  t.AssigneeID(),
		CreatedBy:   t.CreatedBy(),
		DueDate:     t.DueDate(),
		CreatedAt:   t.CreatedAt(),
		UpdatedAt:   t.UpdatedAt(),
	}
}

func toDomain(dto taskDTO) *domain.Task {
	return domain.NewTaskFromRaw(
		dto.ID,
		dto.TeamID,
		dto.CreatedBy,
		dto.AssigneeID,
		dto.Title,
		dto.Description,
		dto.Status,
		dto.Priority,
		dto.DueDate,
		dto.CreatedAt,
		dto.UpdatedAt,
	)
}
