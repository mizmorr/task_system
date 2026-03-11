package tests

import (
	"io"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

// ── Test fixtures ─────────────────────────────────────────────

var (
	// TestCaller — владелец задач в тестах (createdBy = TestCaller.UserID)
	TestCaller = common.Caller{UserID: uuid.New()}
	// TestOtherCaller — другой пользователь, не владелец задачи
	TestOtherCaller = common.Caller{UserID: uuid.New()}
	TestTeamID      = uuid.New()
	TestAssignee    = uuid.New()
)

func NewTestTask(t *testing.T) *domain.Task {
	t.Helper()
	task, err := domain.NewTask(
		"Test task",
		"desc",
		valobjects.TaskPriorityMedium,
		TestTeamID,
		TestCaller.UserID, // createdBy = TestCaller
		nil,
	)
	require.NoError(t, err)
	return task
}

func DiscardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func NewTestTaskWithStatus(t *testing.T, status valobjects.TaskStatus) *domain.Task {
	t.Helper()
	task := NewTestTask(t)
	// форсируем нужный статус через легальные переходы
	switch status {
	case valobjects.TaskStatusTodo:
		// уже todo по умолчанию
	case valobjects.TaskStatusInProgress:
		err := task.TransitionTo(valobjects.TaskStatusInProgress)
		require.NoError(t, err)
	case valobjects.TaskStatusReview:
		err := task.TransitionTo(valobjects.TaskStatusInProgress)
		require.NoError(t, err)
		err = task.TransitionTo(valobjects.TaskStatusReview)
		require.NoError(t, err)
	case valobjects.TaskStatusDone:
		err := task.TransitionTo(valobjects.TaskStatusInProgress)
		require.NoError(t, err)
		err = task.TransitionTo(valobjects.TaskStatusReview)
		require.NoError(t, err)
		err = task.TransitionTo(valobjects.TaskStatusDone)
		require.NoError(t, err)
	}
	return task
}
