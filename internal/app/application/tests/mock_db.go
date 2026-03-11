package tests

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/mizmorr/task_system/internal/app/application/usecases/tasks"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

// Compile-time checks.
var (
	_ tasks.Database   = (*MockDatabase)(nil)
	_ tasks.Connection = (*MockConnection)(nil)
	_ common.Finalizer = (*MockFinalizer)(nil)
)

// ── Database ──────────────────────────────────────────────────

type MockDatabase struct {
	mock.Mock
}

func (m *MockDatabase) GetTasksConnection(ctx context.Context) (tasks.Connection, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(tasks.Connection), args.Error(1)
}

// ── Connection ────────────────────────────────────────────────

type MockConnection struct {
	mock.Mock
}

func (m *MockConnection) StartTasksTransaction(ctx context.Context) (tasks.Connection, common.Finalizer, error) {
	args := m.Called(ctx)
	return args.Get(0).(tasks.Connection), args.Get(1).(common.Finalizer), args.Error(2)
}

func (m *MockConnection) Close() {
	m.Called()
}

func (m *MockConnection) CreateTask(ctx context.Context, task *domain.Task) error {
	return m.Called(ctx, task).Error(0)
}

func (m *MockConnection) GetTaskByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Task), args.Error(1)
}

func (m *MockConnection) UpdateTask(ctx context.Context, task *domain.Task) error {
	return m.Called(ctx, task).Error(0)
}

func (m *MockConnection) DeleteTask(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}

func (m *MockConnection) GetTasksByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.Task, error) {
	args := m.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Task), args.Error(1)
}

func (m *MockConnection) ListTasks(
	ctx context.Context,
	teamID uuid.UUID,
	f filters.ListTasksFilter,
) (common.Paginated[[]*domain.Task], error) {
	args := m.Called(ctx, teamID, f)
	return args.Get(0).(common.Paginated[[]*domain.Task]), args.Error(1)
}

func (m *MockConnection) CreateTaskHistory(ctx context.Context, h *domain.TaskHistory) error {
	return m.Called(ctx, h).Error(0)
}

func (m *MockConnection) ListTaskHistory(
	ctx context.Context,
	taskID uuid.UUID,
	f filters.TaskHistoryFilters,
) (common.Paginated[[]*domain.TaskHistory], error) {
	args := m.Called(ctx, taskID, f)
	return args.Get(0).(common.Paginated[[]*domain.TaskHistory]), args.Error(1)
}

func (m *MockConnection) IsTeamMemberShared(ctx context.Context, userID, teamID uuid.UUID) (bool, error) {
	args := m.Called(ctx, userID, teamID)
	return args.Bool(0), args.Error(1)
}

// ── Finalizer ─────────────────────────────────────────────────

type MockFinalizer struct {
	mock.Mock
}

func (m *MockFinalizer) Commit(ctx context.Context) (bool, error) {
	args := m.Called(ctx)
	return args.Bool(0), args.Error(1)
}

func (m *MockFinalizer) Rollback() (bool, error) {
	args := m.Called()
	return args.Bool(0), args.Error(1)
}
