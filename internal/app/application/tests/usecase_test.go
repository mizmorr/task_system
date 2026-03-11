package tests

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/mizmorr/task_system/internal/app/application/usecases/tasks"
	domain "github.com/mizmorr/task_system/internal/app/domain/entity"
	"github.com/mizmorr/task_system/internal/app/domain/entity/filters"
	"github.com/mizmorr/task_system/internal/app/domain/entity/valobjects"
	domainerrors "github.com/mizmorr/task_system/internal/app/domain/errors"
	"github.com/mizmorr/task_system/internal/pkg/common"
)

// ── setup ─────────────────────────────────────────────────────

type testEnv struct {
	uc    *tasks.UseCase
	db    *MockDatabase
	conn  *MockConnection
	fin   *MockFinalizer
	authz *MockAuthz
	cache *MockCache
}

// newEnv создаёт UseCase с замоканными зависимостями.
// GetTasksConnection и Close — с Maybe() чтобы не фейлить если не вызываются
func newEnv(t *testing.T, withCache bool) *testEnv {
	t.Helper()
	db := new(MockDatabase)
	conn := new(MockConnection)
	fin := new(MockFinalizer)
	az := new(MockAuthz)

	// GetTasksConnection и Close — с Maybe() чтобы не фейлить если не вызываются
	db.On("GetTasksConnection", mock.Anything).Return(conn, nil).Maybe()
	conn.On("Close").Return().Maybe()

	uc := tasks.NewUseCase(db, az, DiscardLogger())

	env := &testEnv{uc: uc, db: db, conn: conn, fin: fin, authz: az}
	if withCache {
		cache := new(MockCache)
		uc.WithCache(cache)
		env.cache = cache
	}
	return env
}

// withTx — хелпер для тестов где нужна транзакция
func withTx(env *testEnv) {
	env.conn.On("StartTasksTransaction", mock.Anything).Return(env.conn, env.fin, nil)
	env.fin.On("Rollback").Return(false, nil)
}

func (e *testEnv) assertExpectations(t *testing.T) {
	t.Helper()
	e.db.AssertExpectations(t)
	e.conn.AssertExpectations(t)
	e.fin.AssertExpectations(t)
	e.authz.AssertExpectations(t)
	if e.cache != nil {
		e.cache.AssertExpectations(t)
	}
}

// assertExpectationsNoDB — для тестов где db не должен вызываться (cache hit)
func (e *testEnv) assertExpectationsNoDB(t *testing.T) {
	t.Helper()
	e.conn.AssertExpectations(t)
	e.fin.AssertExpectations(t)
	e.authz.AssertExpectations(t)
	if e.cache != nil {
		e.cache.AssertExpectations(t)
	}
}

// ── CreateTask ────────────────────────────────────────────────

func TestCreateTask_Success(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env)

	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(nil)
	env.conn.On("CreateTask", mock.Anything, mock.AnythingOfType("*domain.Task")).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	task, err := env.uc.CreateTask(context.Background(), TestCaller, "New task", "Description", valobjects.TaskPriorityHigh, TestTeamID, nil, nil)

	require.NoError(t, err)
	assert.Equal(t, "New task", task.Title())
	assert.Equal(t, valobjects.TaskStatusTodo, task.Status())
	assert.Equal(t, valobjects.TaskPriorityHigh, task.Priority())
	assert.Equal(t, TestTeamID, task.TeamID())
	assert.Nil(t, task.AssigneeID())
	env.assertExpectations(t)
}

func TestCreateTask_WithAssignee(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env)

	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(nil)
	env.authz.On("RequireTeamRole", mock.Anything, TestAssignee, TestTeamID, valobjects.TeamRoleMember).Return(nil)
	env.conn.On("CreateTask", mock.Anything, mock.AnythingOfType("*domain.Task")).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	task, err := env.uc.CreateTask(context.Background(), TestCaller, "New task", "Description", valobjects.TaskPriorityHigh, TestTeamID, nil, &TestAssignee)

	require.NoError(t, err)
	require.NotNil(t, task.AssigneeID())
	assert.Equal(t, TestAssignee, *task.AssigneeID())
	env.assertExpectations(t)
}

