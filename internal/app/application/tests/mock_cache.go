package tests

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/mizmorr/task_system/internal/app/application/usecases/tasks"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
)

var _ tasks.Cache = (*MockCache)(nil)

type MockCache struct {
	mock.Mock
}

func (m *MockCache) GetStatusIndex(
	ctx context.Context,
	teamID uuid.UUID,
	status valobjects.TaskStatus,
) ([]uuid.UUID, bool, error) {
	args := m.Called(ctx, teamID, status)
	if args.Get(0) == nil {
		return nil, args.Bool(1), args.Error(2)
	}
	return args.Get(0).([]uuid.UUID), args.Bool(1), args.Error(2)
}

func (m *MockCache) SetStatusIndex(
	ctx context.Context,
	teamID uuid.UUID,
	status valobjects.TaskStatus,
	ids []uuid.UUID,
) error {
	return m.Called(ctx, teamID, status, ids).Error(0)
}

func (m *MockCache) MoveTaskInIndex(
	ctx context.Context,
	teamID uuid.UUID,
	taskID uuid.UUID,
	task *domain.Task,
	oldStatus valobjects.TaskStatus,
	newStatus valobjects.TaskStatus,
) error {
	return m.Called(ctx, teamID, taskID, task, oldStatus, newStatus).Error(0)
}

func (m *MockCache) RemoveFromIndex(
	ctx context.Context,
	teamID uuid.UUID,
	taskID uuid.UUID,
	status valobjects.TaskStatus,
) error {
	return m.Called(ctx, teamID, taskID, status).Error(0)
}

func (m *MockCache) GetTask(ctx context.Context, taskID uuid.UUID) (*domain.Task, bool, error) {
	args := m.Called(ctx, taskID)
	if args.Get(0) == nil {
		return nil, args.Bool(1), args.Error(2)
	}
	return args.Get(0).(*domain.Task), args.Bool(1), args.Error(2)
}

func (m *MockCache) GetTasks(ctx context.Context, ids []uuid.UUID) ([]*domain.Task, []uuid.UUID, error) {
	args := m.Called(ctx, ids)
	var tasks []*domain.Task
	if args.Get(0) != nil {
		tasks = args.Get(0).([]*domain.Task)
	}
	var missed []uuid.UUID
	if args.Get(1) != nil {
		missed = args.Get(1).([]uuid.UUID)
	}
	return tasks, missed, args.Error(2)
}

func (m *MockCache) SetTask(ctx context.Context, task *domain.Task) error {
	return m.Called(ctx, task).Error(0)
}

func (m *MockCache) DeleteTask(ctx context.Context, taskID uuid.UUID) error {
	return m.Called(ctx, taskID).Error(0)
}
