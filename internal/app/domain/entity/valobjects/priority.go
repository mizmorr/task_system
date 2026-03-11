package valobjects

import "errors"

type TaskPriority string

const (
	TaskPriorityLow      TaskPriority = "low"
	TaskPriorityMedium   TaskPriority = "medium"
	TaskPriorityHigh     TaskPriority = "high"
	TaskPriorityCritical TaskPriority = "critical"
)

var ErrInvalidTaskPriority = errors.New("invalid task priority: must be one of low, medium, high, critical")

func NewTaskPriority(s string) (TaskPriority, error) {
	switch TaskPriority(s) {
	case TaskPriorityLow, TaskPriorityMedium, TaskPriorityHigh, TaskPriorityCritical:
		return TaskPriority(s), nil
	default:
		return "", ErrInvalidTaskPriority
	}
}

func (p TaskPriority) String() string {
	return string(p)
}

// Weight — числовой вес для сортировки
func (p TaskPriority) Weight() int {
	switch p {
	case TaskPriorityLow:
		return 1
	case TaskPriorityMedium:
		return 2
	case TaskPriorityHigh:
		return 3
	case TaskPriorityCritical:
		return 4
	default:
		return 0
	}
}