func TestCreateTask_AssigneeNotMember(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)

	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(nil)
	env.authz.On("RequireTeamRole", mock.Anything, TestAssignee, TestTeamID, valobjects.TeamRoleMember).
		Return(domainerrors.New(domainerrors.CodeForbidden, "not a member"))

	_, err := env.uc.CreateTask(context.Background(), TestCaller, "New task", "Desc", valobjects.TaskPriorityHigh, TestTeamID, nil, &TestAssignee)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeInvalidArgument, domErr.Code())
	env.assertExpectations(t)
}

func TestCreateTask_NotTeamMember(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)

	forbiddenErr := domainerrors.New(domainerrors.CodeForbidden, "not a team member")
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(forbiddenErr)

	_, err := env.uc.CreateTask(context.Background(), TestCaller, "New task", "Description", valobjects.TaskPriorityHigh, TestTeamID, nil, nil)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeForbidden, domErr.Code())
	env.assertExpectations(t)
}

func TestCreateTask_EmptyTitle(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)

	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(nil)

	_, err := env.uc.CreateTask(context.Background(), TestCaller, "", "Description", valobjects.TaskPriorityLow, TestTeamID, nil, nil)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeInvalidArgument, domErr.Code())
	env.assertExpectations(t)
}

func TestCreateTask_WithDueDate(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env)

	due := time.Now().Add(24 * time.Hour)
	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(nil)
	env.conn.On("CreateTask", mock.Anything, mock.AnythingOfType("*domain.Task")).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	task, err := env.uc.CreateTask(context.Background(), TestCaller, "Task", "Desc", valobjects.TaskPriorityLow, TestTeamID, &due, nil)

	require.NoError(t, err)
	require.NotNil(t, task.DueDate())
	env.assertExpectations(t)
}

func TestCreateTask_WithCache(t *testing.T) {
	t.Parallel()
	env := newEnv(t, true)
	withTx(env)

	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(nil)
	env.conn.On("CreateTask", mock.Anything, mock.Anything).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)
	env.cache.On("SetTask", mock.Anything, mock.AnythingOfType("*domain.Task")).Return(nil)

	task, err := env.uc.CreateTask(context.Background(), TestCaller, "Cached task", "Desc", valobjects.TaskPriorityMedium, TestTeamID, nil, nil)

	require.NoError(t, err)
	assert.Equal(t, "Cached task", task.Title())
	time.Sleep(50 * time.Millisecond)
	env.cache.AssertCalled(t, "SetTask", mock.Anything, mock.Anything)
	env.assertExpectations(t)
}

func TestCreateTask_DBError(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env)

	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(nil)
	env.conn.On("CreateTask", mock.Anything, mock.Anything).Return(errors.New("db error"))

	_, err := env.uc.CreateTask(context.Background(), TestCaller, "Task", "Desc", valobjects.TaskPriorityLow, TestTeamID, nil, nil)

	require.Error(t, err)
	env.assertExpectations(t)
}

func TestCreateTask_CommitError(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env)

	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(nil)
	env.conn.On("CreateTask", mock.Anything, mock.Anything).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(false, errors.New("commit failed"))

	_, err := env.uc.CreateTask(context.Background(), TestCaller, "Task", "Desc", valobjects.TaskPriorityLow, TestTeamID, nil, nil)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeInternal, domErr.Code())
	env.assertExpectations(t)
}

func TestCreateTask_ConnectionError(t *testing.T) {
	t.Parallel()
	db := new(MockDatabase)
	az := new(MockAuthz)
	az.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(nil)
	db.On("GetTasksConnection", mock.Anything).Return(nil, errors.New("connection refused"))

	uc := tasks.NewUseCase(db, az, slog.Default())
	_, err := uc.CreateTask(context.Background(), TestCaller, "Task", "Desc", valobjects.TaskPriorityLow, TestTeamID, nil, nil)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeInternal, domErr.Code())
}

// ── GetTask ───────────────────────────────────────────────────

