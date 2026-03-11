package valobjects

import "errors"

type TaskStatus string

const (
	TaskStatusTodo       TaskStatus = "todo"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusReview     TaskStatus = "review"
	TaskStatusDone       TaskStatus = "done"
)

var ErrInvalidTaskStatus = errors.New("invalid task status: must be one of todo, in_progress, review, done")

func NewTaskStatus(s string) (TaskStatus, error) {
	switch TaskStatus(s) {
	case TaskStatusTodo, TaskStatusInProgress, TaskStatusReview, TaskStatusDone:
		return TaskStatus(s), nil
	default:
		return "", ErrInvalidTaskStatus
	}
}

func (s TaskStatus) String() string {
	return string(s)
}

// IsTerminal — задача завершена, дальнейший переход невозможен
func (s TaskStatus) IsTerminal() bool {
	return s == TaskStatusDone
}

// CanTransitionTo — допустимые переходы статусов
func (s TaskStatus) CanTransitionTo(next TaskStatus) bool {
	allowed := map[TaskStatus][]TaskStatus{
		TaskStatusTodo:       {TaskStatusInProgress},
		TaskStatusInProgress: {TaskStatusReview, TaskStatusTodo},
		TaskStatusReview:     {TaskStatusDone, TaskStatusInProgress},
		TaskStatusDone:       {},
	}
	for _, a := range allowed[s] {
		if a == next {
			return true
		}
	}
	return false
}
