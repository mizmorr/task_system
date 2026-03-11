package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/mizmorr/task_system/internal/httpapi"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserRegistrationAndAuth(t *testing.T) {
	env := setupTestEnv(t)
	defer env.Cleanup()

	// 1. Register a new user
	user := env.Register(t, "Alice", "alice@example.com", "Password123!")
	assert.Equal(t, "Alice", user.Name)
	assert.Equal(t, "alice@example.com", user.Email)
	assert.NotEmpty(t, user.ID)

	// 2. Login and get token
	token := env.Login(t, "alice@example.com", "Password123!")
	assert.NotEmpty(t, token)
}

func TestTeamCreationAndManagement(t *testing.T) {
	env := setupTestEnv(t)
	defer env.Cleanup()

	// 1. Register and login
	user := env.Register(t, "Bob", "bob@example.com", "Password123!")
	token := env.Login(t, "bob@example.com", "Password123!")

	// 2. Create a team
	team := env.CreateTeam(t, token, "Engineering", "Development team")
	assert.Equal(t, "Engineering", team.Name)
	assert.Equal(t, "Development team", team.Description.Value)
	assert.Equal(t, user.ID, team.CreatedBy)
}

func TestTaskWorkflow(t *testing.T) {
	env := setupTestEnv(t)
	defer env.Cleanup()

	// 1. Setup: Register user and create team
	user := env.Register(t, "Charlie", "charlie@example.com", "Password123!")
	token := env.Login(t, "charlie@example.com", "Password123!")
	team := env.CreateTeam(t, token, "Product", "Product team")

	// 2. Create a task
	taskCreate := &httpapi.TaskCreate{
		Title:       "Implement feature X",
		Description: httpapi.NewOptNilString("Add new authentication feature"),
		TeamID:      team.ID,
		Priority:    httpapi.TaskPriorityHigh,
		AssigneeID:  httpapi.NewOptNilUUID(user.ID),
	}

	task := env.CreateTask(t, token, taskCreate)
	assert.Equal(t, "Implement feature X", task.Title)
	assert.Equal(t, "Add new authentication feature", task.Description.Value)
	assert.Equal(t, httpapi.TaskStatusTodo, task.Status)
	assert.Equal(t, httpapi.TaskPriorityHigh, task.Priority)
	assert.Equal(t, team.ID, task.TeamID)
	assert.Equal(t, user.ID, task.AssigneeID.Value)

	// 3. Update task status to in_progress
	updatedTask := env.UpdateTaskStatus(t, token, task.ID.String(), string(httpapi.TaskStatusInProgress))
	assert.Equal(t, httpapi.TaskStatusInProgress, updatedTask.Status)

	// 4. Update task status to review
	updatedTask = env.UpdateTaskStatus(t, token, task.ID.String(), string(httpapi.TaskStatusReview))
	assert.Equal(t, httpapi.TaskStatusReview, updatedTask.Status)

	// 5. Update task status to done
	updatedTask = env.UpdateTaskStatus(t, token, task.ID.String(), string(httpapi.TaskStatusDone))
	assert.Equal(t, httpapi.TaskStatusDone, updatedTask.Status)

	// 6. Verify task is completed
	finalTask := env.GetTask(t, token, task.ID.String())
	assert.Equal(t, httpapi.TaskStatusDone, finalTask.Status)
	assert.Equal(t, "Implement feature X", finalTask.Title)
}

func TestFullWorkflowWithMultipleTasks(t *testing.T) {
	env := setupTestEnv(t)
	defer env.Cleanup()

	// 1. Register two users
	user1 := env.Register(t, "Alice", "alice@test.com", "Password123!")
	token1 := env.Login(t, "alice@test.com", "Password123!")

	_ = env.Register(t, "Bob", "bob@test.com", "Password123!")
	_ = env.Login(t, "bob@test.com", "Password123!")

	// 2. Alice creates a team
	team := env.CreateTeam(t, token1, "Dev Team", "Development team")
	require.NotNil(t, team)

	// 3. Alice creates multiple tasks
	task1 := env.CreateTask(t, token1, &httpapi.TaskCreate{
		Title:       "Setup CI/CD",
		Description: httpapi.NewOptNilString("Configure GitHub Actions"),
		TeamID:      team.ID,
		Priority:    httpapi.TaskPriorityHigh,
		AssigneeID:  httpapi.NewOptNilUUID(user1.ID),
	})

	task2 := env.CreateTask(t, token1, &httpapi.TaskCreate{
		Title:       "Write tests",
		Description: httpapi.NewOptNilString("Add integration tests"),
		TeamID:      team.ID,
		Priority:    httpapi.TaskPriorityMedium,
		AssigneeID:  httpapi.NewOptNilUUID(user1.ID),
	})

	task3 := env.CreateTask(t, token1, &httpapi.TaskCreate{
		Title:       "Update documentation",
		Description: httpapi.NewOptNilString("Update README"),
		TeamID:      team.ID,
		Priority:    httpapi.TaskPriorityLow,
		AssigneeID:  httpapi.NewOptNilUUID(user1.ID),
	})

	// 4. Move tasks through workflow
	// Task 1: todo -> in_progress -> review -> done
	env.UpdateTaskStatus(t, token1, task1.ID.String(), string(httpapi.TaskStatusInProgress))
	env.UpdateTaskStatus(t, token1, task1.ID.String(), string(httpapi.TaskStatusReview))
	completedTask1 := env.UpdateTaskStatus(t, token1, task1.ID.String(), string(httpapi.TaskStatusDone))
	assert.Equal(t, httpapi.TaskStatusDone, completedTask1.Status)

	// Task 2: todo -> in_progress
	inProgressTask2 := env.UpdateTaskStatus(t, token1, task2.ID.String(), string(httpapi.TaskStatusInProgress))
	assert.Equal(t, httpapi.TaskStatusInProgress, inProgressTask2.Status)

	// Task 3: stays in todo
	unchangedTask3 := env.GetTask(t, token1, task3.ID.String())
	assert.Equal(t, httpapi.TaskStatusTodo, unchangedTask3.Status)

	// 5. Verify all tasks
	finalTask1 := env.GetTask(t, token1, task1.ID.String())
	finalTask2 := env.GetTask(t, token1, task2.ID.String())
	finalTask3 := env.GetTask(t, token1, task3.ID.String())

	assert.Equal(t, httpapi.TaskStatusDone, finalTask1.Status)
	assert.Equal(t, httpapi.TaskStatusInProgress, finalTask2.Status)
	assert.Equal(t, httpapi.TaskStatusTodo, finalTask3.Status)
}

func TestUnauthorizedAccess(t *testing.T) {
	env := setupTestEnv(t)
	defer env.Cleanup()

	// Try to create team without authentication
	taskCreate := &httpapi.TaskCreate{
		Title:       "Unauthorized task",
		Description: httpapi.NewOptNilString("This should fail"),
		TeamID:      uuid.New(),
		Priority:    httpapi.TaskPriorityLow,
	}

	body, _ := json.Marshal(taskCreate)
	req, _ := http.NewRequest("POST", env.BaseURL+"/api/v1/tasks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	// No Authorization header

	resp, err := env.HTTPClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// Should return 401 Unauthorized
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}