func TestGetTask_CacheHit(t *testing.T) {
	t.Parallel()
	env := newEnv(t, true)

	task := NewTestTask(t)
	env.cache.On("GetTask", mock.Anything, task.ID()).Return(task, true, nil)

	got, err := env.uc.GetTask(context.Background(), task.ID())

	require.NoError(t, err)
	assert.Equal(t, task.ID(), got.ID())
	env.db.AssertNotCalled(t, "GetTasksConnection")
}

func TestGetTask_CacheMiss_FallbackToDB(t *testing.T) {
	t.Parallel()
	env := newEnv(t, true)

	task := NewTestTask(t)
	env.cache.On("GetTask", mock.Anything, task.ID()).Return(nil, false, nil)
	env.conn.On("GetTaskByID", mock.Anything, task.ID()).Return(task, nil)
	env.cache.On("SetTask", mock.Anything, task).Return(nil)

	got, err := env.uc.GetTask(context.Background(), task.ID())

	require.NoError(t, err)
	assert.Equal(t, task.ID(), got.ID())
	env.cache.AssertCalled(t, "SetTask", mock.Anything, task)
	env.assertExpectations(t)
}

func TestGetTask_NoCache(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)

	task := NewTestTask(t)
	env.conn.On("GetTaskByID", mock.Anything, task.ID()).Return(task, nil)

	got, err := env.uc.GetTask(context.Background(), task.ID())

	require.NoError(t, err)
	assert.Equal(t, task.ID(), got.ID())
	env.assertExpectations(t)
}

func TestGetTask_NotFound(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)

	id := uuid.New()
	env.conn.On("GetTaskByID", mock.Anything, id).Return(nil, domainerrors.New(domainerrors.CodeNotFound, "task not found"))

	_, err := env.uc.GetTask(context.Background(), id)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeNotFound, domErr.Code())
}

func TestGetTask_CacheError_FallbackToDB(t *testing.T) {
	t.Parallel()
	env := newEnv(t, true)

	task := NewTestTask(t)
	env.cache.On("GetTask", mock.Anything, task.ID()).Return(nil, false, errors.New("redis down"))
	env.conn.On("GetTaskByID", mock.Anything, task.ID()).Return(task, nil)
	env.cache.On("SetTask", mock.Anything, task).Return(nil).Maybe()

	got, err := env.uc.GetTask(context.Background(), task.ID())

	require.NoError(t, err)
	assert.Equal(t, task.ID(), got.ID())
	env.assertExpectations(t)
}

// ── ChangeStatus ──────────────────────────────────────────────

func TestChangeStatus_Success(t *testing.T) {
	t.Parallel()
	env := newEnv(t, true)
	withTx(env)

	task := NewTestTaskWithStatus(t, valobjects.TaskStatusTodo)
	env.authz.On("RequireOwnerOrRole", mock.Anything, TestCaller.UserID, task.CreatedBy(), task.TeamID(), valobjects.TeamRoleMember).Return(nil)
	env.conn.On("GetTaskByID", mock.Anything, task.ID()).Return(task, nil)
	env.conn.On("UpdateTask", mock.Anything, mock.Anything).Return(nil)
	env.conn.On("CreateTaskHistory", mock.Anything, mock.Anything).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)
	env.cache.On("SetTask", mock.Anything, mock.Anything).Return(nil)
	env.cache.On("MoveTaskInIndex", mock.Anything, TestTeamID, task.ID(), mock.Anything,
		valobjects.TaskStatusTodo, valobjects.TaskStatusInProgress).Return(nil)

	got, err := env.uc.ChangeStatus(context.Background(), TestCaller, task.ID(), valobjects.TaskStatusInProgress)

	require.NoError(t, err)
	assert.Equal(t, valobjects.TaskStatusInProgress, got.Status())
	env.assertExpectations(t)
}

func TestChangeStatus_InvalidTransition(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env) // транзакция открывается до GetTaskByID

	task := NewTestTaskWithStatus(t, valobjects.TaskStatusTodo)
	env.authz.On("RequireOwnerOrRole", mock.Anything, TestCaller.UserID, task.CreatedBy(), task.TeamID(), valobjects.TeamRoleMember).Return(nil)
	env.conn.On("GetTaskByID", mock.Anything, task.ID()).Return(task, nil)

	_, err := env.uc.ChangeStatus(context.Background(), TestCaller, task.ID(), valobjects.TaskStatusDone)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeConflict, domErr.Code())
	env.assertExpectations(t)
}

