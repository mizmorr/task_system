package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
)

var (
	ErrTaskTitleEmpty      = errors.New("task title cannot be empty")
	ErrInvalidStatusChange = errors.New("invalid status transition")
)

type Task struct {
	_ struct{}

	id          uuid.UUID
	title       string
	description string

	status   valobjects.TaskStatus
	priority valobjects.TaskPriority

	teamID     uuid.UUID
	assigneeID *uuid.UUID // nullable
	createdBy  uuid.UUID

	dueDate   *time.Time // nullable
	createdAt time.Time
	updatedAt time.Time
}

func NewTask(
	title string,
	description string,
	priority valobjects.TaskPriority,
	teamID uuid.UUID,
	createdBy uuid.UUID,
	dueDate *time.Time,
) (*Task, error) {
	if title == "" {
		return nil, ErrTaskTitleEmpty
	}
	return &Task{
		id:          uuid.New(),
		title:       title,
		description: description,
		status:      valobjects.TaskStatusTodo,
		priority:    priority,
		teamID:      teamID,
		createdBy:   createdBy,
		dueDate:     dueDate,
		createdAt:   time.Now(),
		updatedAt:   time.Now(),
	}, nil
}

func (t *Task) ID() uuid.UUID                     { return t.id }
func (t *Task) Title() string                     { return t.title }
func (t *Task) Description() string               { return t.description }
func (t *Task) Status() valobjects.TaskStatus     { return t.status }
func (t *Task) Priority() valobjects.TaskPriority { return t.priority }
func (t *Task) TeamID() uuid.UUID                 { return t.teamID }
func (t *Task) AssigneeID() *uuid.UUID            { return t.assigneeID }
func (t *Task) CreatedBy() uuid.UUID              { return t.createdBy }
func (t *Task) DueDate() *time.Time               { return t.dueDate }
func (t *Task) CreatedAt() time.Time              { return t.createdAt }
func (t *Task) UpdatedAt() time.Time              { return t.updatedAt }

// NewTaskFromRaw — восстанавливает задачу из БД без валидации
func NewTaskFromRaw(
	id, teamID, createdBy uuid.UUID,
	assigneeID *uuid.UUID,
	title, description string,
	status valobjects.TaskStatus,
	priority valobjects.TaskPriority,
	dueDate *time.Time,
	createdAt, updatedAt time.Time,
) *Task {
	return &Task{
		id:          id,
		title:       title,
		description: description,
		status:      status,
		priority:    priority,
		teamID:      teamID,
		assigneeID:  assigneeID,
		createdBy:   createdBy,
		dueDate:     dueDate,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

func (t *Task) Assign(userID uuid.UUID) {
	t.assigneeID = &userID
	t.updatedAt = time.Now()
}

func (t *Task) Unassign() {
	t.assigneeID = nil
	t.updatedAt = time.Now()
}

// TransitionTo — перевод статуса с проверкой допустимости перехода
func (t *Task) TransitionTo(next valobjects.TaskStatus) error {
	if !t.status.CanTransitionTo(next) {
		return ErrInvalidStatusChange
	}
	t.status = next
	t.updatedAt = time.Now()
	return nil
}

func (t *Task) UpdateTitle(title string) error {
	if title == "" {
		return ErrTaskTitleEmpty
	}
	t.title = title
	t.updatedAt = time.Now()
	return nil
}

func (t *Task) UpdateDescription(desc string) {
	t.description = desc
	t.updatedAt = time.Now()
}

func (t *Task) UpdatePriority(p valobjects.TaskPriority) {
	t.priority = p
	t.updatedAt = time.Now()
}

func (t *Task) UpdateDueDate(d *time.Time) {
	t.dueDate = d
	t.updatedAt = time.Now()
}

func (t *Task) IsOverdue() bool {
	if t.dueDate == nil || t.status.IsTerminal() {
		return false
	}
	return time.Now().After(*t.dueDate)
}
