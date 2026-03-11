package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrCommentEmpty = errors.New("comment cannot be empty")

// TaskHistory — immutable запись об изменении поля задачи
type TaskHistory struct {
	_ struct{}

	id        uuid.UUID
	taskID    uuid.UUID
	changedBy uuid.UUID
	fieldName string
	oldValue  string
	newValue  string
	createdAt time.Time
}

func NewTaskHistory(taskID, changedBy uuid.UUID, fieldName, oldValue, newValue string) *TaskHistory {
	return &TaskHistory{
		id:        uuid.New(),
		taskID:    taskID,
		changedBy: changedBy,
		fieldName: fieldName,
		oldValue:  oldValue,
		newValue:  newValue,
		createdAt: time.Now(),
	}
}

func NewTaskHistoryFromRaw(id, taskID, changedBy uuid.UUID, fieldName, oldValue, newValue string, createdAt time.Time) *TaskHistory {
	return &TaskHistory{
		id:        id,
		taskID:    taskID,
		changedBy: changedBy,
		fieldName: fieldName,
		oldValue:  oldValue,
		newValue:  newValue,
		createdAt: createdAt,
	}
}

func (h *TaskHistory) ID() uuid.UUID        { return h.id }
func (h *TaskHistory) TaskID() uuid.UUID    { return h.taskID }
func (h *TaskHistory) ChangedBy() uuid.UUID { return h.changedBy }
func (h *TaskHistory) FieldName() string    { return h.fieldName }
func (h *TaskHistory) OldValue() string     { return h.oldValue }
func (h *TaskHistory) NewValue() string     { return h.newValue }
func (h *TaskHistory) CreatedAt() time.Time { return h.createdAt }