func TestChangeStatus_Forbidden(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env)

	task := NewTestTask(t)
	forbiddenErr := domainerrors.New(domainerrors.CodeForbidden, "not a team member")
	env.conn.On("GetTaskByID", mock.Anything, task.ID()).Return(task, nil)
	env.authz.On("RequireOwnerOrRole", mock.Anything, TestOtherCaller.UserID, task.CreatedBy(), task.TeamID(), valobjects.TeamRoleMember).Return(forbiddenErr)

	_, err := env.uc.ChangeStatus(context.Background(), TestOtherCaller, task.ID(), valobjects.TaskStatusInProgress)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeForbidden, domErr.Code())
	env.assertExpectations(t)
}

func TestChangeStatus_NotFound(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env)

	id := uuid.New()
	env.conn.On("GetTaskByID", mock.Anything, id).Return(nil, domainerrors.New(domainerrors.CodeNotFound, "not found"))

	_, err := env.uc.ChangeStatus(context.Background(), TestCaller, id, valobjects.TaskStatusInProgress)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeNotFound, domErr.Code())
	env.assertExpectations(t)
}

func TestChangeStatus_InProgressToDone(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env)

	task := NewTestTaskWithStatus(t, valobjects.TaskStatusReview)
	env.authz.On("RequireOwnerOrRole", mock.Anything, TestCaller.UserID, task.CreatedBy(), task.TeamID(), valobjects.TeamRoleMember).Return(nil)
	env.conn.On("GetTaskByID", mock.Anything, task.ID()).Return(task, nil)
	env.conn.On("UpdateTask", mock.Anything, mock.Anything).Return(nil)
	env.conn.On("CreateTaskHistory", mock.Anything, mock.Anything).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	got, err := env.uc.ChangeStatus(context.Background(), TestCaller, task.ID(), valobjects.TaskStatusDone)

	require.NoError(t, err)
	assert.Equal(t, valobjects.TaskStatusDone, got.Status())
	env.assertExpectations(t)
}

func TestChangeStatus_DoneIsTerminal(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env) // транзакция открывается до GetTaskByID

	// Доводим задачу до Done
	task := NewTestTaskWithStatus(t, valobjects.TaskStatusDone)
	env.authz.On("RequireOwnerOrRole", mock.Anything, TestCaller.UserID, task.CreatedBy(), task.TeamID(), valobjects.TeamRoleMember).Return(nil)
	env.conn.On("GetTaskByID", mock.Anything, task.ID()).Return(task, nil)

	// Попытка перейти обратно в todo — должна отказать
	_, err := env.uc.ChangeStatus(context.Background(), TestCaller, task.ID(), valobjects.TaskStatusTodo)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeConflict, domErr.Code())
	env.assertExpectations(t)
}

// ── DeleteTask ────────────────────────────────────────────────

func TestDeleteTask_Success(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env)

	task := NewTestTask(t)
	env.authz.On("RequireOwnerOrRole", mock.Anything, TestCaller.UserID, task.CreatedBy(), task.TeamID(), valobjects.TeamRoleManager).Return(nil)
	env.conn.On("GetTaskByID", mock.Anything, task.ID()).Return(task, nil)
	env.conn.On("DeleteTask", mock.Anything, task.ID()).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)

	err := env.uc.DeleteTask(context.Background(), TestCaller, task.ID())

	require.NoError(t, err)
	env.assertExpectations(t)
}

func TestDeleteTask_WithCache(t *testing.T) {
	t.Parallel()
	env := newEnv(t, true)
	withTx(env)

	task := NewTestTask(t)
	env.authz.On("RequireOwnerOrRole", mock.Anything, TestCaller.UserID, task.CreatedBy(), task.TeamID(), valobjects.TeamRoleManager).Return(nil)
	env.conn.On("GetTaskByID", mock.Anything, task.ID()).Return(task, nil)
	env.conn.On("DeleteTask", mock.Anything, task.ID()).Return(nil)
	env.fin.On("Commit", mock.Anything).Return(true, nil)
	env.cache.On("RemoveFromIndex", mock.Anything, task.TeamID(), task.ID(), task.Status()).Return(nil)
	env.cache.On("DeleteTask", mock.Anything, task.ID()).Return(nil)

	err := env.uc.DeleteTask(context.Background(), TestCaller, task.ID())

	require.NoError(t, err)
	env.cache.AssertCalled(t, "RemoveFromIndex", mock.Anything, task.TeamID(), task.ID(), task.Status())
	env.cache.AssertCalled(t, "DeleteTask", mock.Anything, task.ID())
	env.assertExpectations(t)
}

func TestDeleteTask_NotFound(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env)

	id := uuid.New()
	env.conn.On("GetTaskByID", mock.Anything, id).Return(nil, domainerrors.New(domainerrors.CodeNotFound, "not found"))

	err := env.uc.DeleteTask(context.Background(), TestCaller, id)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeNotFound, domErr.Code())
}

func TestDeleteTask_Forbidden(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env)

	task := NewTestTask(t) // createdBy = TestCaller
	forbiddenErr := domainerrors.New(domainerrors.CodeForbidden, "insufficient role")
	env.conn.On("GetTaskByID", mock.Anything, task.ID()).Return(task, nil)
	env.authz.On("RequireOwnerOrRole", mock.Anything, TestOtherCaller.UserID, task.CreatedBy(), task.TeamID(), valobjects.TeamRoleManager).Return(forbiddenErr)

	err := env.uc.DeleteTask(context.Background(), TestOtherCaller, task.ID())

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeForbidden, domErr.Code())
	env.assertExpectations(t)
}

func TestDeleteTask_DBError(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)
	withTx(env)

	task := NewTestTask(t)
	env.authz.On("RequireOwnerOrRole", mock.Anything, TestCaller.UserID, task.CreatedBy(), task.TeamID(), valobjects.TeamRoleManager).Return(nil)
	env.conn.On("GetTaskByID", mock.Anything, task.ID()).Return(task, nil)
	env.conn.On("DeleteTask", mock.Anything, task.ID()).Return(errors.New("db error"))

	err := env.uc.DeleteTask(context.Background(), TestCaller, task.ID())

	require.Error(t, err)
	env.assertExpectations(t)
}

// ── ListTasks ─────────────────────────────────────────────────

func TestListTasks_CacheHit(t *testing.T) {
	t.Parallel()
	env := newEnv(t, true)

	task1 := NewTestTaskWithStatus(t, valobjects.TaskStatusTodo)
	task2 := NewTestTaskWithStatus(t, valobjects.TaskStatusTodo)
	ids := []uuid.UUID{task1.ID(), task2.ID()}
	status := valobjects.TaskStatusTodo

	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(nil)
	env.cache.On("GetStatusIndex", mock.Anything, TestTeamID, status).Return(ids, true, nil)
	env.cache.On("GetTasks", mock.Anything, ids).Return([]*domain.Task{task1, task2}, []uuid.UUID(nil), nil)

	f := filters.ListTasksFilter{
		Status:      &status,
		BaseFilters: filters.BaseFilters{Limit: 10, Offset: 0},
	}
	result, err := env.uc.ListTasks(context.Background(), TestCaller, TestTeamID, f)

	require.NoError(t, err)
	assert.Len(t, result.Items, 2)
	assert.Equal(t, int64(2), result.Total)
	env.db.AssertNotCalled(t, "GetTasksConnection")
	env.assertExpectationsNoDB(t)
}

func TestListTasks_CacheMiss_WarmIndex(t *testing.T) {
	t.Parallel()
	env := newEnv(t, true)

	task1 := NewTestTaskWithStatus(t, valobjects.TaskStatusTodo)
	task2 := NewTestTaskWithStatus(t, valobjects.TaskStatusTodo)
	status := valobjects.TaskStatusTodo

	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(nil)
	env.cache.On("GetStatusIndex", mock.Anything, TestTeamID, status).Return(nil, false, nil)

	f := filters.ListTasksFilter{
		Status:      &status,
		BaseFilters: filters.BaseFilters{Limit: 10, Offset: 0},
	}
	paginated := common.NewPaginated([]*domain.Task{task1, task2}, 2, 10, 0)
	env.conn.On("ListTasks", mock.Anything, TestTeamID, f).Return(paginated, nil)
	env.cache.On("SetTask", mock.Anything, mock.AnythingOfType("*domain.Task")).Return(nil).Maybe()
	env.cache.On("SetStatusIndex", mock.Anything, TestTeamID, status, mock.Anything).Return(nil).Maybe()

	result, err := env.uc.ListTasks(context.Background(), TestCaller, TestTeamID, f)

	require.NoError(t, err)
	assert.Len(t, result.Items, 2)
	assert.Equal(t, int64(2), result.Total)
	time.Sleep(50 * time.Millisecond)
	env.cache.AssertCalled(t, "SetTask", mock.Anything, mock.Anything)
	env.cache.AssertCalled(t, "SetStatusIndex", mock.Anything, TestTeamID, status, mock.Anything)
	env.assertExpectations(t)
}

func TestListTasks_PartialMiss(t *testing.T) {
	t.Parallel()
	env := newEnv(t, true)

	taskCached := NewTestTaskWithStatus(t, valobjects.TaskStatusTodo)
	taskMissed := NewTestTaskWithStatus(t, valobjects.TaskStatusTodo)
	ids := []uuid.UUID{taskCached.ID(), taskMissed.ID()}
	missedIDs := []uuid.UUID{taskMissed.ID()}
	status := valobjects.TaskStatusTodo

	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(nil)
	env.cache.On("GetStatusIndex", mock.Anything, TestTeamID, status).Return(ids, true, nil)
	env.cache.On("GetTasks", mock.Anything, ids).Return([]*domain.Task{taskCached}, missedIDs, nil)
	env.conn.On("GetTasksByIDs", mock.Anything, missedIDs).Return([]*domain.Task{taskMissed}, nil)
	env.cache.On("SetTask", mock.Anything, mock.AnythingOfType("*domain.Task")).Return(nil).Maybe()

	f := filters.ListTasksFilter{
		Status:      &status,
		BaseFilters: filters.BaseFilters{Limit: 10, Offset: 0},
	}
	result, err := env.uc.ListTasks(context.Background(), TestCaller, TestTeamID, f)

	require.NoError(t, err)
	assert.Len(t, result.Items, 2)
	assert.Equal(t, int64(2), result.Total)
	time.Sleep(50 * time.Millisecond)
	env.assertExpectations(t)
}

func TestListTasks_Forbidden(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)

	forbiddenErr := domainerrors.New(domainerrors.CodeForbidden, "not a team member")
	env.authz.On("RequireTeamRole", mock.Anything, TestOtherCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(forbiddenErr)

	status := valobjects.TaskStatusTodo
	f := filters.ListTasksFilter{
		Status:      &status,
		BaseFilters: filters.BaseFilters{Limit: 10, Offset: 0},
	}
	_, err := env.uc.ListTasks(context.Background(), TestOtherCaller, TestTeamID, f)

	require.Error(t, err)
	var domErr *domainerrors.DomainError
	require.True(t, errors.As(err, &domErr))
	assert.Equal(t, domainerrors.CodeForbidden, domErr.Code())
	env.assertExpectations(t)
}

func TestListTasks_NoStatus_NoDB(t *testing.T) {
	t.Parallel()
	env := newEnv(t, false)

	env.authz.On("RequireTeamRole", mock.Anything, TestCaller.UserID, TestTeamID, valobjects.TeamRoleMember).Return(nil)

	task1 := NewTestTask(t)
	paginated := common.NewPaginated([]*domain.Task{task1}, 1, 10, 0)
	f := filters.ListTasksFilter{
		BaseFilters: filters.BaseFilters{Limit: 10, Offset: 0},
	}
	env.conn.On("ListTasks", mock.Anything, TestTeamID, f).Return(paginated, nil)

	result, err := env.uc.ListTasks(context.Background(), TestCaller, TestTeamID, f)

	require.NoError(t, err)
	assert.Len(t, result.Items, 1)
	env.assertExpectations(t)
}
